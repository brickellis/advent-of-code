package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	path := "2026/08/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	rows := strings.Split(string(data), "\n")
	seed := []rune(rows[0][6:])
	start, err := strconv.Atoi(rows[1][16:])
	start -= 1
	start += 100000000000000
	if err != nil {
		log.Fatalln("failed to convert start")
	}
	length, err := strconv.Atoi(rows[2][17:])
	if err != nil {
		log.Fatalln("failed to convert length")
	}

	target_length := start + length
	idx := 0
	seed_length := len(seed)
	orig_seed_length := len(seed)
	for seed_length < target_length {
		seed_length += idx + 1
		idx++
	}

	target_seed_length := idx*2 + 1
	for idx := 0; len(seed) < target_seed_length; idx++ {
		addition := slices.Clone(seed[idx : 2*idx+1])
		slices.Reverse(addition)
		seed = append(seed, addition...)
	}

	out := make([]rune, 0, length)
	for n := 1; orig_seed_length < target_length; n++ {
		blockEnd := orig_seed_length + n
		if blockEnd > start {
			for p := max(orig_seed_length, start); p < min(blockEnd, target_length); p++ {
				k := p - orig_seed_length
				out = append(out, seed[2*n-2-k])
			}
		}
		orig_seed_length = blockEnd
	}

	fmt.Println(string(out))
}

func PartOne() {
	path := "2026/08/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	rows := strings.Split(string(data), "\n")
	seed := []rune(rows[0][6:])
	start, err := strconv.Atoi(rows[1][16:])
	if err != nil {
		log.Fatalln("failed to convert start")
	}
	length, err := strconv.Atoi(rows[2][17:])
	if err != nil {
		log.Fatalln("failed to convert length")
	}

	targetLength := start + length
	idx := 0
	for {
		addition := slices.Clone(seed[idx : idx*2+1])
		slices.Reverse(addition)
		seed = append(seed, addition...)
		idx++
		if len(seed) >= targetLength {
			break
		}
	}
	fmt.Println(string(seed))
	fmt.Println(string(seed[start-1 : targetLength-1]))
}
