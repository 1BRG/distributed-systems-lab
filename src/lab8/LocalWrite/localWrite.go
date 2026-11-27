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
	id         int
	x          int
	n          int
	primary    int
	pendingVal int
	ackCount   int
}

func localWriteNode(node *Node, channels []chan Message, done chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range channels[node.id] {

		if msg.Type == "R1" {
			done <- node.x
		} else if msg.Type == "W1" {
			if node.id == node.primary {
				node.x = msg.Value
				done <- 1
			} else {
				node.pendingVal = msg.Value
				channels[node.primary] <- Message{Type: "W2_REQ", SenderID: node.id}
			}
		} else if msg.Type == "W2_REQ" {
			node.primary = msg.SenderID
			channels[msg.SenderID] <- Message{Type: "W2_TRANSFER", SenderID: node.id, Value: node.x}
		} else if msg.Type == "W2_TRANSFER" {
			node.x = msg.Value
			node.x = node.pendingVal
			node.primary = node.id
			node.ackCount = 0

			for i := 0; i < node.n; i++ {
				if i != node.id {
					channels[i] <- Message{Type: "NEW_PRIMARY", SenderID: node.id}
				}
			}
		} else if msg.Type == "NEW_PRIMARY" {
			node.primary = msg.SenderID
			channels[msg.SenderID] <- Message{Type: "PRIMARY_ACK", SenderID: node.id}
		} else if msg.Type == "PRIMARY_ACK" {
			node.ackCount++
			if node.ackCount == node.n-1 {
				done <- 1
			}
		} else if msg.Type == "SYNC" {
			if node.id != node.primary {
				channels[node.primary] <- Message{Type: "SYNC", SenderID: node.id}
			} else {
				if node.n == 1 {
					done <- 1
				} else {
					node.ackCount = 0

					for i := 0; i < node.n; i++ {
						if i != node.id {
							channels[i] <- Message{Type: "W4", SenderID: node.id, Value: node.x}
						}
					}
				}
			}
		} else if msg.Type == "W4" {
			node.x = msg.Value
			channels[msg.SenderID] <- Message{Type: "W5", SenderID: node.id}
		} else if msg.Type == "W5" {
			node.ackCount++
			if node.ackCount == node.n-1 {
				done <- 1
			}
		}
	}
}

func LocalWrite(nodes []Node, n int, ops []Operation) {
	channels := make([]chan Message, n)
	for i := 0; i < n; i++ {
		channels[i] = make(chan Message, n*2+10)
	}
	done := make(chan int, 1)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go localWriteNode(&nodes[i], channels, done, &wg)
	}

	for i := 0; i < len(ops); i++ {
		if ops[i].Type == "R" {
			channels[ops[i].ID] <- Message{Type: "R1"}
			val := <-done
			fmt.Println(val)
		} else if ops[i].Type == "W" {
			channels[ops[i].ID] <- Message{Type: "W1", Value: ops[i].Val}
			<-done
		} else if ops[i].Type == "SYNC" {
			channels[0] <- Message{Type: "SYNC"}
			<-done
		}
	}

	for i := range n {
		close(channels[i])
	}
	wg.Wait()
}
