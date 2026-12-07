package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Instruction struct {
	Of   string
	Type InstructionType
	X, Y int
	A, B string
}

func (i Instruction) String() string {
	switch i.Type {
	case AT:
		return fmt.Sprintf("%s is at %d,%d", i.Of, i.X, i.Y)
	case FROM:
		return fmt.Sprintf("%s is +%d,%d from %s", i.Of, i.X, i.Y, i.A)
	case BETWEEN:
		return fmt.Sprintf("%s is between %s and %s", i.Of, i.A, i.B)
	default:
		return ""
	}
}

type InstructionType int

const (
	AT InstructionType = iota
	FROM
	BETWEEN
)

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part1(f))
}

func part1(input io.Reader) [2]int {
	sc := bufio.NewScanner(input)
	grid := make(map[string][2]int)
	queue := make([]Instruction, 0)
	for sc.Scan() {
		instruction := strings.Split(sc.Text(), " is ")
		switch {
		case strings.HasPrefix(instruction[1], "at"):
			coordStr := strings.Split(instruction[1][3:], ",")
			x, _ := strconv.Atoi(coordStr[0])
			y, _ := strconv.Atoi(coordStr[1])
			queue = append(queue, Instruction{Type: AT, X: x, Y: y, Of: instruction[0]})

		case strings.HasPrefix(instruction[1], "between"):
			ptsStr := strings.Split(instruction[1][8:], " and ")
			queue = append(queue, Instruction{Type: BETWEEN, A: ptsStr[0], B: ptsStr[1], Of: instruction[0]})
		default:
			ins := strings.Split(instruction[1], " from ")
			coords, fromPt := strings.Split(ins[0], ","), ins[1]
			x, _ := strconv.Atoi(coords[0])
			y, _ := strconv.Atoi(coords[1])
			queue = append(queue, Instruction{Type: FROM, X: x, Y: y, A: fromPt, Of: instruction[0]})
		}
	}
	for len(queue) > 0 {
		ins := queue[0]
		queue = queue[1:]
		switch ins.Type {
		case AT:
			grid[ins.Of] = [2]int{ins.X, ins.Y}
		case FROM:
			if pt, ok := grid[ins.A]; ok {
				grid[ins.Of] = [2]int{pt[0] + ins.X, pt[1] + ins.Y}
			} else {
				queue = append(queue, ins)
			}
		case BETWEEN:
			ptA, okA := grid[ins.A]
			ptB, okB := grid[ins.B]
			if okA && okB {
				grid[ins.Of] = [2]int{(ptA[0] + ptB[0]) / 2, (ptA[1] + ptB[1]) / 2}
			} else {
				queue = append(queue, ins)
			}
		}
		if c, ok := grid["SHOVEL"]; ok {
			return c
		}
	}
	return [2]int{-1, -1}
}

func part2(input io.Reader) int {
	sc := bufio.NewScanner(input)
	for sc.Scan() {
		_ = sc.Text()

	}
	return 0
}
