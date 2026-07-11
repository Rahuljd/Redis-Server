package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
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
		// Parse the incoming RESP command
		parts, err := parseRESP(reader)
		if err != nil {
			// Connection closed or error reading from client
			return
		}

		if len(parts) == 0 {
			continue
		}

		// Extract command (case-insensitive) and handle it
		command := strings.ToUpper(parts[0])
		var response string

		switch command {
		case "PING":
			// PING command returns +PONG\r\n
			response = "+PONG\r\n"

		case "ECHO":
			// ECHO command returns the argument as a bulk string
			if len(parts) > 1 {
				response = encodeBulkString(parts[1])
			} else {
				// ECHO without argument - just return PONG as default
				response = "+PONG\r\n"
			}

		default:
			// Unknown command - default to PONG
			response = "+PONG\r\n"
		}

		// Send the response
		_, err = conn.Write([]byte(response))
		if err != nil {
			// Error writing to connection, close it
			return
		}
	}
}

// parseRESP parses a RESP (Redis Serialization Protocol) message from the reader
// It returns a slice of strings representing the command and its arguments
// For example, *2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n returns ["ECHO", "hey"]
func parseRESP(reader *bufio.Reader) ([]string, error) {
	// Read the first byte to determine the type
	firstByte, err := reader.ReadByte()
	if err != nil {
		return nil, err
	}

	// We expect an array marker for commands
	if firstByte != '*' {
		return nil, fmt.Errorf("expected array (*), got %c", firstByte)
	}

	// Read until \r\n to get the array length
	restOfLine, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	// Parse the number of elements in the array
	var numElements int
	_, err = fmt.Sscanf(restOfLine, "%d\r", &numElements)
	if err != nil {
		return nil, err
	}

	// Read each bulk string in the array
	result := make([]string, 0, numElements)
	for i := 0; i < numElements; i++ {
		// Read the bulk string marker ($)
		bulkMarker, err := reader.ReadByte()
		if err != nil {
			return nil, err
		}

		if bulkMarker != '$' {
			return nil, fmt.Errorf("expected bulk string ($), got %c", bulkMarker)
		}

		// Read until \r\n to get the string length
		lengthLine, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		// Parse the length
		var length int
		_, err = fmt.Sscanf(lengthLine, "%d\r", &length)
		if err != nil {
			return nil, err
		}

		// Read exactly 'length' bytes for the string data
		data := make([]byte, length)
		_, err = reader.Read(data)
		if err != nil {
			return nil, err
		}

		result = append(result, string(data))

		// Read and discard the trailing \r\n
		reader.ReadString('\n')
	}

	return result, nil
}

// encodeBulkString encodes a string as a RESP bulk string
// For example, "hey" becomes $3\r\nhey\r\n
func encodeBulkString(s string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(s), s)
}
