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

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		resp := server.HandleMessage(line)
		if resp == nil {
			continue // Notification, no response needed
		}

		fmt.Fprintf(os.Stdout, "%s\n", resp)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "synkedup-mcp: stdin read error: %v\n", err)
		os.Exit(1)
	}
}
