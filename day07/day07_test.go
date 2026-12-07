package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test1(t *testing.T) {
	input := strings.NewReader(`A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`)

	result := part1(input)
	require.Equal(t, [2]int{10185, 13797}, result)
}
func Test2(t *testing.T) {
	input := strings.NewReader(`A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`)

	result := part2(input, "SHOVEL")
	require.Equal(t, [2]int{10185, 13797}, result)
}
