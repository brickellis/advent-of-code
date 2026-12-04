package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	path := "2025/01/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to open input file")
	}

	turns := strings.Split(string(data), "\n")
	dial := 50
	count := 0

	for _, turn := range turns {
		if turn == "" {
			continue
		}

		mag, err := strconv.Atoi(turn[1:])
		if err != nil {
			log.Fatalln("failed to parse line")
		}

		if turn[0] == 'L' {
			mag *= -1
		}

		count += abs(mag / 100)
		orig := dial
		dial += mag
		pure_dial := orig + mag%100
		dial = ((dial % 100) + 100) % 100

		if (dial == 0 || dial != pure_dial) && orig != 0 {
			count++
		}
		fmt.Println(fmt.Sprintf("Turned %d. Now at %d. Count: %d", mag, dial, count))
	}
	fmt.Println(count)

}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
