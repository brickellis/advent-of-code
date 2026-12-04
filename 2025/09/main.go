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
	path := "2025/09/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to open the input file")
	}

	rows := strings.Fields(string(data))
	corners := make([][2]int, len(rows))
	for i, row := range rows {
		x, y, found := strings.Cut(row, ",")
		if !found {
			log.Fatalln("didn't find comma")
		}
		xint, err := strconv.Atoi(x)
		if err != nil {
			log.Fatalln("failed to convert x")
		}
		yint, err := strconv.Atoi(y)
		if err != nil {
			log.Fatalln("failed to convert y")
		}
		corners[i] = [2]int{xint, yint}
	}

	compressed := [2][]int{}
	for d := range 2 {
		vals := make([]int, len(corners))
		for i, c := range corners {
			vals[i] = c[d]
		}
		slices.Sort(vals)
		compressed[d] = slices.Compact(vals)

		for i := range corners {
			val, _ := slices.BinarySearch(compressed[d], corners[i][d])
			corners[i][d] = 2 * val
		}
	}

	var grid = make([][]bool, len(compressed[0])*2)
	for i := range grid {
		grid[i] = make([]bool, len(compressed[1])*2)
	}
	for _, corner := range corners {
		grid[corner[0]][corner[1]] = true
	}

	PrintGrid(grid)
	grid = fillGrid(grid, corners)
	PrintGrid(grid)

	ret := 0
	for i, c1 := range corners {
		for j, c2 := range corners {
			if i >= j {
				continue
			}
			ix := min(c1[0], c2[0])
			iy := min(c1[1], c2[1])
			jx := max(c1[0], c2[0])
			jy := max(c1[1], c2[1])
			tot := (compressed[0][jx/2] - compressed[0][ix/2] + 1) * (compressed[1][jy/2] - compressed[1][iy/2] + 1)
			if tot > ret && checkGrid(grid, ix, iy, jx, jy) {
				ret = tot
			}
		}
	}
	fmt.Println(ret)
}

func fillGrid(grid [][]bool, corners [][2]int) [][]bool {
	grid = addLines(grid, corners)
	dir := [2]int{1, 1}
	for d := range 2 {
		if corners[0][d]+corners[2][d]-(2*corners[1][d]) < 0 {
			dir[d] = -1
		}
	}

	start := [2]int{corners[1][0] + dir[0], corners[1][1] + dir[1]}
	grid[start[0]][start[1]] = true
	dirs := [4][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
	stack := [][2]int{start}
	for {
		if len(stack) == 0 {
			break
		}
		next := stack[0]
		stack = stack[1:]
		for _, dir := range dirs {
			neighbor := [2]int{next[0] + dir[0], next[1] + dir[1]}
			if grid[neighbor[0]][neighbor[1]] {
				continue
			}
			grid[neighbor[0]][neighbor[1]] = true
			stack = append(stack, neighbor)
		}
	}
	return grid
}

func addLines(grid [][]bool, corners [][2]int) [][]bool {
	for i, ci := range corners {
		j := i + 1
		if i == len(corners)-1 {
			j = 0
		}
		cj := corners[j]

		line := getLine(ci, cj)
		for _, coord := range line {
			grid[coord[0]][coord[1]] = true
		}
	}
	return grid
}

func getLine(a, b [2]int) [][2]int {
	if a[0] != b[0] && a[1] != b[1] {
		log.Fatalln("can't make a line")
	}
	var ret [][2]int
	if a[0] != b[0] {
		for i := min(a[0], b[0]); i <= max(a[0], b[0]); i++ {
			ret = append(ret, [2]int{i, a[1]})
		}
		return ret
	}
	for i := min(a[1], b[1]); i <= max(a[1], b[1]); i++ {
		ret = append(ret, [2]int{a[0], i})
	}
	return ret
}

func PrintGrid(grid [][]bool) {
	var sb strings.Builder
	for _, row := range grid {
		for _, cell := range row {
			if cell {
				fmt.Fprint(&sb, "x")
				continue
			}
			fmt.Fprint(&sb, ".")
		}
		fmt.Fprint(&sb, "\n")
	}
	fmt.Println(sb.String())
}

func checkGrid(grid [][]bool, startx, starty, endx, endy int) bool {
	for ix := startx; ix <= endx; ix++ {
		for iy := starty; iy <= endy; iy++ {
			if !grid[ix][iy] {
				return false
			}
		}
	}
	return true
}

func StepOne() {
	path := "2025/09/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to open the input file")
	}

	rows := strings.Fields(string(data))
	coords := make([][2]int, len(rows))
	for i, row := range rows {
		x, y, found := strings.Cut(row, ",")
		if !found {
			log.Fatalln("didn't find comma")
		}
		xint, err := strconv.Atoi(x)
		if err != nil {
			log.Fatalln("failed to convert x")
		}
		yint, err := strconv.Atoi(y)
		if err != nil {
			log.Fatalln("failed to convert y")
		}
		coords[i] = [2]int{xint, yint}
	}

	max := 0
	for i, a := range coords {
		for j, b := range coords {
			if i >= j {
				continue
			}
			xdist := a[0] - b[0]
			if xdist < 0 {
				xdist = -xdist
			}
			ydist := a[1] - b[1]
			if ydist < 0 {
				ydist = -ydist
			}
			area := (xdist + 1) * (ydist + 1)
			if area > max {
				max = area
			}
		}
	}
	fmt.Println(max)
}
