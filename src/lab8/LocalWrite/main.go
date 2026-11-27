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
			id:      i,
			x:       0,
			n:       n,
			primary: 0,
		}
	}

	ops := make([]Operation, m)
	for i := 0; i < m; i++ {

		var op string
		fmt.Fscan(file, &op)

		if op == "R" {
			var id int
			fmt.Fscan(file, &id)
			ops[i] = Operation{Type: op, ID: id}
		} else if op == "W" {
			var id, val int
			fmt.Fscan(file, &id, &val)
			ops[i] = Operation{Type: op, ID: id, Val: val}
		} else {
			ops[i] = Operation{Type: op}
		}
	}

	LocalWrite(nodes, n, ops)
}
