package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type InstructionType int

const (
	AT InstructionType = iota
	FROM
	BETWEEN
)
const epsilon = 1e-10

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

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part2(f, "X"))
}

func part1(input io.Reader) [2]int {
	grid := make(map[string][2]int)
	queue := parseInstructions(input)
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

func part2(input io.Reader, target string) [2]int {

	// grid := make(map[string][2]int)
	queue := parseInstructions(input)

	names := []string{}
	for _, q := range queue {
		names = append(names, q.Of)
		if q.Type == BETWEEN {
			names = append(names, q.A)
			names = append(names, q.B)
		}
		if q.Type == FROM {
			names = append(names, q.A)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	mA := [][]int{}
	mBx := []int{}
	mBy := []int{}
	for _, q := range queue {
		row := make([]int, len(names))
		bx, by := 0, 0

		switch q.Type {
		case AT:
			// Of = (X, Y)
			row[slices.Index(names, q.Of)] = 1
			bx, by = q.X, q.Y
		case FROM:
			// Of - A = (X, Y)
			row[slices.Index(names, q.Of)] = 1
			row[slices.Index(names, q.A)] = -1
			bx, by = q.X, q.Y
		case BETWEEN:
			// 2*Of - A - B = 0
			row[slices.Index(names, q.Of)] = 2
			row[slices.Index(names, q.A)] = -1
			row[slices.Index(names, q.B)] = -1
		}

		mA = append(mA, row)
		mBx = append(mBx, bx)
		mBy = append(mBy, by)
	}

	augmented := [][]float64{}
	for i := 0; i < len(mA); i++ {
		augmented = append(augmented, make([]float64, len(mA[0])+2))
		for j := 0; j < len(mA[0]); j++ {
			augmented[i][j] = float64(mA[i][j])
		}
		augmented[i][len(mA[0])] = float64(mBx[i])
		augmented[i][len(mA[0])+1] = float64(mBy[i])
	}
	soln := ToRREF(augmented)

	targetIndex := slices.Index(names, target)
	for j := range soln {
		if soln[j][targetIndex] == 1 {
			coords := [2]int{int(soln[j][len(soln[0])-2]), int(soln[j][len(soln[0])-1])}
			return coords
		}
	}
	return [2]int{-1, -1}
}

func parseInstructions(input io.Reader) []Instruction {
	sc := bufio.NewScanner(input)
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
	return queue
}

func ToRREF(matrix [][]float64) [][]float64 {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return matrix
	}

	rows := len(matrix)
	cols := len(matrix[0])
	lead := 0 // Current pivot column

	for r := 0; r < rows; r++ {
		if lead >= cols {
			break
		}

		// 1. Find the pivot row using partial pivoting (largest absolute value)
		// to improve numerical stability and avoid division by near-zero numbers.
		i := r
		maxVal := math.Abs(matrix[i][lead])
		for k := r + 1; k < rows; k++ {
			if absVal := math.Abs(matrix[k][lead]); absVal > maxVal {
				maxVal = absVal
				i = k
			}
		}

		// If the entire column below row r is effectively zero, move to the next column
		if maxVal < epsilon {
			lead++
			r-- // Retry the current row index with the new lead column
			continue
		}

		// 2. Swap current row with the pivot row
		matrix[i], matrix[r] = matrix[r], matrix[i]

		// 3. Scale the pivot row so the leading entry becomes 1
		pivot := matrix[r][lead]
		for j := 0; j < cols; j++ {
			matrix[r][j] /= pivot
		}

		// 4. Eliminate all other entries in the pivot column (both above and below)
		for k := 0; k < rows; k++ {
			if k != r {
				factor := matrix[k][lead]
				for j := 0; j < cols; j++ {
					matrix[k][j] -= factor * matrix[r][j]
				}
			}
		}

		lead++
	}

	// Clean up negative zeros (-0.0) and floating-point noise
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if math.Abs(matrix[r][c]) < epsilon {
				matrix[r][c] = 0
			}
		}
	}

	return matrix
}
