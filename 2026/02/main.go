package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

var locs = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	path := "2026/02/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read the input file")
	}
	rows := strings.Fields(string(data))
	for _, row := range rows {
		rnes := []rune(row)
		slices.SortFunc(rnes, func(a, b rune) int {
			if a == b {
				return 0
			}
			if a == 'r' {
				return -1
			}
			if b == 'r' {
				return 1
			}
			return cmp.Compare(locs[b], locs[a])
		})
		prev := 'r'
		total := 0
		for _, next := range rnes {
			movement := (((locs[next] - locs[prev]) % 6) + 6) % 6
			if movement == 0 {
				movement = 6
			}
			prev = next
			total += movement
		}
		fmt.Println(total)
	}
}

func StepOne() {
	path := "2026/02/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read the input file")
	}
	rows := strings.Fields(string(data))
	for _, row := range rows {
		prev := 'r'
		total := 0
		for _, next := range row {
			movement := (((locs[next] - locs[prev]) % 6) + 6) % 6
			if movement == 0 {
				movement = 6
			}
			prev = next
			total += movement
		}
		fmt.Println(total)
	}
}
