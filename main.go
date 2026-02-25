package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	// Read configuration from environment
	apiURL := os.Getenv("SYNKEDUP_API_URL")
	username := os.Getenv("SYNKEDUP_USERNAME")
	password := os.Getenv("SYNKEDUP_PASSWORD")

	if apiURL == "" || username == "" || password == "" {
		log.Fatal("Required environment variables: SYNKEDUP_API_URL, SYNKEDUP_USERNAME, SYNKEDUP_PASSWORD")
	}

	// Authenticate
	auth := NewAuth(apiURL, username, password)
	if err := auth.Login(); err != nil {
		log.Fatalf("Authentication failed: %v", err)
	}

	// Log to stderr (stdout is reserved for JSON-RPC)
	fmt.Fprintln(os.Stderr, "synkedup-mcp: authenticated, ready for requests")

	// Create API client and MCP server
	client := NewAPIClient(auth, apiURL)
	server := NewServer(client)

	// Stdio loop: read JSON-RPC from stdin, write responses to stdout
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 10*1024*1024)

	var debugLog *os.File
	if debugFile := os.Getenv("SYNKEDUP_MCP_DEBUG"); debugFile != "" {
		var err error
		debugLog, err = os.OpenFile(debugFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "synkedup-mcp: failed to open debug log: %v\n", err)
		}
	}

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		if debugLog != nil {
			fmt.Fprintf(debugLog, "RECV: %s\n", line)
		}

		resp := server.HandleMessage(line)
		if resp == nil {
			continue // Notification, no response needed
		}

		if debugLog != nil {
			fmt.Fprintf(debugLog, "SEND: %s\n", resp)
		}

		fmt.Fprintf(os.Stdout, "%s\n", resp)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "synkedup-mcp: stdin read error: %v\n", err)
		os.Exit(1)
	}
}
