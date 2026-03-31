package main

import (
	"encoding/json"
	"testing"
)

func TestHandleInitialize(t *testing.T) {
	server := NewServer(nil)

	req := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","clientInfo":{"name":"vega","version":"1.0.0"},"capabilities":{}}}`
	resp := server.HandleMessage([]byte(req))

	var rpcResp JSONRPCResponse
	if err := json.Unmarshal(resp, &rpcResp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if rpcResp.Error != nil {
		t.Fatalf("unexpected error: %s", rpcResp.Error.Message)
	}

	resultBytes, _ := json.Marshal(rpcResp.Result)
	var result InitializeResult
	if err := json.Unmarshal(resultBytes, &result); err != nil {
		t.Fatalf("failed to parse result: %v", err)
	}

	if result.ProtocolVersion != ProtocolVersion {
		t.Errorf("expected protocol version %s, got %s", ProtocolVersion, result.ProtocolVersion)
	}
	if result.ServerInfo.Name != "synkedup-mcp" {
		t.Errorf("expected server name synkedup-mcp, got %s", result.ServerInfo.Name)
	}
	if result.Capabilities.Tools == nil {
		t.Error("expected tools capability to be set")
	}
}

func TestHandleToolsList(t *testing.T) {
	server := NewServer(nil)

	req := `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`
	resp := server.HandleMessage([]byte(req))

	var rpcResp JSONRPCResponse
	if err := json.Unmarshal(resp, &rpcResp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if rpcResp.Error != nil {
		t.Fatalf("unexpected error: %s", rpcResp.Error.Message)
	}

	resultBytes, _ := json.Marshal(rpcResp.Result)
	var result ToolsListResult
	if err := json.Unmarshal(resultBytes, &result); err != nil {
		t.Fatalf("failed to parse result: %v", err)
	}

	if len(result.Tools) != 103 {
		t.Errorf("expected 103 tools, got %d", len(result.Tools))
	}

	// Check first tool
	found := false
	for _, tool := range result.Tools {
		if tool.Name == "list_customers" {
			found = true
			if tool.InputSchema == nil {
				t.Error("expected inputSchema to be set")
			}
		}
	}
	if !found {
		t.Error("expected to find list_customers tool")
	}
}

func TestHandleNotificationsInitialized(t *testing.T) {
	server := NewServer(nil)

	req := `{"jsonrpc":"2.0","id":2,"method":"notifications/initialized"}`
	resp := server.HandleMessage([]byte(req))

	var rpcResp JSONRPCResponse
	if err := json.Unmarshal(resp, &rpcResp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if rpcResp.Error != nil {
		t.Fatalf("unexpected error: %s", rpcResp.Error.Message)
	}
}

func TestHandleUnknownMethod(t *testing.T) {
	server := NewServer(nil)

	req := `{"jsonrpc":"2.0","id":3,"method":"unknown/method"}`
	resp := server.HandleMessage([]byte(req))

	var rpcResp JSONRPCResponse
	if err := json.Unmarshal(resp, &rpcResp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if rpcResp.Error == nil {
		t.Fatal("expected error for unknown method")
	}
	if rpcResp.Error.Code != ErrCodeMethodNotFound {
		t.Errorf("expected error code %d, got %d", ErrCodeMethodNotFound, rpcResp.Error.Code)
	}
}

func TestHandleNotificationNoResponse(t *testing.T) {
	server := NewServer(nil)

	// Notification has no ID
	req := `{"jsonrpc":"2.0","method":"notifications/initialized"}`
	resp := server.HandleMessage([]byte(req))

	if resp != nil {
		t.Error("expected nil response for notification")
	}
}

func TestHandleToolCallUnknownTool(t *testing.T) {
	server := NewServer(nil)

	req := `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"nonexistent_tool","arguments":{}}}`
	resp := server.HandleMessage([]byte(req))

	var rpcResp JSONRPCResponse
	if err := json.Unmarshal(resp, &rpcResp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if rpcResp.Error != nil {
		t.Fatalf("unexpected JSON-RPC error: %s", rpcResp.Error.Message)
	}

	// Should return tool result with isError=true
	resultBytes, _ := json.Marshal(rpcResp.Result)
	var result ToolCallResult
	if err := json.Unmarshal(resultBytes, &result); err != nil {
		t.Fatalf("failed to parse result: %v", err)
	}

	if !result.IsError {
		t.Error("expected isError to be true for unknown tool")
	}
}
