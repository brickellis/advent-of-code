package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {
	path := "2026/04/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read the input file")
	}

	codes := []string{strings.ReplaceAll(string(data), "\n", "")}
	cnt := 0
	for _, code := range codes {
		func() {
			defer fmt.Println()
			fmt.Printf("%-10s|", code)
			unique := []rune(code)
			slices.Sort(unique)
			unique = slices.Compact(unique)
			unique = slices.DeleteFunc(unique, func(a rune) bool {
				return a == '?'
			})
			fmt.Printf("%-10s|", string(unique))

			if len(unique) <= 1 {
				cnt++
				fmt.Printf("%d", 1)
				return
			}
			if len(unique) == len(code) {
				cnt += len(unique)
				fmt.Printf("%d", len(unique))
				return
			}

		out:
			for n := len(unique); n < len(code); n++ {
				var repeats = (n + len(code) - 1) / n
				rnes := []rune(code)
				for i := range n {
					var piece = make([]rune, repeats)
					for j := range repeats {
						idx := j*n + i
						if idx >= len(rnes) {
							continue
						}
						piece[j] = rnes[idx]
					}
					slices.Sort(piece)
					piece = slices.Compact(piece)
					piece = slices.DeleteFunc(piece, func(a rune) bool {
						return a == '?' || a == 0
					})
					if len(piece) > 1 {
						continue out
					}
				}
				cnt += n
				fmt.Printf("%d", n)
				return
			}
			fmt.Printf("%d", len(code))
			cnt += len(code)
		}()
	}
	fmt.Println(cnt)
}

func StepOne() {
	path := "2026/04/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read the input file")
	}

	codes := strings.Split(string(data), "\n")
	cnt := 0
	for _, code := range codes {
		func() {

			defer fmt.Println()
			fmt.Printf("%-10s|", code)
			unique := []rune(code)
			slices.Sort(unique)
			unique = slices.Compact(unique)
			unique = slices.DeleteFunc(unique, func(a rune) bool {
				return a == '?'
			})
			fmt.Printf("%-10s|", string(unique))

			if len(unique) <= 1 {
				cnt++
				fmt.Printf("%d", 1)
				return
			}
			if len(unique) == len(code) {
				cnt += len(unique)
				fmt.Printf("%d", len(unique))
				return
			}

		out:
			for n := len(unique); n < len(code); n++ {
				var repeats = (n + len(code) - 1) / n
				rnes := []rune(code)
				for i := range n {
					var piece = make([]rune, repeats)
					for j := range repeats {
						idx := j*n + i
						if idx >= len(rnes) {
							continue
						}
						piece[j] = rnes[idx]
					}
					slices.Sort(piece)
					piece = slices.Compact(piece)
					piece = slices.DeleteFunc(piece, func(a rune) bool {
						return a == '?' || a == 0
					})
					if len(piece) > 1 {
						continue out
					}
				}
				cnt += n
				fmt.Printf("%d", n)
				return
			}
			fmt.Printf("%d", len(code))
			cnt += len(code)
		}()
	}
	fmt.Println(cnt)
}
