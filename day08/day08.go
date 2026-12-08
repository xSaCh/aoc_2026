package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part2(f))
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
	sc.Scan()
	seed := strings.Split(sc.Text(), ": ")[1]
	sc.Scan()
	startPos, _ := strconv.Atoi(strings.Split(sc.Text(), ": ")[1])
	sc.Scan()
	passLen, _ := strconv.Atoi(strings.Split(sc.Text(), ": ")[1])

	rotatedPass := []byte{}
	for i := startPos + 100000000000000 - 1; i < startPos+100000000000000+passLen-1; i++ {
		rotatedPass = append(rotatedPass, getCharacterAtI(seed, float64(i)))
	}
	return string(rotatedPass)
}

func getCharacterAtI(seed string, i float64) byte {
	for i >= float64(len(seed)) {
		generated := i - float64(len(seed))
		iteration := float64((int(math.Sqrt(float64(generated*8+1))) - 1) / 2)
		offset := generated - ((iteration * (iteration + 1)) / 2)
		i = 2*iteration - offset
	}
	return seed[int(i)]
}
