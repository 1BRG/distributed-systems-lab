package main

import (
	"fmt"
	"sync"
)

type Operation struct {
	Type string
	ID   int
	Val  int
}

type Message struct {
	Type     string
	SenderID int
	Value    int
}
type Node struct {
	id       int
	x        int
	n        int
	ackCount int
	origin   int
}

func remoteWriteNode(node *Node, channels []chan Message, done chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for msg := range channels[node.id] {

		if msg.Type == "R1" {
			done <- node.x
		} else if msg.Type == "W1" {
			if node.id != 0 {
				channels[0] <- Message{Type: "W2", SenderID: node.id, Value: msg.Value}
			} else {
				node.x = msg.Value
				if node.n == 1 {
					done <- 1
				} else {
					node.origin = 0
					node.ackCount = 0

					for i := 1; i < node.n; i++ {
						channels[i] <- Message{Type: "W3", SenderID: 0, Value: node.x}
					}
				}
			}
		} else if msg.Type == "W2" {
			node.x = msg.Value
			node.origin = msg.SenderID
			node.ackCount = 0

			for i := 1; i < node.n; i++ {
				channels[i] <- Message{Type: "W3", SenderID: 0, Value: node.x}
			}
		} else if msg.Type == "W3" {
			node.x = msg.Value
			channels[0] <- Message{Type: "W4", SenderID: node.id}
		} else if msg.Type == "W4" {
			node.ackCount++
			if node.ackCount == node.n-1 {
				if node.origin == 0 {
					done <- 1
				} else {
					channels[node.origin] <- Message{Type: "W5", SenderID: 0}
				}
			}
		} else if msg.Type == "W5" {
			done <- 1
		}
	}
}

func RemoteWrite(nodes []Node, n int, ops []Operation) {
	channels := make([]chan Message, n)
	for i := 0; i < n; i++ {
		channels[i] = make(chan Message, n*2+10)
	}
	done := make(chan int, 1)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go remoteWriteNode(&nodes[i], channels, done, &wg)
	}

	for i := 0; i < len(ops); i++ {

		if ops[i].Type == "R" {
			channels[ops[i].ID] <- Message{Type: "R1"}
			val := <-done
			fmt.Println(val)
		} else if ops[i].Type == "W" {
			channels[ops[i].ID] <- Message{Type: "W1", Value: ops[i].Val}
			<-done
		}
	}

	for i := 0; i < n; i++ {
		close(channels[i])
	}
	wg.Wait()
}
