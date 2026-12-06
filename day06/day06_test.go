package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test1(t *testing.T) {
	input := strings.NewReader(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`)

	result := part1(input)
	require.Equal(t, 6, result)
}
func Test2(t *testing.T) {
	input := strings.NewReader(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`)

	result := part2(input)
	require.Equal(t, 0, result)
}
