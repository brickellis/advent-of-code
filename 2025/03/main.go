package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	path := "2025/03/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}

	n := 12
	lines := strings.Split(string(data), "\n")
	sum := 0
	for _, line := range lines {
		var max = make([]byte, n)
		minIndex := 0
		for i := range n {
			for j := minIndex; j < len(line)-(n-i)+1; j++ {
				// fmt.Printf("Searching for place %d. Current max is %s. Current index is %d.\n", i, string(max[i]), j)
				if line[j] > max[i] {
					max[i] = line[j]
					minIndex = j + 1
				}
			}
		}
		maxInt, err := strconv.Atoi(string(max))
		if err != nil {
			log.Fatalf("failed to convert max: %v\n", string(max))
		}
		fmt.Println(maxInt)
		sum += maxInt
	}
	fmt.Println(sum)
}
