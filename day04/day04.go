package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part2(f))
}

func comp(a, b string) (bool, []byte) {
	na := []byte(a)
	nb := []byte(b)
	for i := 0; i < len(a); i++ {
		if a[i] == '?' && b[i] != '?' {
			na[i] = b[i]
		}
		if b[i] == '?' && a[i] != '?' {
			nb[i] = a[i]
		}
		if na[i] != nb[i] {
			return false, na
		}

	}
	return true, na
}

func part1(input io.Reader) int {
	sc := bufio.NewScanner(input)

	count := 0
	for sc.Scan() {
		l := sc.Text()
		s := 1
		i := 0
		prevMatch := ""
		for s < len(l) && i+s < len(l) {
			mod := len(l) % s
			ll := l + l[mod:s]
			if prevMatch == "" {
				prevMatch = ll[i : i+s]
			}
			b := ll[i+s : i+s+s]
			equal, newStr := comp(prevMatch, b)
			if equal {
				i += s
				prevMatch = string(newStr)
			} else {
				s++
				i = 0
				prevMatch = ll[i : i+s]
			}
		}
		count += s
	}

	return count
}

func part2(input io.Reader) int {
	sc := bufio.NewScanner(input)
	strBldr := strings.Builder{}
	for sc.Scan() {
		strBldr.WriteString(sc.Text())
	}
	// fmt.Printf("strBldr: %v\n", strBldr.String())
	return part1(strings.NewReader(strBldr.String()))
}
