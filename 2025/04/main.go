package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

func main() {
	path := "2025/04/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	grid := bytes.Split(data, []byte("\n"))

	count := 0
	for {
		tmpCount := count
		for i := range len(grid) {
			for j := range len(grid[0]) {
				cnt := 0
				t, b, l, r := i == 0, i == len(grid)-1, j == 0, j == len(grid[0])-1

				if grid[i][j] == '.' {
					continue
				}

				// top row
				if !t && !l && grid[i-1][j-1] == '@' {
					cnt++
				}
				if !t && grid[i-1][j] == '@' {
					cnt++
				}
				if !t && !r && grid[i-1][j+1] == '@' {
					cnt++
				}
				// middle row
				if !l && grid[i][j-1] == '@' {
					cnt++
				}
				if !r && grid[i][j+1] == '@' {
					cnt++
				}
				// bottom row
				if !b && !l && grid[i+1][j-1] == '@' {
					cnt++
				}
				if !b && grid[i+1][j] == '@' {
					cnt++
				}
				if !b && !r && grid[i+1][j+1] == '@' {
					cnt++
				}
				if cnt < 4 {
					count++
					grid[i][j] = '.'
				}
			}
		}
		if tmpCount == count {
			break
		}
	}
	fmt.Print(count)
}
