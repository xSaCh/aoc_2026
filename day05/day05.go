package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part2(f))
}

type BtnOpt int

const (
	OptAdd BtnOpt = iota
	OptMul
	OptDiv
	OptReplace
	OptOct
	OptBksp
)

type Button struct {
	Value       int
	SecondValue int
	opt         BtnOpt
	raw         string
}

func part1(input io.Reader) int {
	parsedBtns := parseInputBtns(input)
	seen := map[int]bool{}
	sum := 0
	for i := range parsedBtns {
		for j := range parsedBtns {
			for k := range parsedBtns {
				num := pressBtn(parsedBtns[i], pressBtn(parsedBtns[j], pressBtn(parsedBtns[k], 0)))
				if !seen[num] {
					sum += num
				}
				seen[num] = true

			}
		}
	}

	return sum
}

func part2(input io.Reader) int {
	parsedBtns := parseInputBtns(input)
	seen := map[int]bool{}
	sum := 0
	q := []int{0}
	for len(q) != 0 {
		cur := q[0]
		q = q[1:]
		for _, btn := range parsedBtns {
			num := pressBtn(btn, cur)
			if num > 9999 {
				continue
			}
			if !seen[num] {
				sum += num
				seen[num] = true
				q = append(q, num)
			}
		}
	}
	return sum

}
func parseInputBtns(input io.Reader) []Button {
	sc := bufio.NewScanner(input)
	parsedBtns := make([]Button, 0)
	for sc.Scan() {
		inps := strings.Split(sc.Text(), " ")
		for i, inp := range inps {
			btn := inp[1 : len(inp)-1]
			switch {
			case btn == "oct":
				parsedBtns = append(parsedBtns, Button{opt: OptOct})
			case btn == "bksp":
				parsedBtns = append(parsedBtns, Button{opt: OptBksp})
			case btn[0] == '*':
				parsedBtns = append(parsedBtns, Button{Value: int(btn[1] - '0'), opt: OptMul})
			case btn[0] == '/':
				parsedBtns = append(parsedBtns, Button{Value: int(btn[1] - '0'), opt: OptDiv})
			case strings.Contains(btn, "->"):
				parts := strings.Split(btn, "->")
				parsedBtns = append(parsedBtns, Button{Value: int(parts[0][0] - '0'), SecondValue: int(parts[1][0] - '0'), opt: OptReplace})
			default:
				parsedBtns = append(parsedBtns, Button{Value: int(btn[0] - '0'), opt: OptAdd})
			}
			parsedBtns[i].raw = inp
		}
	}
	return parsedBtns
}

func pressBtn(btn Button, input int) int {
	switch btn.opt {
	case OptAdd:
		return (input * 10) + btn.Value
	case OptMul:
		return input * btn.Value
	case OptDiv:
		return input / btn.Value
	case OptReplace:
		val, _ := strconv.Atoi(strings.ReplaceAll(fmt.Sprintf("%d", input), fmt.Sprintf("%d", btn.Value), fmt.Sprintf("%d", btn.SecondValue)))
		return val
	case OptOct:
		return toOctalInt(input)
	case OptBksp:
		return input / 10
	default:
		return input
	}

}

func toOctalInt(n int) int {
	octal, place := 0, 1
	for n > 0 {
		octal += (n % 8) * place
		n /= 8
		place *= 10
	}
	return octal
}
