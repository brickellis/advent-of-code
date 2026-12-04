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

func main() {
	path := "2025/05/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}

	ranges, _, found := strings.Cut(string(data), "\n\n")
	if !found {
		log.Fatalf("could not find the line break")
	}
	var withins = make([][2]int, len(strings.Split(ranges, "\n")))
	for i, rnge := range strings.Split(ranges, "\n") {
		if rnge == "" {
			continue
		}
		first, second, found := strings.Cut(rnge, "-")
		if !found {
			log.Fatalf("could not find the rnge delimiter")
		}
		start, err := strconv.Atoi(first)
		if err != nil {
			log.Fatalf("could not convert start")
		}
		end, err := strconv.Atoi(second)
		if err != nil {
			log.Fatalf("could not convert end")
		}
		withins[i] = [2]int{start, end}
	}
	slices.SortFunc(withins, func(a, b [2]int) int {
		return cmp.Compare(a[0], b[0])
	})

	for range withins {
		withins = removeSwallows(withins)
		for i := range len(withins) - 1 {
			if withins[i][1] >= withins[i+1][0] {
				withins[i][1] = withins[i+1][1]
			}
		}
	}
	sum := 0
	for _, wi := range withins {
		sum += (wi[1] - wi[0] + 1)
	}
	fmt.Println(withins)
	fmt.Println(sum)
}

func removeSwallows(withins [][2]int) [][2]int {
	var swallowed_within_indices = []int{}
	for i, wi := range withins {
		for j, wj := range withins {
			if i >= j {
				continue
			}
			if wi[0] <= wj[0] && wi[1] >= wj[1] && !slices.Contains(swallowed_within_indices, j) {
				swallowed_within_indices = append(swallowed_within_indices, j)
			}
		}
	}

	var withins_without_swallows = [][2]int{}
	for i, wi := range withins {
		if slices.Contains(swallowed_within_indices, i) {
			continue
		}
		withins_without_swallows = append(withins_without_swallows, wi)
	}

	return withins_without_swallows
}

func StepOne() {
	path := "2025/05/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}

	ranges, ids, found := strings.Cut(string(data), "\n\n")
	if !found {
		log.Fatalf("could not find the line break")
	}
	var withins = make([][2]int, len(ranges))
	for i, rnge := range strings.Split(ranges, "\n") {
		if rnge == "" {
			continue
		}
		first, second, found := strings.Cut(rnge, "-")
		if !found {
			log.Fatalf("could not find the rnge delimiter")
		}
		start, err := strconv.Atoi(first)
		if err != nil {
			log.Fatalf("could not convert start")
		}
		end, err := strconv.Atoi(second)
		if err != nil {
			log.Fatalf("could not convert end")
		}
		withins[i] = [2]int{start, end}
	}
	count := 0
	for _, id := range strings.Split(ids, "\n") {
		if id == "" {
			continue
		}
		idInt, err := strconv.Atoi(id)
		if err != nil {
			log.Fatalf("could not convert id")
		}

		for _, wi := range withins {
			if idInt >= wi[0] && idInt <= wi[1] {
				count++
				break
			}
		}
	}
	fmt.Println(count)
}
