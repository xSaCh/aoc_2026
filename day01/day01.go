package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part2(f))
}

func part1(input io.Reader) int {
	sc := bufio.NewScanner(input)
	frequency := map[int]int{}
	for sc.Scan() {
		n := sc.Text()
		id, err := strconv.Atoi(n)
		if err != nil {
			panic(err)
		}
		frequency[id]++
	}
	uniqueIds := slices.Collect(maps.Keys(frequency))
	slices.SortFunc(uniqueIds, func(a, b int) int {
		return frequency[b] - frequency[a]
	})

	return uniqueIds[0] * uniqueIds[1] * uniqueIds[2]
}

func part2(input io.Reader) int {
	sc := bufio.NewScanner(input)
	frequency := map[int]int{}
	for sc.Scan() {
		n := sc.Text()
		id, err := strconv.Atoi(n)
		if err != nil {
			panic(err)
		}
		frequency[id]++
	}
	uniqueIds := slices.Collect(maps.Keys(frequency))
	slices.SortFunc(uniqueIds, func(a, b int) int {
		return frequency[a] - frequency[b]
	})

	return uniqueIds[0] * uniqueIds[1] * uniqueIds[2]
}
