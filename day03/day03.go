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

func Map[T any, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

func TreesAtCornerStep(grid [][]bool, i, j, a, b int) bool {

	if i >= b && i <= len(grid)-a && j <= (len(grid[i])-1-(a+b)) {

		return grid[i][j] && grid[i+a][j+b] && grid[i+a-b][j+a+b] && grid[i-b][j+a]
	}
	return false
}

func part1(input io.Reader) int {
	sc := bufio.NewScanner(input)
	grid := [][]bool{}

	for sc.Scan() {
		l := sc.Text()
		grid = append(grid, Map([]rune(l), func(r rune) bool {
			return r == '#'
		}))
	}
	count := 0
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[i]); j++ {
			if grid[i][j] {
				for s := 1; s < len(grid)-i; s++ {
					if TreesAtCornerStep(grid, i, j, s, 0) {
						count++
					}
				}
			}
		}
	}
	return count
}

func part2(input io.Reader) int {
	sc := bufio.NewScanner(input)
	grid := [][]bool{}

	for sc.Scan() {
		l := sc.Text()
		grid = append(grid, Map([]rune(l), func(r rune) bool {
			return r == '#'
		}))
	}
	count := 0
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[i]); j++ {
			if grid[i][j] {
				for a := 1; a < len(grid)-i; a++ {
					for b := 0; b < len(grid[i])-j; b++ {
						// fmt.Printf("Trying at %d,%d with a=%d b=%d\n", i, j, a, b)
						if TreesAtCornerStep(grid, i, j, a, b) {
							// fmt.Printf("Found at %d,%d with a=%d b=%d\n", i, j, a, b)
							// fmt.Printf("Points are (%d,%d) (%d,%d) (%d,%d) (%d,%d)\n\n", i, j, i+a, j+b, i+a-b, j+a+b, i-b, j+a)
							count++
						}
					}

				}
			}
		}
	}
	return count
}
