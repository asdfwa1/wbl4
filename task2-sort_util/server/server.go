package server

import (
	"encoding/json"
	"net"
	"sort-util/sort"
	"sort-util/types"
	"time"
)

func HandleConnection(conn net.Conn, selfAddr string) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(30 * time.Second))

	dec := json.NewDecoder(conn)
	enc := json.NewEncoder(conn)

	var task types.Task
	if err := dec.Decode(&task); err != nil {
		_ = enc.Encode(types.Result{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	sortedLines := sort.LocalSort(task.Lines, task.Options)

	result := types.Result{
		ID:      task.ID,
		Lines:   sortedLines,
		NodeID:  selfAddr,
		Success: true,
	}
	if err := enc.Encode(result); err != nil {
		// Не отправляем ошибку, так как соединение может быть разорвано
		return
	}
}

func StartServer(listenAddr, selfAddr string) error {
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go HandleConnection(conn, selfAddr)
	}
}
