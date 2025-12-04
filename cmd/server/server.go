package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"sync"
	"time"
)

type ClientInfo struct {
	ID   string
	Addr string // host:port where client's RPC server is listening
}

type Message struct {
	From    string
	Content string
	Time    time.Time
}

type ChatServer struct {
	mu      sync.Mutex
	clients map[string]ClientInfo
	history []Message
	maxHist int
}

func NewChatServer() *ChatServer {
	return &ChatServer{
		clients: make(map[string]ClientInfo),
		maxHist: 100,
	}
}

// Register client and broadcast join message
func (cs *ChatServer) Register(ci ClientInfo, ack *bool) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	// if exists, update addr
	cs.clients[ci.ID] = ci
	*ack = true

	joinMsg := Message{
		From:    "SERVER",
		Content: fmt.Sprintf("User %s joined", ci.ID),
		Time:    time.Now(),
	}
	cs.appendHistory(joinMsg)
	go cs.broadcast(joinMsg, ci.ID)
	log.Printf("Registered client %s at %s\n", ci.ID, ci.Addr)
	return nil
}

// SendMessage: a client sends message to server, server broadcasts to others
func (cs *ChatServer) SendMessage(msg Message, ack *bool) error {
	cs.mu.Lock()
	cs.appendHistory(msg)
	cs.mu.Unlock()

	*ack = true
	go cs.broadcast(msg, msg.From) // don't send back to sender if you want; we will send to all others
	return nil
}

func (cs *ChatServer) GetHistory(n int, history *[]Message) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if n <= 0 || n > len(cs.history) {
		n = len(cs.history)
	}
	start := len(cs.history) - n
	*history = append([]Message{}, cs.history[start:]...)
	return nil
}

func (cs *ChatServer) appendHistory(m Message) {
	cs.history = append(cs.history, m)
	if len(cs.history) > cs.maxHist {
		cs.history = cs.history[len(cs.history)-cs.maxHist:]
	}
}

// broadcast sends message to all clients except excludeID (if non-empty)
func (cs *ChatServer) broadcast(msg Message, excludeID string) {
	cs.mu.Lock()
	clientsCopy := make([]ClientInfo, 0, len(cs.clients))
	for id, ci := range cs.clients {
		if id == excludeID {
			continue
		}
		clientsCopy = append(clientsCopy, ci)
	}
	cs.mu.Unlock()

	var wg sync.WaitGroup
	for _, ci := range clientsCopy {
		wg.Add(1)
		go func(c ClientInfo) {
			defer wg.Done()
			if err := callClientReceive(c.Addr, msg); err != nil {
				log.Printf("Error calling client %s at %s: %v. Removing client.\n", c.ID, c.Addr, err)
				cs.removeClient(c.ID)
			}
		}(ci)
	}
	wg.Wait()
}

func (cs *ChatServer) removeClient(id string) {
	cs.mu.Lock()
	_, ok := cs.clients[id]
	if ok {
		delete(cs.clients, id)
	}
	cs.mu.Unlock()

	leaveMsg := Message{
		From:    "SERVER",
		Content: fmt.Sprintf("User %s left", id),
		Time:    time.Now(),
	}
	log.Printf("[SERVER] %s", leaveMsg.Content)
	go cs.broadcast(leaveMsg, "")
}

// callClientReceive dials client RPC and calls Receive
func callClientReceive(addr string, msg Message) error {
	client, err := rpc.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer client.Close()

	var ack bool
	callErr := client.Call("Client.Receive", msg, &ack)
	if callErr != nil {
		return callErr
	}
	if !ack {
		return errors.New("client did not ack")
	}
	return nil
}

func main() {
	cs := NewChatServer()
	rpc.Register(cs)

	l, err := net.Listen("tcp", ":9000") // server listens on 9000
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}
	defer l.Close()
	log.Println("Chat RPC server listening on :9000")
	for {
		conn, err := l.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
