package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Create a TCP listener on port 6379 (default Redis port)
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	// Accept incoming client connections in a loop
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		// Handle the client connection in a separate goroutine
		// This allows the server to handle multiple concurrent clients simultaneously
		// Each client runs in its own goroutine and can send multiple commands
		go handleConnection(conn)
	}
}

// handleConnection processes commands from a single client connection
// It continuously reads commands and sends responses until the client closes the connection
func handleConnection(conn net.Conn) {
	defer conn.Close()

	// Create a buffered reader to read from the connection
	reader := bufio.NewReader(conn)

	// Continuously read commands from the same connection
	for {
		// Read the incoming command from the client
		// In Redis protocol, commands are sent as RESP encoded strings
		// For example: *1\r\n$4\r\nPING\r\n
		_, err := reader.ReadString('\n')
		if err != nil {
			// Connection closed or error reading from client
			return
		}

		// Send PONG response in RESP format (+PONG\r\n)
		// RESP (Redis Serialization Protocol) uses + prefix for simple strings
		response := "+PONG\r\n"
		_, err = conn.Write([]byte(response))
		if err != nil {
			// Error writing to connection, close it
			return
		}
	}
}
