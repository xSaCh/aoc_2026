package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test1(t *testing.T) {
	input := strings.NewReader(`rgbrgbrgbr`)

	result := part1(input)
	require.Equal(t, 3, result)
}
func Test1B(t *testing.T) {
	input := strings.NewReader(`o??v???y`)

	result := part1(input)
	require.Equal(t, 5, result)
}
func Test1C(t *testing.T) {
	input := strings.NewReader(`??b?????`)

	result := part1(input)
	require.Equal(t, 1, result)
}
func Test1D(t *testing.T) {
	input := strings.NewReader(`rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`)

	result := part1(input)
	require.Equal(t, 16, result)
}

func Test2(t *testing.T) {
	input := strings.NewReader(`rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`)

	result := part2(input)
	require.Equal(t, 16, result)
}
