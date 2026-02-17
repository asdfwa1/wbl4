package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"sort-util/client"
	"sort-util/server"
	"sort-util/types"
	"sort-util/utils"
	"strings"
)

var (
	columnFlag       = flag.Int("k", 0, "select column to sort (1-indexed)")
	delimiterFlag    = flag.String("d", "\t", "select field delimiter")
	numericFlag      = flag.Bool("n", false, "sort numerically")
	reverseFlag      = flag.Bool("r", false, "sort in reverse order")
	uniqueFlag       = flag.Bool("u", false, "output only unique lines")
	monthSortFlag    = flag.Bool("M", false, "sort by month names")
	ignoreBlanksFlag = flag.Bool("b", false, "ignore trailing blanks")
	humanNumericFlag = flag.Bool("h", false, "compare human-readable numbers")
	checkSortedFlag  = flag.Bool("c", false, "check if input is sorted")

	modeFlag       = flag.String("mode", "client", "mode: client or server")
	peersFlag      = flag.String("peers", "", "comma-separated peer addresses")
	listenAddrFlag = flag.String("addr", ":8000", "server listen address")
	selfAddrFlag   = flag.String("self", "localhost:8000", "own address for client mode")
)

func main() {
	flag.Parse()

	if *checkSortedFlag {
		runCheckSorted()
		return
	}

	if *modeFlag == "server" {
		fmt.Printf("Starting server on port %s\n", *listenAddrFlag)
		if err := server.StartServer(*listenAddrFlag, *selfAddrFlag); err != nil {
			fmt.Printf("Server error: %v\n", err)
			os.Exit(1)
		}
	} else {
		runClient()
	}
}

func runClient() {
	var input io.Reader = os.Stdin
	if flag.NArg() > 0 {
		file, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Printf("Error opening file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		input = file
	}

	var lines []string
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Read error: %v\n", err)
		os.Exit(1)
	}

	opts := types.SortingOptions{
		Column:       *columnFlag,
		Delimiter:    *delimiterFlag,
		Numeric:      *numericFlag,
		Reverse:      *reverseFlag,
		Unique:       *uniqueFlag,
		MonthSort:    *monthSortFlag,
		IgnoreBlanks: *ignoreBlanksFlag,
		HumanNumeric: *humanNumericFlag,
	}

	var peers []string
	if *peersFlag != "" {
		peers = strings.Split(*peersFlag, ",")
		for i, peer := range peers {
			peers[i] = strings.TrimSpace(peer)
		}
	}

	cl := client.NewClient(peers, *selfAddrFlag)

	result, err := cl.Run(lines, opts)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	for _, line := range result {
		fmt.Println(line)
	}
}

func runCheckSorted() {
	var input io.Reader = os.Stdin
	if flag.NArg() > 0 {
		file, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		input = file
	}

	var lines []string
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Read error: %v\n", err)
		os.Exit(1)
	}

	opts := types.SortingOptions{
		Column:       *columnFlag,
		Delimiter:    *delimiterFlag,
		Numeric:      *numericFlag,
		Reverse:      *reverseFlag,
		MonthSort:    *monthSortFlag,
		IgnoreBlanks: *ignoreBlanksFlag,
		HumanNumeric: *humanNumericFlag,
	}

	isSorted := true
	for i := 1; i < len(lines); i++ {
		cmp := utils.CompareValues(lines[i-1], lines[i], opts)
		if opts.Reverse {
			if cmp < 0 {
				isSorted = false
				break
			}
		} else {
			if cmp > 0 {
				isSorted = false
				break
			}
		}
	}

	if isSorted {
		fmt.Println("File is sorted")
		os.Exit(0)
	} else {
		fmt.Println("File is not sorted")
		os.Exit(0)
	}
}
