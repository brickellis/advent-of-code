package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
)

func main() {
	path := "2025/07/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to open the input file")
	}
	rows := strings.Split(string(data), "\n")

	var locs = make(map[int]int)
	for i, row := range rows {
		fmt.Println(i)
		for j, r := range row {
			if r == 'S' {
				locs[j] = 1
			}
			if r == '^' && (locs[j] >= 1) {
				locs[j+1] += locs[j]
				locs[j-1] += locs[j]
				locs[j] = 0
			}
		}
	}
	vs := slices.Collect(maps.Values(locs))
	sum := 0
	for _, v := range vs {
		sum += v
	}
	fmt.Println(sum)
}

func StepOne() {
	path := "2025/07/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to open the input file")
	}
	rows := strings.Split(string(data), "\n")

	var locs []int
	var count int
	for _, row := range rows {
		for j, r := range row {
			if r == 'S' {
				locs = addToSlice(locs, j)
			}
			if r == '^' && (slices.Contains(locs, j)) {
				count++
				locs = slices.DeleteFunc(locs, func(n int) bool {
					return n == j
				})
				locs = addToSlice(locs, j+1)
				locs = addToSlice(locs, j-1)
			}
		}
		fmt.Println(row, locs)
	}
	fmt.Println(count)
}

func addToSlice(ls []int, idx int) []int {
	if slices.Contains(ls, idx) {
		return ls
	}
	return append(ls, idx)
}
