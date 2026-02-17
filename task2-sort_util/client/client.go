package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sort-util/sort"
	"sort-util/types"
	"sort-util/utils"
	"sync"
	"time"
)

type Client struct {
	Peers    []string
	SelfAddr string
	Timeout  time.Duration
}

func NewClient(peers []string, selfAddr string) *Client {
	return &Client{
		Peers:    peers,
		SelfAddr: selfAddr,
		Timeout:  30 * time.Second,
	}
}

func (c *Client) SendTask(ctx context.Context, addr string, shardID int, lines []string, opts types.SortingOptions) types.Result {
	select {
	case <-ctx.Done():
		return types.Result{Success: false, Error: ctx.Err().Error()}
	default:
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return types.Result{
			Success: false,
			Error:   fmt.Sprintf("connection failed: %v", err),
		}
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))

	task := types.Task{
		ID:      fmt.Sprintf("%s-%d", c.SelfAddr, shardID),
		Lines:   lines,
		Options: opts,
	}

	enc := json.NewEncoder(conn)
	dec := json.NewDecoder(conn)

	if err := enc.Encode(task); err != nil {
		return types.Result{Success: false, Error: err.Error()}
	}

	var result types.Result
	if err := dec.Decode(&result); err != nil {
		return types.Result{Success: false, Error: err.Error()}
	}

	return result
}

func (c *Client) Run(lines []string, opts types.SortingOptions) ([]string, error) {
	if len(c.Peers) == 0 {
		c.Peers = []string{c.SelfAddr}
	}

	if len(c.Peers) == 1 {
		return sort.LocalSort(lines, opts), nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()

	shards := utils.SplitLines(lines, len(c.Peers))

	resultsChan := make(chan types.Result, len(c.Peers))
	errorChan := make(chan error, len(c.Peers))

	var wg sync.WaitGroup

	for i, peer := range c.Peers {
		wg.Add(1)
		go func(addr string, shardID int, shard []string) {
			defer wg.Done()

			result := c.SendTask(ctx, addr, shardID, shard, opts)
			if result.Success {
				select {
				case resultsChan <- result:
				case <-ctx.Done():
				}
			} else {
				select {
				case errorChan <- fmt.Errorf("node %s failed: %s", addr, result.Error):
				case <-ctx.Done():
				}
			}
		}(peer, i, shards[i])
	}

	go func() {
		wg.Wait()
		close(resultsChan)
		close(errorChan)
	}()

	var results []types.Result
	var errors []error

	quorum := len(c.Peers)/2 + 1

	for {
		select {
		case result, ok := <-resultsChan:
			if !ok {
				resultsChan = nil
			} else {
				results = append(results, result)
				if len(results) >= quorum && len(results)+len(errors) == len(c.Peers) {
					break
				}
			}

		case err, ok := <-errorChan:
			if !ok {
				errorChan = nil
			} else {
				errors = append(errors, err)
				if len(c.Peers)-len(errors) < quorum {
					return nil, fmt.Errorf("cannot reach quorum: %v", errors)
				}
			}

		case <-ctx.Done():
			if len(results) < quorum {
				return nil, fmt.Errorf("timeout: quorum not reached (got %d, need %d)",
					len(results), quorum)
			}
			break
		}

		if resultsChan == nil && errorChan == nil {
			break
		}
	}

	if len(results) < quorum {
		return nil, fmt.Errorf("quorum not reached: %d/%d", len(results), quorum)
	}

	var allSorted [][]string
	for _, r := range results {
		if len(r.Lines) > 0 {
			allSorted = append(allSorted, r.Lines)
		}
	}

	if len(allSorted) == 0 {
		return []string{}, nil
	}

	final := sort.MergeSortedSlices(allSorted, opts)

	return final, nil
}

type QuorumError struct {
	Got, Needed int
}

func (e *QuorumError) Error() string {
	return fmt.Sprintf("quorum not reached: got %d, need %d", e.Got, e.Needed)
}
