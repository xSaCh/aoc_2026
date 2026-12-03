package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test1(t *testing.T) {
	input := strings.NewReader(`#...#
.....
.....
.....
#...#
`)

	result := part1(input)
	require.Equal(t, 1, result)
}
func Test1B(t *testing.T) {
	input := strings.NewReader(`#.###
.##.#
##.##
.#.#.
.##.#`)

	result := part1(input)
	require.Equal(t, 1, result)
}
func Test1C(t *testing.T) {
	input := strings.NewReader(`#...#..
.......
..#...#
.......
#...#..
.......
..#...#`)

	result := part1(input)
	require.Equal(t, 2, result)
}
func Test1D(t *testing.T) {
	input := strings.NewReader(`#####
#####
#####
#####
#####
`)

	result := part1(input)
	require.Equal(t, 30, result)
}
func Test2(t *testing.T) {
	input := strings.NewReader(`..#..
.....
#...#
.....
..#..`)

	result := part2(input)
	require.Equal(t, 1, result)
}
func Test2B(t *testing.T) {
	input := strings.NewReader(`#.###
.##.#
##.##
.#.#.
.##.#`)

	result := part2(input)
	require.Equal(t, 5, result)
}
func Test2C(t *testing.T) {
	input := strings.NewReader(`#######
#######
#######
#######
#######
#######
#######`)

	result := part2(input)
	require.Equal(t, 196, result)
}
