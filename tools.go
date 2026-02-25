package main

// AllTools returns the 12 read-only tool definitions.
func AllTools() []MCPTool {
	return []MCPTool{
		{
			Name:        "list_customers",
			Description: "Search and list customers with pagination. Returns customer summaries including ID, display name, tags, contact info, and active/lead status.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"search": map[string]any{
						"type":        "string",
						"description": "Search text to filter customers by name, company, phone, or email",
					},
					"page": map[string]any{
						"type":        "integer",
						"description": "Page number (default: 1)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Results per page (default: 25, max: 1000)",
					},
					"isCustomer": map[string]any{
						"type":        "boolean",
						"description": "Include customers (default: true)",
					},
					"isLead": map[string]any{
						"type":        "boolean",
						"description": "Include leads (default: true)",
					},
				},
			},
		},
		{
			Name:        "get_customer",
			Description: "Get detailed customer information by ID. Returns full profile including addresses, phones, emails, properties, projects count, tags, and consultation history.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Customer ID",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "get_customer_tags",
			Description: "Get available customer tags. Useful for filtering or categorizing customers.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"search": map[string]any{
						"type":        "string",
						"description": "Search text to filter tags",
					},
				},
			},
		},
		{
			Name:        "list_projects",
			Description: "List open projects with pagination and filtering. Returns project summaries from the calendar/open endpoint.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"search": map[string]any{
						"type":        "string",
						"description": "Search text to filter projects",
					},
					"page": map[string]any{
						"type":        "integer",
						"description": "Page number (default: 1)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Results per page (default: 25, max: 1000)",
					},
				},
			},
		},
		{
			Name:        "get_project",
			Description: "Get detailed project/job information by ID. Returns full project details including customer, property, work areas, schedule dates, budget, and crew notes.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Project/job ID",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "get_project_visits",
			Description: "Get visits (scheduled work dates) for a specific project. Returns visit history and upcoming scheduled dates.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Project/job ID",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "list_calendar_events",
			Description: "List calendar events filtered by date range and optional filters. Returns scheduled events including project work, consultations, and other calendar items.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"start": map[string]any{
						"type":        "string",
						"description": "Start date/time (ISO 8601 format, e.g. 2024-01-15)",
					},
					"end": map[string]any{
						"type":        "string",
						"description": "End date/time (ISO 8601 format, e.g. 2024-01-31)",
					},
					"projectId": map[string]any{
						"type":        "integer",
						"description": "Filter by project ID",
					},
					"customerId": map[string]any{
						"type":        "integer",
						"description": "Filter by customer ID",
					},
				},
			},
		},
		{
			Name:        "get_calendar_event",
			Description: "Get detailed information about a specific calendar event by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Calendar event ID",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "list_items",
			Description: "List catalog items (materials, labor, equipment, subcontractor, etc.) with optional filtering. Returns item summaries including name, SKU, class, cost, price, and categories.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"search": map[string]any{
						"type":        "string",
						"description": "Search text to filter items by name or SKU",
					},
					"page": map[string]any{
						"type":        "integer",
						"description": "Page number (default: 1)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Results per page (default: 25, max: 1000)",
					},
					"sku": map[string]any{
						"type":        "string",
						"description": "Filter by exact SKU",
					},
					"classId": map[string]any{
						"type":        "integer",
						"description": "Filter by item class ID",
					},
				},
			},
		},
		{
			Name:        "get_item",
			Description: "Get detailed catalog item information by ID. Returns full item details including pricing, units, categories, and tags.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Item ID",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "list_users",
			Description: "List all users in the organization. Returns user profiles including display name, email, avatar, roles, and active status.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "list_active_users",
			Description: "List only active users in the organization. Same data as list_users but filtered to active users only.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{},
			},
		},
	}
}
