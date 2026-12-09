package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}

type btnCode int

const (
	btnAppend btnCode = iota
	btnMultiply
	btnDivide
	btnReplace
	btnOctal
	btnBackspace
)

type button struct {
	code btnCode
	data []int
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func itoa(num int) string { return strconv.Itoa(num) }

func atoi(num string) int {
	res, _ := strconv.Atoi(num)
	return res
}

func parseInput(input string) []button {
	rawButtons := strings.Fields(input)

	buttons := make([]button, 0, len(rawButtons))
	for _, raw := range rawButtons {
		raw = strings.Trim(raw, "[]")

		switch {
		case raw == "oct":
			buttons = append(buttons, button{code: btnOctal})
		case raw == "bksp":
			buttons = append(buttons, button{code: btnBackspace})
		case len(raw) == 1 && isDigit(raw[0]):
			buttons = append(buttons, button{code: btnAppend, data: []int{atoi(raw[0:1])}})
		case len(raw) == 2 && isDigit(raw[1]):
			var code btnCode
			switch raw[0] {
			case '*':
				code = btnMultiply
			case '/':
				code = btnDivide
			}
			buttons = append(buttons, button{code: code, data: []int{atoi(raw[1:2])}})
		case strings.Contains(raw, "->"):
			buttons = append(buttons, button{code: btnReplace, data: []int{atoi(raw[0:1]), atoi(raw[3:4])}})
		}
	}
	return buttons
}

func applyButton(btn button, num int) int {
	switch btn.code {
	case btnAppend:
		num = num*10 + btn.data[0]
	case btnMultiply:
		num *= btn.data[0]
	case btnDivide:
		num /= btn.data[0]
	case btnReplace:
		num = atoi(strings.ReplaceAll(itoa(num), itoa(btn.data[0]), itoa(btn.data[1])))
	case btnOctal:
		num = atoi(strconv.FormatInt(int64(num), 8))
	case btnBackspace:
		num /= 10
	}
	return num
}

func sumKeys(m map[int]bool) int {
	sum := 0
	for k := range m {
		sum += k
	}
	return sum
}

func part1(input string) int {
	buttons := parseInput(input)
	seen := make(map[int]bool)
	seen[0] = true

	for _, a := range buttons {
		for _, b := range buttons {
			for _, c := range buttons {
				seen[applyButton(c, applyButton(b, applyButton(a, 0)))] = true
			}
		}
	}

	return sumKeys(seen)
}

func part2(input string) int {
	buttons := parseInput(input)
	seen := make(map[int]bool)
	seen[0] = true
	todo := []int{0}

	for len(todo) > 0 {
		next := todo[0]
		todo = todo[1:]

		for _, button := range buttons {
			res := applyButton(button, next)
			if res > 9999 || seen[res] {
				continue
			}
			seen[res] = true
			todo = append(todo, res)
		}
	}

	return sumKeys(seen)
}
