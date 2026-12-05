package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test1(t *testing.T) {
	input := strings.NewReader(`[9] [*9] [/2] [1->9] [oct] [bksp]`)

	result := part1(input)
	require.Equal(t, 4268, result)
}
func Test2(t *testing.T) {
	input := strings.NewReader(`[9] [*9] [/2] [1->9] [oct] [bksp]`)

	result := part2(input)
	require.Equal(t, 35332647, result)
}
