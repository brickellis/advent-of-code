package main

import (
	"fmt"
	"log"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type clueType int

const (
	clueAt clueType = iota
	clueRel
	clueBetween
	clueExtend
)

type clue struct {
	id     string
	t      clueType
	coords [2]int
	src    string
	src2   string
	set    bool
}

type equation struct {
	eq  map[string]float64
	res [2]float64
}

const eps = 1e-9

func parseCoords(coords string) [2]float64 {
	xStr, yStr, found := strings.Cut(coords, ",")
	if !found {
		log.Fatalln("failed to split coords")
	}
	x, err := strconv.ParseFloat(xStr, 64)
	if err != nil {
		log.Fatalln("failed to convert x")
	}
	y, err := strconv.ParseFloat(yStr, 64)
	if err != nil {
		log.Fatalln("failed to convert y")
	}
	return [2]float64{x, y}
}

func main() {
	path := "2026/07/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	rows := strings.Split(string(data), "\n")
	target := rows[len(rows)-1]
	rows = rows[:len(rows)-2]
	equations := make([]equation, len(rows))
	for i, row := range rows {
		id, coordsStr, found := strings.Cut(row, " is at ")
		if found {
			coords := parseCoords(coordsStr)
			equations[i] = equation{eq: map[string]float64{id: 1}, res: coords}
			continue
		}
		id, between, found := strings.Cut(row, " is between ")
		if found {
			id1, id2, found2 := strings.Cut(between, " and ")
			if !found2 {
				log.Fatalln("failed to split ids")
			}
			equations[i] = equation{eq: map[string]float64{id: 2, id1: -1, id2: -1}, res: [2]float64{0, 0}}
			continue
		}
		id, loc, found := strings.Cut(row, " is ")
		if found {
			coordsStr, src, found2 := strings.Cut(loc, " from ")
			if !found2 {
				log.Fatalln("failed to separate coords and id")
			}
			coords := parseCoords(coordsStr)
			equations[i] = equation{eq: map[string]float64{id: 1, src: -1}, res: coords}
			continue
		}
		log.Fatalln("failed to sort clue into type")
	}
	var unique []string
	for _, eq := range equations {
		unique = slices.AppendSeq(unique, maps.Keys(eq.eq))
	}
	slices.Sort(unique)
	unique = slices.Compact(unique)
	id_indices := make(map[string]int, len(unique))
	for i, k := range unique {
		id_indices[k] = i
	}
	m, n := len(equations), len(unique)+2
	matrix := make([][]float64, m)
	for i, eq := range equations {
		matrix[i] = make([]float64, n)
		for k, v := range eq.eq {
			matrix[i][id_indices[k]] = v
		}
		matrix[i][n-2] = eq.res[0]
		matrix[i][n-1] = eq.res[1]
	}

	idx := 0
	for j := range n - 2 {
		mxi := 0
		var mxv float64 = 0
		for search := idx; search < m; search++ {
			v := matrix[search][j]
			if math.Abs(v) <= math.Abs(mxv) {
				continue
			}
			mxi = search
			mxv = v
		}
		if math.Abs(mxv) < eps {
			continue
		}
		matrix[idx], matrix[mxi] = matrix[mxi], matrix[idx]
		mult := matrix[idx][j]
		for j2 := range n {
			matrix[idx][j2] /= mult
		}

		for i := range m {
			v := matrix[i][j]
			if i == idx || math.Abs(v) < eps {
				continue
			}
			for j2 := range n {
				matrix[i][j2] -= matrix[idx][j2] * v
			}
		}
		idx++
	}

	for _, row := range matrix {
		isEmpty := true
		for j := range n - 2 {
			if row[j] != 0 {
				isEmpty = false
			}
		}
		if !isEmpty {
			continue
		}
		if row[n-2] != 0 || row[n-1] != 0 {
			log.Fatalln("zeroed row with non-zero target")
		}
	}

	targetCol := id_indices[target]
	var targetRow int
	for i := range m {
		for j := range n {
			if j == targetCol && matrix[i][j] == 1 {
				targetRow = i
			}
			if matrix[i][j] != 0 {
				break
			}
		}
	}
	fmt.Printf("%v,%v\n", matrix[targetRow][n-2], matrix[targetRow][n-1])
}

func PrintMatrix(matrix [][]float64) {
	var sb strings.Builder
	for _, row := range matrix {
		for _, cell := range row {
			fmt.Fprintf(&sb, "%4.1f ", cell)
		}
		fmt.Fprint(&sb, "\n")
	}
	fmt.Print(sb.String())
}

func StepTwoFail() {
	path := "2026/07/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	rows := strings.Split(string(data), "\n")
	var clues []clue
	for _, row := range rows {
		id, coords, found := strings.Cut(row, " is at ")
		if found {
			x, y, found2 := strings.Cut(coords, ",")
			if !found2 {
				log.Fatalln("failed to split coords")
			}
			xInt, err := strconv.Atoi(x)
			if err != nil {
				log.Fatalln("failed to convert x")
			}
			yInt, err := strconv.Atoi(y)
			if err != nil {
				log.Fatalln("failed to convert y")
			}
			clues = append(clues, clue{t: clueAt, id: id, coords: [2]int{xInt, yInt}, set: true})
			continue
		}
		id, between, found := strings.Cut(row, " is between ")
		if found {
			id1, id2, found2 := strings.Cut(between, " and ")
			if !found2 {
				log.Fatalln("failed to split ids")
			}
			clues = append(clues, clue{t: clueBetween, id: id, src: id1, src2: id2, set: false})
			clues = append(clues, clue{t: clueExtend, id: id1, src: id, src2: id2, set: false})
			clues = append(clues, clue{t: clueExtend, id: id2, src: id, src2: id1, set: false})
			continue
		}
		id, loc, found := strings.Cut(row, " is ")
		if found {
			coords, src, found2 := strings.Cut(loc, " from ")
			if !found2 {
				log.Fatalln("failed to separate coords and id")
			}
			x, y, found2 := strings.Cut(coords, ",")
			if !found2 {
				log.Fatalln("failed to split coords")
			}
			xInt, err := strconv.Atoi(x)
			if err != nil {
				log.Fatalln("failed to convert x")
			}
			yInt, err := strconv.Atoi(y)
			if err != nil {
				log.Fatalln("failed to convert y")
			}
			clues = append(clues, clue{t: clueRel, id: id, coords: [2]int{xInt, yInt}, src: src, set: false})
			clues = append(clues, clue{t: clueRel, id: src, coords: [2]int{-xInt, -yInt}, src: id, set: false})
			continue
		}
		log.Fatalln("failed to sort clue into type")
	}

	for {
		progress := false
		for i, c := range clues {
			src := getClueById(clues, c.src)
			if c.set || src.set == false {
				continue
			}
			if c.t == clueRel {
				newCoords := [2]int{src.coords[0] + c.coords[0], src.coords[1] + c.coords[1]}
				clues[i] = clue{t: c.t, id: c.id, coords: newCoords, set: true}
				progress = true
			}
			if c.t == clueBetween {
				src2 := getClueById(clues, c.src2)
				if !src2.set {
					continue
				}
				newCoords := [2]int{(src.coords[0] + src2.coords[0]) / 2, (src.coords[1] + src2.coords[1]) / 2}
				clues[i] = clue{t: c.t, id: c.id, coords: newCoords, set: true}
				progress = true
			}
			if c.t == clueExtend {
				src2 := getClueById(clues, c.src2)
				if !src2.set {
					continue
				}
				newCoords := [2]int{(src.coords[0]*2 - src2.coords[0]) / 2, (src.coords[1]*2 - src2.coords[1]) / 2}
				clues[i] = clue{t: c.t, id: c.id, coords: newCoords, set: true}
				progress = true
			}
		}
		if !progress {
			break
		}
	}
	for _, c := range clues {
		fmt.Printf("%+v\n", c)
	}
}

func getClueById(clues []clue, id string) clue {
	for _, c := range clues {
		if id == c.id && c.set {
			return c
		}
	}
	return clue{}
}

func StepOne() {
	path := "2026/07/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	rows := strings.Split(string(data), "\n")
	clues := make([]clue, len(rows))
	for i, row := range rows {
		id, coords, found := strings.Cut(row, " is at ")
		if found {
			x, y, found2 := strings.Cut(coords, ",")
			if !found2 {
				log.Fatalln("failed to split coords")
			}
			xInt, err := strconv.Atoi(x)
			if err != nil {
				log.Fatalln("failed to convert x")
			}
			yInt, err := strconv.Atoi(y)
			if err != nil {
				log.Fatalln("failed to convert y")
			}
			clues[i] = clue{t: clueAt, id: id, coords: [2]int{xInt, yInt}, set: true}
			continue
		}
		id, between, found := strings.Cut(row, " is between ")
		if found {
			id1, id2, found2 := strings.Cut(between, " and ")
			if !found2 {
				log.Fatalln("failed to split ids")
			}
			clues[i] = clue{t: clueBetween, id: id, src: id1, src2: id2, set: false}
			continue
		}
		id, loc, found := strings.Cut(row, " is ")
		if found {
			coords, src, found2 := strings.Cut(loc, " from ")
			if !found2 {
				log.Fatalln("failed to separate coords and id")
			}
			x, y, found2 := strings.Cut(coords, ",")
			if !found2 {
				log.Fatalln("failed to split coords")
			}
			xInt, err := strconv.Atoi(x)
			if err != nil {
				log.Fatalln("failed to convert x")
			}
			yInt, err := strconv.Atoi(y)
			if err != nil {
				log.Fatalln("failed to convert y")
			}
			clues[i] = clue{t: clueRel, id: id, coords: [2]int{xInt, yInt}, src: src, set: false}
			continue
		}
		log.Fatalln("failed to sort clue into type")
	}

	for {
		for i, c := range clues {
			src := getClueById(clues, c.src)
			if c.set || src.set == false {
				continue
			}
			if c.t == clueRel {
				newCoords := [2]int{src.coords[0] + c.coords[0], src.coords[1] + c.coords[1]}
				clues[i] = clue{t: c.t, id: c.id, coords: newCoords, set: true}
			}
			if c.t == clueBetween {
				src2 := getClueById(clues, c.src2)
				if !src2.set {
					continue
				}
				newCoords := [2]int{(src.coords[0] + src2.coords[0]) / 2, (src.coords[1] + src2.coords[1]) / 2}
				clues[i] = clue{t: c.t, id: c.id, coords: newCoords, set: true}
			}
		}
		if getClueById(clues, "SHOVEL").set {
			break
		}
	}
	fmt.Println(getClueById(clues, "SHOVEL").coords)
	// for _, c := range clues {
	// 	fmt.Printf("%+v\n", c)
	// }
}
