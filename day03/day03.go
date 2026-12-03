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
	fmt.Println(part1(f))
}

func Map[T any, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

func TreesAtCorner(grid [][]bool, i, j, s int) bool {

	if i+s < len(grid) && j+s < len(grid[i]) {
		return grid[i][j] && grid[i+s][j] && grid[i][j+s] && grid[i+s][j+s]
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
					if TreesAtCorner(grid, i, j, s) {
						// fmt.Printf("Found square at (%d, %d) with size %d\n", i, j, s)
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
	for sc.Scan() {
		_ = sc.Text()

	}
	return 0
}
