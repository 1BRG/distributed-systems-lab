package main

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
)

func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0
	for src := 0; src < n; src++ {
		// BFS din nodul src
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		dist[src] = 0
		queue := []int{src}
		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}
		for _, d := range dist {
			if d == -1 {
				return -1 // avem un nod la care nu putem ajunge din src
			}
			if d > diam {
				diam = d
			}
		}
	}
	return diam
}

// Info reprezinta o pereche (id , valoare) retinuta in memoria unui nod.
type Info struct {
	ID    int
	Value int
}

// Memory este o multime de token -uri (reuniunea se face prin inserare).
type Memory map[Info]struct{}
type Node struct {
	ID        int
	Neighbors []int
	InDegree  int
	M         Memory
}

type Msg struct {
	memory    Memory
	round     int
	IsCrashed bool
}

var crashesCount int
var crashMutex sync.Mutex
var crashedNodes []int

func executeRounds(node *Node, numOfRounds int, s int, wg *sync.WaitGroup, channels []chan Msg) {
	defer wg.Done()
	isCrashed := false
	inDegree := node.InDegree

	var pendingMessages []Msg
	for round := 0; round < numOfRounds; round++ {
		if !isCrashed {
			crashMutex.Lock()
			if rand.Intn(100) < 10 {
				isCrashed = true
				crashesCount++
				crashedNodes = append(crashedNodes, node.ID)
			}
			crashMutex.Unlock()
		}

		for _, neighbor := range node.Neighbors {
			if !isCrashed {
				channels[neighbor] <- Msg{memory: node.M, round: round, IsCrashed: isCrashed}
			} else {
				channels[neighbor] <- Msg{round: round, IsCrashed: isCrashed}
			}
		}

		newM := make(Memory)
		for k, v := range node.M {
			newM[k] = v
		}
		newPendingMessages := make([]Msg, 0)
		messagesCurrentRound := 0

		for _, msg := range pendingMessages {
			if msg.round == round {
				if !isCrashed && !msg.IsCrashed {
					for k := range msg.memory {
						newM[k] = struct{}{}
					}
				}
				messagesCurrentRound += 1
			} else {
				newPendingMessages = append(newPendingMessages, msg)
			}
		}
		pendingMessages = newPendingMessages

		for messagesCurrentRound < inDegree {
			msg := <-channels[node.ID]

			if msg.round == round {
				messagesCurrentRound++
				if !isCrashed && !msg.IsCrashed {
					for k := range msg.memory {
						newM[k] = struct{}{}
					}
				}
			} else if msg.round > round {
				pendingMessages = append(pendingMessages, msg)
			}
		}

		node.M = newM
	}
}

func exercise1(nodes []Node, n int, s int, numOfRounds int, diam int) {
	channels := make([]chan Msg, n)
	for i := 0; i < n; i++ {
		channels[i] = make(chan Msg, n*numOfRounds)
	}
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go executeRounds(&nodes[i], numOfRounds, s, &wg, channels)
	}
	wg.Wait()
	var correctNode *Node
	for i := 0; i < n; i++ {
		crashed := false
		for _, id := range crashedNodes {
			if id == i {
				crashed = true
				break
			}
		}
		if !crashed {
			correctNode = &nodes[i]
			break
		}
	}

	type kv struct {
		id  int
		val int
	}
	var result []kv
	for info := range correctNode.M {
		result = append(result, kv{id: info.ID, val: info.Value})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].id < result[j].id
	})

	for _, k := range result {
		fmt.Printf("(%d, %d) ", k.id, k.val)
	}
	fmt.Println()
	fmt.Println("Crashed Nodes")
	for _, id := range crashedNodes {
		fmt.Printf("%d ", id)
	}
}
