package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	var n, s int

	fmt.Fscan(file, &n, &s)

	tokens := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(file, &tokens[i])
	}

	reader := bufio.NewReader(file)
	reader.ReadString('\n')

	adj := make([][]int, n)
	nodes := make([]Node, n)

	for i := 0; i < n; i++ {
		line, _ := reader.ReadString('\n')
		words := strings.Fields(line)

		neighbors := make([]int, len(words))
		for j, w := range words {
			neighbors[j], _ = strconv.Atoi(w)
		}

		adj[i] = neighbors
		nodes[i] = Node{
			ID:        i,
			Neighbors: neighbors,
			M:         Memory{Info{ID: i, Value: tokens[i]}: struct{}{}},
		}
	}

	for i := 0; i < n; i++ {
		for _, neighbor := range nodes[i].Neighbors {
			nodes[neighbor].InDegree++
		}
	}

	diam := diametru(adj)
	numOfRounds := (s+1)*diam + 1

	exercise1(nodes, n, s, numOfRounds, diam)
}
