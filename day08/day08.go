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
	fmt.Println(part1(f))
}

func part1(input io.Reader) string {
	sc := bufio.NewScanner(input)
	sc.Scan()
	seed := strings.Split(sc.Text(), ": ")[1]
	sc.Scan()
	startPos, _ := strconv.Atoi(strings.Split(sc.Text(), ": ")[1])
	sc.Scan()
	passLen, _ := strconv.Atoi(strings.Split(sc.Text(), ": ")[1])

	passArray := make([]byte, 2*startPos)
	i := 0
	for i = range seed {
		passArray[i] = seed[i]
	}
	i++
	for c := 1; i < startPos+passLen; c++ {
		for ri := c + c - 2; ri >= c-1; ri-- {
			passArray[i] = passArray[ri]
			i++
		}
	}
	return string(passArray)[startPos-1 : startPos+passLen-1]
}

func part2(input io.Reader) string {
	sc := bufio.NewScanner(input)
	for sc.Scan() {
		_ = sc.Text()

	}
	return ""
}
