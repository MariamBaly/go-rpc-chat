package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"os"
	"strings"
	"time"
)

type ClientInfo struct {
	ID   string
	Addr string
}

type Message struct {
	From    string
	Content string
	Time    time.Time
}

type Client struct {
	ID string
}

func (c *Client) Receive(msg Message, ack *bool) error {
	*ack = true
	fmt.Printf("[%s] %s: %s\n", msg.Time.Format("15:04:05"), msg.From, msg.Content)
	return nil
}

func startClientRPCServer(id, addr string) {
	client := &Client{ID: id}
	rpc.Register(client)

	l, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("client listen error: %v", err)
	}
	log.Printf("Client %s RPC listening on %s\n", id, addr)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				log.Printf("client accept err: %v", err)
				continue
			}
			go rpc.ServeConn(conn)
		}
	}()
}

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: go run client.go <clientID> <localListenAddr> <serverAddr>")
		fmt.Println("Example: go run client.go user1 :9101 localhost:9000")
		return
	}
	clientID := os.Args[1]
	localAddr := os.Args[2]  // e.g. :9101
	serverAddr := os.Args[3] // e.g. localhost:9000

	// start local RPC server to receive broadcasts
	startClientRPCServer(clientID, localAddr)

	// connect to central server and register
	var server *rpc.Client
	var err error
	for i := 0; i < 5; i++ {
		server, err = rpc.Dial("tcp", serverAddr)
		if err == nil {
			break
		}
		log.Printf("Retry dialing server (%d/5): %v\n", i+1, err)
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		log.Fatalf("cannot connect to server: %v", err)
	}
	defer server.Close()

	clientInfo := ClientInfo{ID: clientID, Addr: localAddr}
	var ack bool
	if err := server.Call("ChatServer.Register", clientInfo, &ack); err != nil || !ack {
		log.Fatalf("register failed: %v", err)
	}
	log.Printf("Registered with server as %s\n", clientID)

	// spawn a goroutine to keep server connection alive (optional)
	go func() {
		for {
			time.Sleep(30 * time.Second)
			// we can call GetHistory(10, &hist) or a no-op ping if needed
		}
	}()

	// Read from stdin and send messages
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Start typing messages. Type /quit to exit.")
	for {
		fmt.Print("> ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		if text == "/quit" {
			fmt.Println("Quitting...")
			return
		}
		msg := Message{
			From:    clientID,
			Content: text,
			Time:    time.Now(),
		}
		var sendAck bool
		if err := server.Call("ChatServer.SendMessage", msg, &sendAck); err != nil || !sendAck {
			log.Printf("error sending message: %v\n", err)
		}
	}
}
