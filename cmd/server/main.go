package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"

	"go-redis-kv/internal/resp"
	"go-redis-kv/internal/storage"
)

func main() {
	// Initialize our safe storage engine
	store := storage.NewKVStore()

	// Listen on standard Redis port 6379
	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
		return
	}
	defer listener.Close()

	fmt.Println("🚀 Custom Go-Redis Server running on port :6379...")

	for {
		// Accept incoming client connections
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Connection error: %v\n", err)
			continue
		}

		// Handle each client concurrently using a Goroutine
		go handleClient(conn, store)
	}
}

func handleClient(conn net.Conn, store *storage.KVStore) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		// Parse incoming RESP commands from the client
		args, err := resp.ParseCommand(reader)
		if err != nil {
			if err == io.EOF {
				return // Client disconnected normally
			}
			conn.Write([]byte("-ERR " + err.Error() + "\r\n"))
			return
		}

		if len(args) == 0 {
			continue
		}

		// Convert command to uppercase (e.g., "set" -> "SET")
		command := strings.ToUpper(args[0])

		switch command {
		case "SET":
			if len(args) != 3 {
				conn.Write([]byte("-ERR wrong number of arguments for 'set' command\r\n"))
				continue
			}
			store.Set(args[1], args[2])
			// Respond with Redis standard Simple String OK
			conn.Write([]byte("+OK\r\n"))

		case "GET":
			if len(args) != 2 {
				conn.Write([]byte("-ERR wrong number of arguments for 'get' command\r\n"))
				continue
			}
			val, exists := store.Get(args[1])
			if !exists {
				// Respond with Redis standard Null Bulk String
				conn.Write([]byte("$-1\r\n"))
			} else {
				// Respond with Redis standard Bulk String format
				conn.Write([]byte(fmt.Sprintf("$%d\r\n%s\r\n", len(val), val)))
			}

		case "PING":
			conn.Write([]byte("+PONG\r\n"))

		default:
			conn.Write([]byte("-ERR unknown command '" + args[0] + "'\r\n"))
		}
	}
}
