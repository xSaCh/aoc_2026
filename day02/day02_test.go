package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test1(t *testing.T) {
	input := strings.NewReader(`obbvb`)

	result := part1(input)
	require.Equal(t, 16, result)
}
func Test1B(t *testing.T) {
	input := strings.NewReader(`roygbv`)

	result := part1(input)
	require.Equal(t, 11, result)
}
func Test1C(t *testing.T) {
	input := strings.NewReader(`vbgyor`)

	result := part1(input)
	require.Equal(t, 30, result)
}
func Test1D(t *testing.T) {
	input := strings.NewReader(`vvvvvv`)

	result := part1(input)
	require.Equal(t, 35, result)
}
func Test2(t *testing.T) {
	input := strings.NewReader(`rrbbyy`)

	result := part2(input)
	require.Equal(t, 32, result)
}
func Test2B(t *testing.T) {
	input := strings.NewReader(`vrvbvg`)

	result := part2(input)
	require.Equal(t, 33, result)
}
func Test2C(t *testing.T) {
	input := strings.NewReader(`groovyyoyo`)

	result := part2(input)
	require.Equal(t, 55, result)
}
func Test2D(t *testing.T) {
	input := strings.NewReader(`roygbvroygbvroygbv`)

	result := part2(input)
	require.Equal(t, 103, result)
}
