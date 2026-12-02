package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part2(f))
}

var pattern = map[rune]int{
	'r': 6,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func mod(a, b int) int {
	return (a%b + b) % b
}

func part1(input io.Reader) int {
	sc := bufio.NewScanner(input)
	sc.Scan()
	program := sc.Text()

	distance := 0
	prevPos := 0
	for _, w := range program {
		curDis := mod(pattern[w]-prevPos, 6)
		if curDis == 0 {
			curDis = 6
		}
		distance += curDis
		prevPos = pattern[w]
	}
	return distance
}

func part2(input io.Reader) int {
	sc := bufio.NewScanner(input)
	sc.Scan()
	program := []rune(sc.Text())

	slices.SortFunc(program, func(a, b rune) int {
		return pattern[b] - pattern[a]
	})
	return part1(strings.NewReader(string(program)))
}
