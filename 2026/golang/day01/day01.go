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

type Selection int

const (
	Top Selection = iota
	Bottom
)

func getInput() []string {
	// Read file into `data` strings
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	// Return trimmed and split lines
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func getEntries(lines []string) []lineCount {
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
	return entries
}

func sortEntries(entries []lineCount) {
	// Sort those counts descending
	slices.SortFunc(entries, func(a, b lineCount) int {
		if a.count != b.count {
			return cmp.Compare(b.count, a.count) // descending by count
		}
		return cmp.Compare(a.line, b.line) // tiebreaker
	})
}

func getNProduct(entries []lineCount, n int, sel Selection) (product int) {
	var picked []lineCount
	switch sel {
	case Top:
		picked = entries[:n]
	case Bottom:
		picked = entries[len(entries)-n:]
	}

	product = 1
	for _, e := range picked {
		num, err := strconv.Atoi(e.line)
		if err != nil {
			log.Fatal(err)
		}
		product *= num
	}
	return
}

func main() {
	fmt.Println("--- AoC 2026 DAY 1 ---")
	lines := getInput()
	entries := getEntries(lines)
	sortEntries(entries)

	// Get our top-3 values
	n := min(len(entries), 3)
	topProduct := getNProduct(entries, n, Top)
	bottomProduct := getNProduct(entries, n, Bottom)

	fmt.Printf("MOST COMMONS: %d\n", topProduct)
	fmt.Printf("LEAST COMMONS: %d\n", bottomProduct)
}
