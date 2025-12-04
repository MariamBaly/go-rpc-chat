# Go RPC Chat

A chat project written in Go using RPC.

## Project Idea

- An RPC server manages multiple clients.
- When any client sends a message, the server broadcasts it to all other clients in real-time.
- When a new client joins, all clients receive a notification: "User [ID] joined".
- When a client leaves, all clients receive a notification: "User [ID] left".

## Project Structure

cmd/
├─ server/
│ └─ server.go
├─ client/
│ └─ client.go
go.mod
README.md


## How to Run

### 1. Run the Server
```powershell
go run cmd/server/server.go

```

### 2. Run the Clients

Client1:
```powershell
go run cmd/client/client.go user1 :9101 localhost:9000

```

Client2:

```powershell
go run cmd/client/client.go user1 :9101 localhost:9000

```

### 3. Using the Chat

Type a message and press Enter.
To exit the client, type /quit.
