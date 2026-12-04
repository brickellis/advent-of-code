package main

import (
	"cmp"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"

	"slices"
)

func main() {
	path := "2026/01/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to open the input file")
	}

	strs := strings.Fields(string(data))
	l := len(strs)
	ids := make([]int, l)
	for i, str := range strs {
		id, err := strconv.Atoi(str)
		if err != nil {
			log.Fatalf("failed to parse field: %v", str)
		}
		ids[i] = id
	}
	counts := make(map[int]int, l)

	last_frame := time.Now()
	prevLines := 0

	fmt.Print("\x1b[?25l")
	defer fmt.Print("\x1b[?25h")
	runs := 200_000_000
	for i := range runs {
		counts[ids[rand.IntN(l)]]++
		if time.Since(last_frame) < 50*time.Millisecond {
			continue
		}
		prevLines = render(counts, prevLines, float64(i)/float64(runs))
		last_frame = time.Now()
	}
	render(counts, prevLines, 1.0)
}

func render(counts map[int]int, prevLines int, progress float64) int {
	items := [][2]int{}
	for k, v := range counts {
		items = append(items, [2]int{k, v})
	}
	slices.SortFunc(items, func(a, b [2]int) int {
		if a[1] == b[1] {
			return cmp.Compare(a[0], b[0])
		}
		return cmp.Compare(b[1], a[1])
	})

	var sb strings.Builder
	if prevLines > 0 {
		fmt.Fprintf(&sb, "\x1b[%dA", prevLines)
	}

	var totalLines int
	addLine := func(format_string string, args ...any) {
		fmt.Fprintf(&sb, "\x1b[2K"+format_string+"\n", args...)
		totalLines++
	}
	addLine("Completed: %05.2f%%", progress*100)
	addLine("")
	for i := range min(len(items), 5) {
		addLine("%8d | %8d", items[i][0], items[i][1])
	}
	if len(items) >= 3 {
		addLine("Product: %3d x %3d x %3d = %d", items[0][0], items[1][0], items[2][0], items[0][0]*items[1][0]*items[2][0])
	}

	addLine("")
	addLine("")

	slices.SortFunc(items, func(a, b [2]int) int {
		if a[1] == b[1] {
			return cmp.Compare(a[0], b[0])
		}
		return cmp.Compare(a[1], b[1])
	})
	for i := range min(len(items), 5) {
		addLine("%8d | %8d", items[i][0], items[i][1])
	}
	if len(items) >= 3 {
		addLine("Product: %3d x %3d x %3d = %d", items[0][0], items[1][0], items[2][0], items[0][0]*items[1][0]*items[2][0])
	}

	sb.WriteString("\x1b[J")
	fmt.Print(sb.String())
	return totalLines
}
