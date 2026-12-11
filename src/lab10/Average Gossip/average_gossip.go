package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

type Node struct {
	ID  int
	Val float64
}

func average_gossip(nodes []Node, adj [][2]int, n int, m int, k int) {

	for i := 0; i < k; i++ {
		edge_idx := rand.IntN(m)
		x := adj[edge_idx][0]
		y := adj[edge_idx][1]
		nodes[x].Val = (nodes[x].Val + nodes[y].Val) / 2
		nodes[y].Val = nodes[x].Val
	}

	minVal, maxVal := nodes[0].Val, nodes[0].Val
	for i := 1; i < n; i++ {
		minVal = min(minVal, nodes[i].Val)
		maxVal = max(maxVal, nodes[i].Val)
	}

	if math.Abs(maxVal-minVal) <= 1e-4 {
		fmt.Printf("Consens: %.4f\n", nodes[0].Val)
	} else {
		for i := 0; i < n; i++ {
			fmt.Printf("Node %d: %.4f\n", nodes[i].ID, nodes[i].Val)
		}
	}

}
