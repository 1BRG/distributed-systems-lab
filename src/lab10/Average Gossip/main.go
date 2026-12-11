package main

import (
	"fmt"
	"os"
)

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	var n, m, k int
	fmt.Fscan(file, &n, &m, &k)

	nodes := make([]Node, n)
	for i := 0; i < n; i++ {
		nodes[i].ID = i
	}

	for i := 0; i < n; i++ {
		var v float64
		fmt.Fscan(file, &v)
		nodes[i].Val = v
	}
	adj := make([][2]int, 0)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Fscan(file, &u, &v)
		adj = append(adj, [2]int{u, v})
	}

	average_gossip(nodes, adj, n, m, k)
}
