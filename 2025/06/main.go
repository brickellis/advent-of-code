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
	path := "2025/06/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}

	rows := strings.Split(string(data), "\n")
	operations := strings.Fields(rows[len(rows)-1])
	rows = rows[:len(rows)-1]
	if len(rows[0]) < len(rows) {
		log.Fatalln("the number of rows is greater than the length of a row")
	}

	dim := len(rows[0])
	grid := make([][]rune, dim)

	for i, row := range rows {
		grid[i] = []rune(row)
	}
	for i := len(rows); i < dim; i++ {
		grid[i] = slices.Repeat([]rune{' '}, dim)
	}

	for i := range dim - 1 {
		for j := i + 1; j < dim; j++ {
			tmp := grid[i][j]
			grid[i][j] = grid[j][i]
			grid[j][i] = tmp
		}
	}
	var newRows []string
	for _, rowRunes := range grid {
		newRows = append(newRows, string(rowRunes))
	}
	newData := strings.ReplaceAll(strings.Join(newRows, "\n"), " ", "")
	computations := strings.Split(newData, "\n\n")
	var sum int
	for i, computation := range computations {
		figs := strings.Fields(computation)
		op := operations[i]

		if op == "*" {
			total := 1
			for _, fig := range figs {
				n, _ := strconv.Atoi(fig)
				total *= n
			}
			sum += total
		}
		if op == "+" {
			total := 0
			for _, fig := range figs {
				n, _ := strconv.Atoi(fig)
				total += n
			}
			sum += total
		}
	}
	fmt.Println(sum)
}

func StepOne() {
	path := "2025/06/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}

	rows := strings.Split(string(data), "\n")

	var computations [][]int
	for i := range len(rows) - 1 {
		if rows[i] == "" {
			continue
		}

		cols := strings.Fields(rows[i])
		if i == 0 {
			computations = make([][]int, len(cols))
		}

		for j, col := range cols {
			v, err := strconv.Atoi(col)
			if err != nil {
				log.Fatalln("failed to convert value")
			}
			computations[j] = append(computations[j], v)
		}
	}

	sum := 0

	for i := range len(computations) {
		cols := strings.Fields(rows[len(rows)-1])
		if cols[i] == "*" {
			total := 1
			for _, fig := range computations[i] {
				total *= fig
			}
			sum += total
		}
		if cols[i] == "+" {
			total := 0
			for _, fig := range computations[i] {
				total += fig
			}
			sum += total
		}
	}
	fmt.Println(sum)
}
