package main

import (
	"math/rand"
	"sync"
)

// Message reprezinta un mesaj transmis intre noduri in Runda 1 sau Runda 2.
type Message struct {
	SenderID int
	Round    int // 1 pentru starea curenta , 2 pentru valoarea Tie
	Value    int // 0 sau 1
}

type Node struct {
	id          int
	x           int // starea curenta x_i(t)
	s           int
	n           int  // numarul de noduri din sistem
	isByzantine bool // comportamentul la iteratia curenta
	inbox       chan Message
}

func majorityDecision(lider int, nodes []Node, channels []chan Message) {
	n := nodes[lider].n
	s := nodes[lider].s

	majorities := make([]int, n)
	for i := range majorities {
		majorities[i] = -1
	}
	mult := make([][2]int, n)
	var majorityWG sync.WaitGroup
	majorityWG.Add(n)
	for i := 0; i < n; i++ {
		go func(nodeId int) {
			defer majorityWG.Done()
			for j := 0; j < n; j++ {
				in := <-channels[nodeId]
				value := in.Value
				mult[nodeId][value]++
			}
			maxAppearance := 0
			value := -1
			for i := 0; i < 2; i++ {
				if mult[nodeId][i] > maxAppearance {
					maxAppearance = mult[nodeId][i]
					value = i
				}
			}
			if maxAppearance > n/2+s {
				majorities[nodeId] = value
			} else if nodeId == lider {
				majorities[nodeId] = value
			}
		}(i)
	}
	for i := 0; i < n; i++ {
		if nodes[i].isByzantine {
			go func() {
				for j := 0; j < n; j++ {
					channels[j] <- Message{SenderID: i, Round: 1, Value: rand.Intn(2)} // trimite o valoare aleatoare (0 sau 1)\
				}
			}()
		} else {
			go func() {
				for j := 0; j < n; j++ {
					channels[j] <- Message{SenderID: i, Round: 1, Value: nodes[i].x} // trimite o valoare aleatoare (0 sau 1)\
				}
			}()
		}
	}
	majorityWG.Wait()
	for i := 0; i < n; i++ {
		if majorities[i] == -1 {
			if nodes[lider].isByzantine {
				majorities[i] = rand.Intn(2)
			} else {
				majorities[i] = majorities[lider]
			}
		}
	}
	for i := 0; i < n; i++ {
		nodes[i].x = majorities[i]
	}
}

func ByzFlood(nodes []Node, n int, s int) {
	channels := make([]chan Message, n)
	for i := 0; i < n; i++ {
		channels[i] = make(chan Message, n)
	}

	for t := 0; t < s+2; t++ {
		majorityDecision(t, nodes, channels)
	}
}
