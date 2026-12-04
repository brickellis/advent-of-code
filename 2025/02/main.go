package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	path := "2025/02/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	ids := strings.Split(string(data), ",")
	sum := 0
	for _, id := range ids {
		first, second, found := strings.Cut(id, "-")
		if !found {
			log.Fatalln("failed to split id on -")
		}
		start, err := strconv.Atoi(first)
		if err != nil {
			log.Fatalf("failed to parse start value: %v", start)
		}
		end, err := strconv.Atoi(second)
		if err != nil {
			log.Fatalf("failed to parse end value: %v", end)
		}
		fmt.Println("START: ", start, "END: ", end)
		for j := start; j <= end; j++ {
			invalid, rep := isRepeated(j)
			if invalid {
				fmt.Println(j, ",", rep)
				sum += j
			}
		}
	}
	fmt.Println(sum)
}

func isRepeated(input int) (bool, string) {
	str := strconv.Itoa(input)
	len := len(str)
	if len == 1 {
		return false, ""
	}
	for i := 1; i <= len/2; i++ {
		if len%i != 0 {
			continue
		}
		test := strings.Repeat(str[:i], (len / i))
		if test == str {
			return true, str[:i]
		}
	}
	return false, ""
}
