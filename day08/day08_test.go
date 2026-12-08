package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test1(t *testing.T) {
	input := strings.NewReader(`Seed: abcde
Password start: 60
Password length: 8`)

	result := part1(input)
	require.Equal(t, "dceacbed", result)
}
func Test2(t *testing.T) {
	input := strings.NewReader(`Seed: abcde
Password start: 60
Password length: 8`)

	result := part2(input)
	require.Equal(t, "edebcaac", result)
}
