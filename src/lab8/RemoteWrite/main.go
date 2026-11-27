package main

import (
	"fmt"
	"os"
)

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	var n, m int
	fmt.Fscan(file, &n, &m)
	nodes := make([]Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = Node{
			id: i,
			x:  0,
			n:  n,
		}
	}

	ops := make([]Operation, m)
	for i := 0; i < m; i++ {
		var op string
		var id int
		fmt.Fscan(file, &op, &id)

		if op == "R" {
			ops[i] = Operation{Type: op, ID: id}
		} else {
			var val int

			fmt.Fscan(file, &val)
			ops[i] = Operation{Type: op, ID: id, Val: val}
		}
	}

	RemoteWrite(nodes, n, ops)
}
