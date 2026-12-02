package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test1(t *testing.T) {
	input := strings.NewReader(`57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`)

	result := part1(input)
	require.Equal(t, 186276, result)
}
func Test2(t *testing.T) {
	input := strings.NewReader(`57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`)

	result := part2(input)
	require.Equal(t, 193050, result)
}
