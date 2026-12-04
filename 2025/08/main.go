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

type box struct {
	x int
	y int
	z int
}

type distance struct {
	idx1, idx2 int
	distance   float64
}

func main() {
	path := "2025/08/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to open the input file")
	}

	rows := strings.Fields(string(data))
	var boxes = make([]box, len(rows))
	for idx, row := range rows {
		coords := strings.Split(row, ",")
		fmt.Println(coords)
		if len(coords) < 3 {
			log.Fatalln("short a coord")
		}
		var coordsInt = make([]int, len(coords))
		for i, coord := range coords {
			c, err := strconv.Atoi(coord)
			if err != nil {
				log.Fatalln("failed to parse coord")
			}
			coordsInt[i] = c
		}
		boxes[idx] = box{coordsInt[0], coordsInt[1], coordsInt[2]}
	}
	var distances = []distance{}
	for i, bi := range boxes {
		for j, bj := range boxes {
			if j <= i {
				continue
			}
			distances = append(distances, distance{idx1: i, idx2: j, distance: euclidean(bi, bj)})
		}
	}
	slices.SortFunc(distances, func(a, b distance) int {
		return cmp.Compare(a.distance, b.distance)
	})

	count := 0
	var circuits = [][]int{}
	var proposal distance
	for {
		proposal = distances[0]
		distances = distances[1:]

		c1, c2 := -1, -1
		for i, circuit := range circuits {
			if slices.Contains(circuit, proposal.idx1) {
				c1 = i
			}
			if slices.Contains(circuit, proposal.idx2) {
				c2 = i
			}
		}
		switch {
		case c1 == c2 && c1 == -1:
			circuits = append(circuits, []int{proposal.idx1, proposal.idx2})
		case c1 == c2:
		case c2 == -1 && c1 != -1:
			circuits[c1] = append(circuits[c1], proposal.idx2)
		case c1 == -1 && c2 != -1:
			circuits[c2] = append(circuits[c2], proposal.idx1)
		case c1 != -1 && c2 != -1 && c1 != c2:
			circuits[c1] = append(circuits[c1], circuits[c2]...)
			circuits = slices.Delete(circuits, c2, c2+1)
		}
		count++
		slices.SortFunc(circuits, func(a, b []int) int {
			return cmp.Compare(len(b), len(a))
		})
		if len(circuits[0]) == len(boxes) {
			break
		}
		if len(distances) == 0 {
			fmt.Println(len(circuits[0]), len(boxes))
			log.Fatalln("ran out of distances")
		}
	}

	fmt.Println(boxes[proposal.idx1].x * boxes[proposal.idx2].x)
}

func StepOne() {
	path := "2025/08/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to open the input file")
	}

	rows := strings.Fields(string(data))
	var boxes = make([]box, len(rows))
	for idx, row := range rows {
		coords := strings.Split(row, ",")
		fmt.Println(coords)
		if len(coords) < 3 {
			log.Fatalln("short a coord")
		}
		var coordsInt = make([]int, len(coords))
		for i, coord := range coords {
			c, err := strconv.Atoi(coord)
			if err != nil {
				log.Fatalln("failed to parse coord")
			}
			coordsInt[i] = c
		}
		boxes[idx] = box{coordsInt[0], coordsInt[1], coordsInt[2]}
	}
	var distances = []distance{}
	for i, bi := range boxes {
		for j, bj := range boxes {
			if j <= i {
				continue
			}
			distances = append(distances, distance{idx1: i, idx2: j, distance: euclidean(bi, bj)})
		}
	}
	slices.SortFunc(distances, func(a, b distance) int {
		return cmp.Compare(a.distance, b.distance)
	})

	count := 0
	var circuits = [][]int{}
	for {
		if count >= 1000 {
			break
		}

		proposal := distances[0]
		distances = distances[1:]

		c1, c2 := -1, -1
		for i, circuit := range circuits {
			if slices.Contains(circuit, proposal.idx1) {
				c1 = i
			}
			if slices.Contains(circuit, proposal.idx2) {
				c2 = i
			}
		}
		switch {
		case c1 == c2 && c1 == -1:
			circuits = append(circuits, []int{proposal.idx1, proposal.idx2})
		case c1 == c2:
		case c2 == -1 && c1 != -1:
			circuits[c1] = append(circuits[c1], proposal.idx2)
		case c1 == -1 && c2 != -1:
			circuits[c2] = append(circuits[c2], proposal.idx1)
		case c1 != -1 && c2 != -1 && c1 != c2:
			circuits[c1] = append(circuits[c1], circuits[c2]...)
			circuits = slices.Delete(circuits, c2, c2+1)
		}
		count++
		if len(distances) == 0 {
			break
		}
	}
	slices.SortFunc(circuits, func(a, b []int) int {
		return cmp.Compare(len(b), len(a))
	})
	fmt.Println(len(circuits[0]) * len(circuits[1]) * len(circuits[2]))
}

func euclidean(a, b box) float64 {
	x := a.x - b.x
	y := a.y - b.y
	z := a.z - b.z
	return math.Sqrt(float64(x*x + y*y + z*z))
}
