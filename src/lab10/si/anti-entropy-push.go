package main

import (
	"math/rand/v2"
	"sync"
	"sync/atomic"
)

type Node struct {
	ID        int
	Neighbors []int
}

func anti_entropy(nodes []Node, n int, s int) (int, int) {
	infected := make([]bool, n)
	infected[s] = true

	var infected_count atomic.Int64
	var messages_count atomic.Int64
	infected_count.Add(1)

	inbox := make([]chan int, n)
	phases := make([]chan int, n)
	for i := range inbox {
		inbox[i] = make(chan int, n)
		phases[i] = make(chan int, 2)
	}

	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		go func(node Node) {
			for phase := range phases[node.ID] {
				if phase == 1 {
					if infected[node.ID] == true {
						neighbor := node.Neighbors[rand.IntN(len(node.Neighbors))]
						inbox[neighbor] <- 1
						messages_count.Add(1)
					}
				} else if phase == 2 {
					for len(inbox[node.ID]) > 0 {
						msg := <-inbox[node.ID]
						if msg == 1 && infected[node.ID] == false {
							infected[node.ID] = true
							infected_count.Add(1)
						}
					}
				}
				wg.Done()
			}
		}(nodes[i])
	}
	round := 0
	for int(infected_count.Load()) < n {
		round += 1
		wg.Add(n)
		for i := 0; i < n; i++ {
			phases[i] <- 1
		}

		wg.Wait()
		wg.Add(n)
		for i := 0; i < n; i++ {
			phases[i] <- 2
		}
		wg.Wait()
	}

	for i := 0; i < n; i++ {
		close(phases[i])
		close(inbox[i])
	}

	return round, int(messages_count.Load())
}
