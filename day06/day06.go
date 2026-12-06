package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part2(f, [2]int{47, 30}, [2]int{29, 59}, [2]int{56, 35}, 2026))
}

func part1(input io.Reader) int {
	graph := parseGraph(input)
	cornerPieces := []*Node{}
	for _, node := range graph {
		if len(node.Edges) == 2 {
			cornerPieces = append(cornerPieces, node)
		}
	}
	walked := make([]*Node, 0)
	WalkTowardsMiddle(cornerPieces[0], map[int]bool{cornerPieces[0].Value: true}, &walked)
	m := walked[len(walked)/2]
	return m.Value
}

func part2(input io.Reader, PA, PB, PC [2]int, target int) [2]int {
	graph := parseGraph(input)
	cornerPieces := []*Node{}
	for _, node := range graph {
		if len(node.Edges) == 2 {
			cornerPieces = append(cornerPieces, node)
		}
	}
	N := int(math.Sqrt(float64(len(graph))))
	grid := make([][]*Node, N)
	gridMap := make(map[int][2]int)
	for i := 0; i < N; i++ {
		grid[i] = make([]*Node, N)
	}

	cp := cornerPieces[0]
	grid[0][0] = cp
	gridMap[cp.Value] = [2]int{0, 0}
	queue := []Instruction{{cp.Edges[0], [2]int{0, 1}}, {cp.Edges[1], [2]int{1, 0}}}
	visited := map[int]bool{}
	for len(queue) > 0 {
		ins := queue[0]
		queue = queue[1:]
		nigCoords := [][2]int{}
		nog := []*Node{}
		for _, n := range ins.Node.Edges {
			if nc, ok := gridMap[n.Value]; ok {
				nigCoords = append(nigCoords, nc)
			} else {
				nog = append(nog, n)
			}
		}
		// Its diagonal
		switch len(nigCoords) {
		case 2:
			px := max(nigCoords[0][0], nigCoords[1][0])
			py := max(nigCoords[0][1], nigCoords[1][1])
			grid[px][py] = ins.Node
			gridMap[ins.Node.Value] = [2]int{px, py}
		case 1:
			px := nigCoords[0][0] + ins.Dir[0]
			py := nigCoords[0][1] + ins.Dir[1]
			grid[px][py] = ins.Node
			gridMap[ins.Node.Value] = [2]int{px, py}
		}
		// Its not corner
		if len(ins.Node.Edges) != 2 {
			for _, n := range nog {
				if _, ok := visited[n.Value]; ok {
					continue
				}
				visited[n.Value] = true
				queue = append(queue, Instruction{n, ins.Dir})
			}
		}
	}
	printGrid(grid)

	px1, py1 := PB[0]-PA[0], PB[1]-PA[1]
	px2, py2 := PC[0]-PA[0], PC[1]-PA[1]

	// fmt.Println(px1, py1, px2, py2)
	for range 30 {
		ax, ay := findInMap(grid, 1)
		bx, by := findInMap(grid, 2)
		cx, cy := findInMap(grid, 3)
		// fmt.Println(ax, ay, bx, by, cx, cy)
		gx1, gy1 := bx-ax, by-ay
		gx2, gy2 := cx-ax, cy-ay

		// fmt.Println(gx1, gy1, gx2, gy2)

		dir1 := px1*gy1 == py1*gx1 && (px1*gx1+py1*gy1) > 0
		dir2 := px2*gy2 == py2*gx2 && (px2*gx2+py2*gy2) > 0

		sameScale := px1*gx2 == px2*gx1 &&
			py1*gy2 == py2*gy1 &&
			px1*gy2 == py2*gx1 &&
			py1*gx2 == px2*gy1
		if dir1 && dir2 && sameScale {
			s := 0.0
			if gx1 != 0 {
				s = float64(px1) / float64(gx1)
			} else {
				s = float64(px1) / float64(gx1)
			}
			ox := float64(PA[0]) - (float64(ax) * s)
			oy := float64(PA[1]) - (float64(ay) * s)
			fmt.Println(ox, oy)
			tx, ty := findInMap(grid, 7)
			nx := int(float64(tx)*s + ox)
			ny := int(float64(ty)*s + oy)
			return [2]int{nx, ny}
		}
		rotateInPlace(grid)

	}
	fmt.Println(findInMap(grid, 1))
	return [2]int{-1, -1}
}

func printGrid(grid [][]*Node) {
	for _, row := range grid {
		for _, node := range row {
			if node == nil {
				fmt.Printf("\t.")
			} else {
				fmt.Printf("\t%d", node.Value)
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

type Instruction struct {
	Node *Node
	Dir  [2]int
}

type Node struct {
	Value int
	Edges []*Node
}

func (n *Node) String() string {
	edgeValues := make([]int, len(n.Edges))
	for i, edge := range n.Edges {
		edgeValues[i] = edge.Value
	}
	return fmt.Sprintf("%v:%v", n.Value, edgeValues)
}

func PrintGraph(graph map[int]*Node) {
	fmt.Printf("graph: ")
	for _, k := range slices.Sorted(maps.Keys(graph)) {
		edgeValues := make([]int, len(graph[k].Edges))
		for i, edge := range graph[k].Edges {
			edgeValues[i] = edge.Value
		}
		slices.Sort(edgeValues)
		fmt.Printf("%v:%v ", k, edgeValues)
	}
	fmt.Printf("\n")
}

func WalkTowardsMiddle(corner *Node, visited map[int]bool, walked *[]*Node) *Node {
	ns := make([]*Node, 0)
	*walked = append(*walked, corner)
	for _, n := range corner.Edges {
		if _, ok := visited[n.Value]; !ok {
			visited[n.Value] = true
			ns = append(ns, n)
		}
	}
	if len(ns) != 2 {
		return corner
	}

	n1, n2 := ns[0], ns[1]
	for _, nn := range n1.Edges {
		for _, nn2 := range n2.Edges {
			if nn.Value == nn2.Value && nn.Value != corner.Value {
				return WalkTowardsMiddle(nn, visited, walked)
			}
		}
	}
	return nil
}

func parseGraph(input io.Reader) map[int]*Node {
	sc := bufio.NewScanner(input)
	graph := make(map[int]*Node)

	for sc.Scan() {
		l := strings.Split(sc.Text(), "-")
		id, _ := strconv.Atoi(l[0])
		idStrs := strings.Split(l[1], ",")

		curNode, ok := graph[id]
		if !ok {
			curNode = &Node{Value: id, Edges: make([]*Node, 0)}
		}
		for _, idStr := range idStrs {
			conId, _ := strconv.Atoi(idStr)
			conNode, ok := graph[conId]
			if !ok {
				conNode = &Node{Value: conId, Edges: make([]*Node, 0)}
				graph[conId] = conNode
			}
			conNode.Edges = append(conNode.Edges, curNode)
			curNode.Edges = append(curNode.Edges, conNode)

		}
		graph[id] = curNode

	}
	return graph
}

func rotateInPlace(matrix [][]*Node) {
	n := len(matrix)

	// 1. Transpose (swap across main diagonal)
	for r := 0; r < n; r++ {
		for c := r + 1; c < n; c++ {
			matrix[r][c], matrix[c][r] = matrix[c][r], matrix[r][c]
		}
	}

	// 2. Reverse each row
	for r := 0; r < n; r++ {
		slices.Reverse(matrix[r])
	}
}
func findInMap(grid [][]*Node, value int) (int, int) {
	for i, row := range grid {
		for j, node := range row {
			if node != nil && node.Value == value {
				return i, j
			}
		}
	}
	return -1, -1
}
