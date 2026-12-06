package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type lineCount struct {
	line  string
	count int
}

func main() {
	fmt.Println("--- AoC 2026 DAY 1 ---")
	// Read file into `data` strings
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	// Trim and split lines into array of strings
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	// Gather counts for each unique line
	counts := make(map[string]int)
	for _, line := range lines {
		counts[line]++
	}

	// Create lineCount objects for each of the gathered counts
	entries := make([]lineCount, 0, len(counts))
	for line, count := range counts {
		entries = append(entries, lineCount{line: line, count: count})
	}

	// Sort those counts descending
	slices.SortFunc(entries, func(a, b lineCount) int {
		if a.count != b.count {
			return cmp.Compare(b.count, a.count) // descending by count
		}
		return cmp.Compare(a.line, b.line) // tiebreaker
	})

	// Get our top-3 values
	fmt.Println("MOST COMMON:")
	n := 3
	if len(entries) < n {
		n = len(entries)
	}
	top := entries[:n]
	for _, e := range top {
		fmt.Printf("%s: %d\n", e.line, e.count)
	}

	// Get the product of those top 3
	product := 1
	for _, e := range top {
		num, err := strconv.Atoi(e.line)
		if err != nil {
			log.Fatal(err)
		}
		product *= num
	}
	fmt.Printf("-> Product: %d\n", product)

	// Part 2: same problem: 3 least-common items
	fmt.Println("\nLEAST COMMON:")
	bottom := entries[len(entries)-n:]
	for _, e := range bottom {
		fmt.Printf("%s: %d\n", e.line, e.count)
	}
	product = 1
	for _, e := range bottom {
		num, err := strconv.Atoi(e.line)
		if err != nil {
			log.Fatal(err)
		}
		product *= num
	}
	fmt.Printf("-> Product: %d\n", product)
}
