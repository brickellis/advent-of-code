package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

type buttonType uint8

type button struct {
	v  string
	v2 string
	t  buttonType
}

func (b button) String() string {
	return fmt.Sprintf("%10s | %s | %s", buttonTypeStrings[b.t], b.v, b.v2)
}

const (
	APPEND buttonType = iota
	MULTIPLY
	DIVIDE
	REPLACE
	OCTAL
	BACKSPACE
)

var buttonTypeStrings = [6]string{"Append", "Multiply", "Divide", "Replace", "Octal", "Backspace"}
var buttonTypeFuncs = [6]func(a, b, c string) string{btnAppend, btnMultiply, btnDivide, btnReplace, btnOctal, btnBackspace}

func main() {
	path := "2026/05/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	buttonStrs := strings.Fields(string(data))
	var buttons []button
	for _, buttonStr := range buttonStrs {
		switch {
		case buttonStr == "[oct]":
			buttons = append(buttons, button{t: OCTAL})
		case buttonStr == "[bksp]":
			buttons = append(buttons, button{t: BACKSPACE})
		case strings.Contains(buttonStr, "->"):
			buttons = append(buttons, button{t: REPLACE, v: buttonStr[1:2], v2: buttonStr[4:5]})
		case strings.Contains(buttonStr, "/"):
			buttons = append(buttons, button{t: DIVIDE, v: buttonStr[2:3]})
		case strings.Contains(buttonStr, "*"):
			buttons = append(buttons, button{t: MULTIPLY, v: buttonStr[2:3]})
		case len(buttonStr) == 3:
			buttons = append(buttons, button{t: APPEND, v: buttonStr[1:2]})
		}
	}
	resi := results{}
	getBtnResults2(buttons, "0", &resi)

	var sum int
	for _, i := range resi.vals {
		sum += i
	}
	fmt.Println(resi.vals)
	fmt.Println(sum)
}

func StepOne() {
	path := "2026/05/test_input.dat"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln("failed to read input file")
	}
	buttonStrs := strings.Fields(string(data))
	var buttons []button
	for _, buttonStr := range buttonStrs {
		switch {
		case buttonStr == "[oct]":
			buttons = append(buttons, button{t: OCTAL})
		case buttonStr == "[bksp]":
			buttons = append(buttons, button{t: BACKSPACE})
		case strings.Contains(buttonStr, "->"):
			buttons = append(buttons, button{t: REPLACE, v: buttonStr[1:2], v2: buttonStr[4:5]})
		case strings.Contains(buttonStr, "/"):
			buttons = append(buttons, button{t: DIVIDE, v: buttonStr[2:3]})
		case strings.Contains(buttonStr, "*"):
			buttons = append(buttons, button{t: MULTIPLY, v: buttonStr[2:3]})
		case len(buttonStr) == 3:
			buttons = append(buttons, button{t: APPEND, v: buttonStr[1:2]})
		}
	}

	res := getBtnResults(buttons, "0", 3)

	slices.Sort(res)
	res = slices.Compact(res)

	resi := []int{}
	for _, r := range res {
		if r == "" {
			continue
		}
		i, err := strconv.Atoi(r)
		if err != nil {
			log.Fatalln("failed to convert final r")
		}
		resi = append(resi, i)
	}

	slices.Sort(resi)
	resi = slices.Compact(resi)
	var sum int
	for _, i := range resi {
		sum += i
	}
	fmt.Println(resi)
	fmt.Println(sum)
}

type results struct {
	vals []int
	mu   sync.RWMutex
}

func getBtnResults2(buttons []button, current string, result *results) {
	if len(current) > 4 || current == "" {
		return
	}
	currenti, err := strconv.Atoi(current)
	if err != nil {
		log.Fatalln("failed to read current")
	}
	result.mu.RLock()
	if slices.Contains(result.vals, currenti) {
		result.mu.RUnlock()
		return
	}
	result.mu.RUnlock()

	result.mu.Lock()
	if slices.Contains(result.vals, currenti) {
		return
	}
	result.vals = append(result.vals, currenti)
	result.mu.Unlock()

	fmt.Println(buttons)
	for _, btn := range buttons {
		a := checkIfNil(current, btn.v, btn.v2, buttonTypeFuncs[btn.t])
		getBtnResults2(buttons, a, result)
	}
	return
}

func getBtnResults(buttons []button, current string, depth int) []string {
	if depth == 0 {
		return nil
	}
	var res = []string{}
	for _, btn := range buttons {
		a := checkIfNil(current, btn.v, btn.v2, buttonTypeFuncs[btn.t])
		res = append(res, a)
		res = append(res, getBtnResults(buttons, a, depth-1)...)
	}
	return res
}

func checkIfNil(a, b, c string, f func(a, b, c string) string) string {
	if a == "" {
		return ""
	}
	return f(a, b, c)
}

func btnAppend(a, b, c string) string {
	c = a
	return a + b
}

func btnBackspace(a, b, c string) string {
	b = a
	c = a
	_, size := utf8.DecodeLastRuneInString(a)
	if size == 0 {
		return ""
	}
	return a[:len(a)-size]
}

func btnMultiply(a, b, c string) string {
	c = a
	ai, err := strconv.Atoi(a)
	if err != nil {
		log.Fatalln("failed to convert multiply ai")
	}
	bi, err := strconv.Atoi(b)
	if err != nil {
		log.Fatalln("failed to convert multiply bi")
	}

	return strconv.Itoa(ai * bi)
}

func btnDivide(a, b, c string) string {
	c = a
	ai, err := strconv.Atoi(a)
	if err != nil {
		log.Fatalln("failed to convert divide ai")
	}
	bi, err := strconv.Atoi(b)
	if err != nil {
		log.Fatalln("failed to convert divide bi")
	}

	return strconv.Itoa(ai / bi)
}

func btnReplace(a, b, c string) string {
	return strings.ReplaceAll(a, b, c)
}

func btnOctal(a, b, c string) string {
	b = a
	c = a
	ai, err := strconv.Atoi(a)
	if err != nil {
		log.Fatalln("failed to convert divide ai")
	}
	return strconv.FormatInt(int64(ai), 8)
}
