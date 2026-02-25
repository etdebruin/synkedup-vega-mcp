package main

import "encoding/json"

// Server handles MCP protocol messages.
type Server struct {
	client *APIClient
	tools  []MCPTool
}

func NewServer(client *APIClient) *Server {
	return &Server{
		client: client,
		tools:  AllTools(),
	}
}

// HandleMessage processes a JSON-RPC request and returns a response.
func (s *Server) HandleMessage(raw []byte) []byte {
	var req JSONRPCRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return marshalResponse(JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      nil,
			Error: &JSONRPCError{
				Code:    ErrCodeParse,
				Message: "Parse error: " + err.Error(),
			},
		})
	}

	// Notifications have no ID — handle silently
	if req.ID == nil || string(req.ID) == "null" {
		s.handleNotification(req.Method)
		return nil
	}

	var result any
	var rpcErr *JSONRPCError

	switch req.Method {
	case "initialize":
		result = s.handleInitialize(req.Params)
	case "notifications/initialized":
		result = struct{}{} // Acknowledge
	case "tools/list":
		result = s.handleToolsList()
	case "tools/call":
		result, rpcErr = s.handleToolCall(req.Params)
	default:
		rpcErr = &JSONRPCError{
			Code:    ErrCodeMethodNotFound,
			Message: "Method not found: " + req.Method,
		}
	}

	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
	}
	if rpcErr != nil {
		resp.Error = rpcErr
	} else {
		resp.Result = result
	}
	return marshalResponse(resp)
}

func (s *Server) handleNotification(method string) {
	// No-op for notifications
}

func (s *Server) handleInitialize(params json.RawMessage) *InitializeResult {
	return &InitializeResult{
		ProtocolVersion: ProtocolVersion,
		ServerInfo: ServerInfo{
			Name:    "synkedup-mcp",
			Version: Version,
		},
		Capabilities: Capabilities{
			Tools: &ToolsCapability{},
		},
	}
}

func (s *Server) handleToolsList() *ToolsListResult {
	return &ToolsListResult{
		Tools: s.tools,
	}
}

func (s *Server) handleToolCall(params json.RawMessage) (*ToolCallResult, *JSONRPCError) {
	var callParams ToolCallParams
	if err := json.Unmarshal(params, &callParams); err != nil {
		return nil, &JSONRPCError{
			Code:    ErrCodeInvalidParams,
			Message: "Invalid params: " + err.Error(),
		}
	}

	handler, ok := ToolHandlers[callParams.Name]
	if !ok {
		return &ToolCallResult{
			Content: []ContentBlock{{Type: "text", Text: "Unknown tool: " + callParams.Name}},
			IsError: true,
		}, nil
	}

	result, err := handler(s.client, callParams.Arguments)
	if err != nil {
		return &ToolCallResult{
			Content: []ContentBlock{{Type: "text", Text: "Error: " + err.Error()}},
			IsError: true,
		}, nil
	}

	return &ToolCallResult{
		Content: []ContentBlock{{Type: "text", Text: result}},
	}, nil
}

func marshalResponse(resp JSONRPCResponse) []byte {
	data, _ := json.Marshal(resp)
	return data
}
