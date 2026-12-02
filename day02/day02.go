package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part2(f))
}

var pattern = map[rune]int{
	'r': 0,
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
	distance := 0

	prev := 'r'
	for i := range program {
		max := 0
		maxJ := 0
		for j := i; j < len(program); j++ {
			jp := program[j]
			curDis := mod(pattern[jp]-pattern[prev], 6)
			if curDis == 0 {
				curDis = 6
			}
			if curDis > max {
				max = curDis
				maxJ = j
			}
		}
		tmp := program[i]
		program[i] = program[maxJ]
		program[maxJ] = tmp

		prev = program[i]
		distance += max
	}

	return distance
}
