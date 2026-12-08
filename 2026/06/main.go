package main

import (
	"cmp"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type cell struct {
	depth          int
	possibleValues []int
	value          int
}

type stack []cell

func main() {
	path := "2026/06/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	gridData, locData, found := strings.Cut(string(data), "\n\n")
	if !found {
		log.Fatalln("failed to find the location data")
	}
	rows := strings.Split(gridData, "\n")
	relationships := getRelationships(rows)
	depths := getDepths(relationships)
	dim := int(math.Sqrt(float64(len(depths))))
	if dim*dim != len(depths) {
		log.Fatalln("failed to find dimensions of grid")
	}
	// Step One
	fmt.Println(getCenterId(depths))

	grid := createGrid(depths, dim, relationships)
	for {
		done := true
		for i := range len(grid) {
			for j := range len(grid) {
				pvs := slices.Clone(grid[i][j].possibleValues)
				prevLen := len(pvs)
				if pvs == nil {
					continue
				}
				var neighbors [][2]int
				if i > 0 {
					neighbors = append(neighbors, [2]int{-1, 0})
				}
				if i < dim-1 {
					neighbors = append(neighbors, [2]int{1, 0})
				}
				if j > 0 {
					neighbors = append(neighbors, [2]int{0, -1})
				}
				if j < dim-1 {
					neighbors = append(neighbors, [2]int{0, 1})
				}
				for _, n := range neighbors {
					if grid[i+n[0]][j+n[1]].possibleValues == nil {
						rs := relationships[grid[i+n[0]][j+n[1]].value]
						pvs = slices.DeleteFunc(pvs, func(a int) bool {
							return !slices.Contains(rs, a)
						})
						continue
					}

					neighborRels := []int{}
					for _, r := range grid[i+n[0]][j+n[1]].possibleValues {
						neighborRels = append(neighborRels, relationships[r]...)
					}
					pvs = slices.DeleteFunc(pvs, func(a int) bool {
						return !slices.Contains(neighborRels, a)
					})
				}
				if len(pvs) == 0 {
					log.Fatalln("out of possible values")
				}
				if len(pvs) == 1 {
					setCell(grid, i, j, pvs[0])
					done = false
				} else {
					grid[i][j].possibleValues = pvs
				}
				if prevLen != len(pvs) {
					done = false
				}
			}
		}
		if done {
			break
		}
	}

	fmt.Println(grid)
	locs, toFind := getLocs(locData)
	fmt.Println(getLocation(grid, locs, toFind))
}

func getLocation(grid [][]cell, locs [][2]int, toFind int) string {
	var gridLocations [4][2]int
	for i := range len(grid) {
		for j := range len(grid) {
			for k := range 4 {
				f := k + 1
				if k == 3 {
					f = toFind
				}
				if grid[i][j].value == f {
					gridLocations[k] = [2]int{i, j}
				}
			}
		}
	}
	var toLoc [3][8][2]int
	for i := 0; i < len(gridLocations)-1; i++ {
		xx := gridLocations[i][0] - gridLocations[3][0]
		yy := gridLocations[i][1] - gridLocations[3][1]

		toLoc[i][0] = [2]int{locs[i][0] + xx, locs[i][1] + yy}
		toLoc[i][3] = [2]int{locs[i][0] - xx, locs[i][1] - yy}
		toLoc[i][2] = [2]int{locs[i][0] + xx, locs[i][1] - yy}
		toLoc[i][5] = [2]int{locs[i][0] - xx, locs[i][1] + yy}
		toLoc[i][4] = [2]int{locs[i][0] + yy, locs[i][1] + xx}
		toLoc[i][7] = [2]int{locs[i][0] - yy, locs[i][1] - xx}
		toLoc[i][6] = [2]int{locs[i][0] + yy, locs[i][1] - xx}
		toLoc[i][1] = [2]int{locs[i][0] - yy, locs[i][1] + xx}
	}
	for _, v := range toLoc[0] {
		for _, v2 := range toLoc[1] {
			for _, v3 := range toLoc[2] {
				if v[0] == v2[0] && v[0] == v3[0] &&
					v[1] == v2[1] && v[1] == v3[1] {
					return fmt.Sprintf("%d,%d", v[0], v[1])
				}
			}
		}
	}

	return "fail"
}

func getLocs(locData string) ([][2]int, int) {
	locStrs := strings.Fields(locData)
	toFind, err := strconv.Atoi(locStrs[len(locStrs)-1])
	if err != nil {
		log.Fatalln("failed to get toFind")
	}
	locStrs = locStrs[:len(locStrs)-1]
	locs := make([][2]int, 3)
	for i, l := range locStrs {
		l1, l2, found := strings.Cut(l, ",")
		if !found {
			log.Fatalln("failed to split ids")
		}
		loc1, err := strconv.Atoi(l1)
		if err != nil {
			log.Fatalln("failed to convert id")
		}
		loc2, err := strconv.Atoi(l2)
		if err != nil {
			log.Fatalln("failed to convert id")
		}
		locs[i] = [2]int{loc1, loc2}
	}
	return locs, toFind
}

func createGrid(depths map[int]int, dim int, relationships [][]int) [][]cell {
	depthVals := getDepthVals(depths)
	var grid = make([][]cell, dim)
	for i := range grid {
		grid[i] = make([]cell, dim)
		for j := range grid {
			row_depth := i
			if i > dim/2 {
				row_depth = dim - i - 1
			}
			col_depth := j
			if j > dim/2 {
				col_depth = dim - j - 1
			}

			depth := row_depth + col_depth
			grid[i][j].depth = depth
			grid[i][j].possibleValues = slices.Clone(depthVals[depth])
		}
	}
	grid = setCell(grid, dim/2, dim/2, grid[dim/2][dim/2].possibleValues[0])
	corners := grid[dim/2][dim/2-1].possibleValues

	grid = setCell(grid, dim/2, dim/2-1, corners[0])
	if isRelationshipOverlap(relationships, corners[0], corners[1], getCenterId(depths)) {
		grid = setCell(grid, dim/2-1, dim/2, corners[1])
	} else {
		grid = setCell(grid, dim/2-1, dim/2, corners[2])
	}

	return grid
}

func setCell(grid [][]cell, a, b, k int) [][]cell {
	grid[a][b].value = k
	grid[a][b].possibleValues = nil
	d := grid[a][b].depth

	for i := range len(grid) {
		for j := range len(grid) {
			if i == a && j == b {
				continue
			}
			if grid[i][j].depth != d || grid[i][j].possibleValues == nil {
				continue
			}
			grid[i][j].possibleValues = slices.DeleteFunc(grid[i][j].possibleValues, func(a int) bool {
				return a == k
			})
		}
	}
	return grid
}

func isRelationshipOverlap(relationships [][]int, k, k2, center int) bool {
	for _, r := range relationships[k] {
		if r == center {
			continue
		}
		if slices.Contains(relationships[k2], r) {
			return true
		}
	}
	return false
}

func getDepthVals(depths map[int]int) [][]int {
	ret := make([][]int, getCenterDepth(depths)+1)
	for k, v := range depths {
		ret[v] = append(ret[v], k)
	}
	for i := range ret {
		slices.Sort(ret[i])
	}
	return ret
}

func getRelationships(rows []string) [][]int {
	var relationships [][2]int
	var uniques []int
	for _, row := range rows {
		initialId, matchesString, found := strings.Cut(row, "-")
		if !found {
			log.Fatalln("wasn't able to split row on -")
		}

		matches := strings.Split(matchesString, ",")
		for _, match := range matches {
			a, err := strconv.Atoi(initialId)
			if err != nil {
				log.Fatalln("failed to convert initial id")
			}
			b, err := strconv.Atoi(match)
			if err != nil {
				log.Fatalln("failed to convert initial id")
			}
			uniques = append(uniques, a)
			uniques = append(uniques, b)
			if a < b {
				relationships = append(relationships, [2]int{a, b})
				continue
			}
			relationships = append(relationships, [2]int{b, a})
		}
	}
	slices.SortFunc(relationships, func(a, b [2]int) int {
		if a[0] != b[0] {
			return cmp.Compare(a[0], b[0])
		}
		return cmp.Compare(a[1], b[1])
	})
	slices.Sort(uniques)
	uniques = slices.Compact(uniques)

	ret := make([][]int, uniques[len(uniques)-1]+1)
	for _, r := range relationships {
		ret[r[0]] = append(ret[r[0]], r[1])
		ret[r[1]] = append(ret[r[1]], r[0])
	}
	return ret
}

func getDepths(relationships [][]int) map[int]int {
	var stack []int
	depths := make(map[int]int, len(relationships))
	for k, v := range relationships {
		if len(v) != 2 {
			continue
		}
		stack = append(stack, k)
		depths[k] = 0
	}
	for {
		current_k := stack[0]
		current_depth := depths[current_k]
		stack = stack[1:]

		for _, k2 := range relationships[current_k] {
			if _, ok := depths[k2]; ok {
				continue
			}
			depths[k2] = current_depth + 1
			stack = append(stack, k2)
		}

		if len(stack) == 0 {
			break
		}
	}
	return depths
}

func getCenterId(depths map[int]int) int {
	var mxk int
	mxv := 0
	for k, v := range depths {
		if v > mxv {
			mxk = k
			mxv = v
		}
	}
	return mxk
}

func getCenterDepth(depths map[int]int) int {
	mxv := 0
	for _, v := range depths {
		if v > mxv {
			mxv = v
		}
	}
	return mxv
}
