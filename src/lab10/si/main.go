package main

import (
	"fmt"
	"os"
)

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	var n, m, s int
	fmt.Fscan(file, &n, &m, &s)

	nodes := make([]Node, n)
	for i := 0; i < n; i++ {
		nodes[i].ID = i
	}

	for i := 0; i < m; i++ {
		var u, v int
		fmt.Fscan(file, &u, &v)
		nodes[u].Neighbors = append(nodes[u].Neighbors, v)
		nodes[v].Neighbors = append(nodes[v].Neighbors, u)
	}

	rounds, messages := anti_entropy(nodes, n, s)
	fmt.Println(rounds)
	fmt.Println(messages)
}
