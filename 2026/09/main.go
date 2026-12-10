package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type dir uint8

func (d dir) String() string {
	switch d {
	case UPLEFT:
		return "J"
	case UPRIGHT:
		return "L"
	case UPDOWN:
		return "|"
	case DOWNLEFT:
		return "7"
	case DOWNRIGHT:
		return "F"
	case LEFTRIGHT:
		return "-"
	case DAMAGED:
		return "."
	case OBSTRUCTED:
		return "#"
	}
	log.Fatalln("failed to convert dir to string")
	return ""
}

const (
	UP dir = 1 << iota
	RIGHT
	DOWN
	LEFT
	DAMAGED
	OBSTRUCTED
)

const (
	UPLEFT    = UP | LEFT
	UPDOWN    = UP | DOWN
	UPRIGHT   = UP | RIGHT
	DOWNLEFT  = DOWN | LEFT
	DOWNRIGHT = DOWN | RIGHT
	LEFTRIGHT = LEFT | RIGHT
)

var runeDir = map[rune]dir{
	'J': UPLEFT,
	'|': UPDOWN,
	'L': UPRIGHT,
	'7': DOWNLEFT,
	'F': DOWNRIGHT,
	'-': LEFTRIGHT,
	'.': DAMAGED,
	'#': OBSTRUCTED,
}

type matrix [][]dir

func (m matrix) String() string {
	var sb strings.Builder
	for i := range m {
		for j := range m[i] {
			fmt.Fprint(&sb, m[i][j])
		}
		fmt.Fprint(&sb, "\n")
	}
	return sb.String()
}

func (d dir) isUp() bool {
	return d&UP != 0
}

func (d dir) isLeft() bool {
	return d&LEFT != 0
}

func (d dir) isRight() bool {
	return d&RIGHT != 0
}

func (d dir) isDown() bool {
	return d&DOWN != 0
}

func main() {
	path := "2026/09/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read the input file")
	}
	grids := strings.Split(strings.TrimSpace(string(data)), "\n\n")
	for _, grid := range grids {
		rows := strings.Fields(grid)
		m := make(matrix, len(rows))
		for i, row := range rows {
			m[i] = make([]dir, len(row))
			for j, char := range row {
				var ok bool
				m[i][j], ok = runeDir[char]
				if !ok {
					log.Fatalln("failed to find correct dir for rune")
				}
			}
		}
		fmt.Println(m)
		var ok bool
		m, ok = solveGridInit(m)
		if !ok {
			fmt.Println(m)
			log.Fatalln("failed to solve the grid")
		}
		fmt.Println(m)

		bonus := map[dir]int{
			UPDOWN:    2,
			LEFTRIGHT: 3,
			DOWNRIGHT: 5,
			DOWNLEFT:  7,
			UPRIGHT:   11,
			UPLEFT:    13,
		}
		total := 0
		for i := range m {
			for j, d := range m[i] {
				total += bonus[d] * (1 + i + j*1000)
			}
		}
		fmt.Println(total)
	}
}

type solver struct {
	m          matrix
	needed     int
	dimm, dimn int
}

func solveGridInit(m matrix) (matrix, bool) {
	var needed int
	for i := range m {
		for j := range m[0] {
			if m[i][j] != OBSTRUCTED {
				needed++
			}
		}
	}
	s := &solver{m: m, dimm: len(m), dimn: len(m[0]), needed: needed}

	for {
		done := true
		for i := range s.m {
			for j := range s.m[i] {
				if s.m[i][j] != DAMAGED {
					continue
				}
				options := getValid(s, i, j)
				if len(options) == 1 {
					s.m[i][j] = options[0]
					done = false
				}
				if len(options) == 0 {
					log.Fatalf("zero options at row %d, col %d", i, j)
					return s.m, false
				}
			}
		}
		if done {
			break
		}
	}
	ok := solveGrid(s)
	return s.m, ok
}

func solveGrid(s *solver) bool {
	var stack [][2]int
	for i := range s.m {
		for j := range s.m[i] {
			stack = append(stack, [2]int{i, j})
		}
	}
	var definedHere [][2]int
	for len(stack) > 0 {
		current := stack[0]
		stack = stack[1:]
		if s.m[current[0]][current[1]] != DAMAGED {
			continue
		}

		validd := getValid(s, current[0], current[1])
		if len(validd) == 1 {
			s.m[current[0]][current[1]] = validd[0]
			stack = append(stack, s.getNeighbors(current)...)
			definedHere = append(definedHere, current)
		}
		if len(validd) == 0 {
			s.undo(definedHere)
			return false
		}

		if len(stack) == 0 {
			break
		}
	}
	for _, d := range definedHere {
		loopSize := s.getLoopSize(d)
		if loopSize != 0 && loopSize != s.needed {
			s.undo(definedHere)
			return false
		}
	}
	if s.getLoopSize([2]int{0, 0}) == s.needed {
		return true
	}
	next, fewest := [2]int{-1, -1}, 0
	for i := range s.m {
		for j := range s.m[i] {
			if s.m[i][j] != DAMAGED {
				continue
			}
			if n := len(getValid(s, i, j)); next[0] < 0 || n < fewest {
				next, fewest = [2]int{i, j}, n
			}
		}
	}
	if next[0] < 0 {
		s.undo(definedHere)
		return false
	}
	for _, d := range getValid(s, next[0], next[1]) {
		s.m[next[0]][next[1]] = d
		size := s.getLoopSize(next)
		if (size == 0 || size == s.needed) && solveGrid(s) {
			return true
		}
		s.m[next[0]][next[1]] = DAMAGED
	}
	s.undo(definedHere)
	return false
}

func (s *solver) nextCell(cur, prev [2]int) ([2]int, bool) {
	d := s.m[cur[0]][cur[1]]
	for _, sd := range []dir{UP, RIGHT, DOWN, LEFT} {
		if d&sd == 0 {
			continue
		}
		neighbour := func(c [2]int, d dir) [2]int {
			switch d {
			case UP:
				return [2]int{c[0] - 1, c[1]}
			case DOWN:
				return [2]int{c[0] + 1, c[1]}
			case LEFT:
				return [2]int{c[0], c[1] - 1}
			case RIGHT: // RIGHT
				return [2]int{c[0], c[1] + 1}
			}
			log.Fatalln("failed to apply direction to get neighbor")
			return [2]int{}
		}
		n := neighbour(cur, sd)
		if n == prev {
			continue
		}
		if n[0] < 0 || n[0] >= s.dimm || n[1] < 0 || n[1] >= s.dimn {
			return n, false
		}
		opposite := map[dir]dir{UP: DOWN, DOWN: UP, LEFT: RIGHT, RIGHT: LEFT}
		if s.m[n[0]][n[1]]&opposite[sd] == 0 {
			return n, false
		}
		return n, true
	}
	return [2]int{}, false
}

func getValid(s *solver, i, j int) []dir {
	var validd []dir
	for _, d := range []dir{UPLEFT, UPRIGHT, UPDOWN, DOWNLEFT, DOWNRIGHT, LEFTRIGHT} {
		if i == 0 && d.isUp() {
			continue
		}
		if i == s.dimm-1 && d.isDown() {
			continue
		}
		if j == 0 && d.isLeft() {
			continue
		}
		if j == s.dimn-1 && d.isRight() {
			continue
		}
		if d.isUp() && !(s.m[i-1][j].isDown() || s.m[i-1][j] == DAMAGED) {
			continue
		}
		if d.isDown() && !(s.m[i+1][j].isUp() || s.m[i+1][j] == DAMAGED) {
			continue
		}
		if d.isLeft() && !(s.m[i][j-1].isRight() || s.m[i][j-1] == DAMAGED) {
			continue
		}
		if d.isRight() && !(s.m[i][j+1].isLeft() || s.m[i][j+1] == DAMAGED) {
			continue
		}
		if i > 0 && !d.isUp() && s.m[i-1][j].isDown() {
			continue
		}
		if i < s.dimm-1 && !d.isDown() && s.m[i+1][j].isUp() {
			continue
		}
		if j > 0 && !d.isLeft() && s.m[i][j-1].isRight() {
			continue
		}
		if j < s.dimn-1 && !d.isRight() && s.m[i][j+1].isLeft() {
			continue
		}
		validd = append(validd, d)
	}

	return validd
}

func (s *solver) getNeighbors(c [2]int) [][2]int {
	i, j := c[0], c[1]
	var neighbors [][2]int
	if i != 0 {
		neighbors = append(neighbors, [2]int{i - 1, j})
	}
	if j != 0 {
		neighbors = append(neighbors, [2]int{i, j - 1})
	}
	if i != s.dimm-1 {
		neighbors = append(neighbors, [2]int{i + 1, j})
	}
	if j != s.dimn-1 {
		neighbors = append(neighbors, [2]int{i, j + 1})
	}
	return neighbors
}

func (s *solver) undo(coordss [][2]int) {
	for _, c := range coordss {
		s.m[c[0]][c[1]] = DAMAGED
	}
}

func (s *solver) getLoopSize(current [2]int) int {
	if s.m[current[0]][current[1]]&(UP|RIGHT|DOWN|LEFT) == 0 {
		return 0
	}

	cur, prev := current, [2]int{-1, -1}
	size := 0
	for {
		size++
		next, ok := s.nextCell(cur, prev)
		if !ok {
			return 0
		}
		if next == current {
			return size
		}
		prev, cur = cur, next
	}
}
