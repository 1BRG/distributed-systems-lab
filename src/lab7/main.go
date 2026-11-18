package main

import (
	"fmt"
	"os"
)

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	var n, s int
	fmt.Fscan(file, &n, &s)

	nodes := make([]Node, 0, n)

	for i := 0; i < n; i++ {
		var value int
		fmt.Fscan(file, &value)
		nodes = append(nodes, Node{i, value, s, n, (i < s), make(chan Message, 2*n)})
	}

	ByzFlood(nodes, n, s)
	for i := 0; i < n; i++ {
		if !nodes[i].isByzantine {
			println("Node ", i, " has value: ", nodes[i].x)
		}
	}
}
