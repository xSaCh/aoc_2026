package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	f, _ := os.Open("./input.txt")
	defer f.Close()
	fmt.Println(part1(f))
}

func part1(input io.Reader) int {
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
	cornerPieces := []*Node{}
	for _, node := range graph {
		if len(node.Edges) == 2 {
			cornerPieces = append(cornerPieces, node)
		}
	}
	walked := make([]*Node, 0)
	WalkTowardsMiddle(cornerPieces[0], map[int]bool{cornerPieces[0].Value: true}, &walked, 3)
	m := walked[len(walked)/2]
	return m.Value
}

func part2(input io.Reader) int {
	sc := bufio.NewScanner(input)
	for sc.Scan() {
		_ = sc.Text()

	}
	return 0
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

func WalkTowardsMiddle(corner *Node, visited map[int]bool, walked *[]*Node, n int) *Node {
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
				return WalkTowardsMiddle(nn, visited, walked, n-1)
			}
		}
	}
	return nil
}
