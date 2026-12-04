package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {
	StepOne()
}

func StepTwo() {
	path := "2026/03/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read the input file")
	}
	grids := strings.Split(string(data), "\n\n")
	for _, grid := range grids {
		var trees = [][2]int{}
		rows := strings.Split(grid, "\n")
		for i, row := range rows {
			for j, cell := range row {
				if cell == '#' {
					trees = append(trees, [2]int{i, j})
				}
			}
		}

		if len(trees) < 4 {
			log.Fatalln("failed to see the forest for the trees")
		}
		total := 0
		slices.SortFunc(trees, func(a, b [2]int) int {
			if a[0] != b[0] {
				return cmp.Compare(a[0], b[0])
			}
			return cmp.Compare(a[1], b[1])
		})

		dist := make([][][2]int, len(trees))
		for i := range len(trees) {
			dist[i] = make([][2]int, len(trees))
			for j := range len(trees) {
				dist[i][j] = coord_dist(trees[i], trees[j])
			}
		}

		for i := 0; i < len(trees)-3; i++ {
			for j := i + 1; j < len(trees)-2; j++ {
			loopk:
				for k := j + 1; k < len(trees)-1; k++ {
					for l := k + 1; l < len(trees); l++ {
						d := dist[i][j]
						if dist[i][k] != d {
							continue loopk
						}
						if dist[j][l] == d &&
							dist[k][l] == d &&
							dist[i][l] == dist[j][k] {
							total++
						}
					}
				}
			}
		}
		fmt.Println(total)
	}
}

func coord_dist(a, b [2]int) [2]int {
	x, y := a[0]-b[0], a[1]-b[1]
	if x < 0 {
		x = -x
	}
	if y < 0 {
		y = -y
	}
	if x > y {
		return [2]int{x, y}
	}
	return [2]int{y, x}
}

func StepOne() {
	path := "2026/03/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read the input file")
	}
	grids := strings.Split(string(data), "\n\n")
	for _, grid := range grids {
		var trees = [][2]int{}
		rows := strings.Split(grid, "\n")
		for i, row := range rows {
			for j, cell := range row {
				if cell == '#' {
					trees = append(trees, [2]int{i, j})
				}
			}
		}

		if len(trees) < 4 {
			log.Fatalln("failed to see the forest for the trees")
		}
		total := 0
		slices.SortFunc(trees, func(a, b [2]int) int {
			if a[0] != b[0] {
				return cmp.Compare(a[0], b[0])
			}
			return cmp.Compare(a[1], b[1])
		})
	loopi:
		for i := 0; i < len(trees)-3; i++ {
			for j := i + 1; j < len(trees)-2; j++ {
			loopk:
				for k := j + 1; k < len(trees)-1; k++ {
					for l := k + 1; l < len(trees); l++ {
						if trees[i][0] != trees[j][0] {
							continue loopi
						}
						if trees[i][1] != trees[k][1] {
							continue loopk
						}
						if trees[k][0] == trees[l][0] &&
							trees[j][1] == trees[l][1] &&
							trees[j][1]-trees[i][1] == trees[k][0]-trees[i][0] {
							total++
						}
					}
				}
			}
		}
		fmt.Println(total)
	}
}
