package main

// AllTools returns all tool definitions (read + write).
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

		// --- Write tools ---

		{
			Name:        "create_update_customer",
			Description: "Create or update a customer. Set id to 0 (or omit) to create a new customer, or provide an existing id to update.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Customer ID (0 or omit to create new)",
					},
					"displayName": map[string]any{
						"type":        "string",
						"description": "Display name for the customer (required)",
					},
					"company": map[string]any{
						"type":        "string",
						"description": "Company name",
					},
					"firstName": map[string]any{
						"type":        "string",
						"description": "First name",
					},
					"lastName": map[string]any{
						"type":        "string",
						"description": "Last name",
					},
					"address1": map[string]any{
						"type":        "string",
						"description": "Street address line 1",
					},
					"address2": map[string]any{
						"type":        "string",
						"description": "Street address line 2",
					},
					"city": map[string]any{
						"type":        "string",
						"description": "City",
					},
					"state": map[string]any{
						"type":        "string",
						"description": "State/province code",
					},
					"zip": map[string]any{
						"type":        "string",
						"description": "ZIP/postal code",
					},
					"countryCode": map[string]any{
						"type":        "string",
						"description": "Country code (e.g. US)",
					},
					"isCustomer": map[string]any{
						"type":        "boolean",
						"description": "Whether this is a customer (vs lead)",
					},
					"isActive": map[string]any{
						"type":        "boolean",
						"description": "Whether the customer is active",
					},
					"tags": map[string]any{
						"type":        "string",
						"description": "Comma-separated tags",
					},
					"notes": map[string]any{
						"type":        "string",
						"description": "Notes about the customer",
					},
					"salesLead": map[string]any{
						"type":        "string",
						"description": "Sales lead name or email",
					},
					"emails": map[string]any{
						"type":        "array",
						"description": "Email addresses",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"address":     map[string]any{"type": "string"},
								"description": map[string]any{"type": "string"},
								"isPrimary":   map[string]any{"type": "boolean"},
							},
						},
					},
					"phones": map[string]any{
						"type":        "array",
						"description": "Phone numbers",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"type":        map[string]any{"type": "string"},
								"number":      map[string]any{"type": "string"},
								"description": map[string]any{"type": "string"},
								"isPrimary":   map[string]any{"type": "boolean"},
							},
						},
					},
				},
				"required": []any{"displayName"},
			},
		},
		{
			Name:        "delete_customer",
			Description: "Delete a customer by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Customer ID to delete",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "create_project",
			Description: "Create a new project for a customer. Requires customerId at minimum.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"customerId": map[string]any{
						"type":        "integer",
						"description": "Customer ID (required)",
					},
					"propertyId": map[string]any{
						"type":        "integer",
						"description": "Property ID",
					},
					"company": map[string]any{
						"type":        "string",
						"description": "Company name for the project",
					},
					"firstName": map[string]any{
						"type":        "string",
						"description": "Contact first name",
					},
					"lastName": map[string]any{
						"type":        "string",
						"description": "Contact last name",
					},
					"address1": map[string]any{
						"type":        "string",
						"description": "Project address",
					},
					"city": map[string]any{
						"type":        "string",
						"description": "City",
					},
					"state": map[string]any{
						"type":        "string",
						"description": "State/province code",
					},
					"zip": map[string]any{
						"type":        "string",
						"description": "ZIP/postal code",
					},
					"nickname": map[string]any{
						"type":        "string",
						"description": "Project nickname",
					},
					"phoneNumber": map[string]any{
						"type":        "string",
						"description": "Contact phone number",
					},
					"email": map[string]any{
						"type":        "string",
						"description": "Contact email",
					},
				},
				"required": []any{"customerId"},
			},
		},
		{
			Name:        "update_project",
			Description: "Update an existing project/job by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Project/job ID (required)",
					},
					"name": map[string]any{
						"type":        "string",
						"description": "Project name",
					},
					"no": map[string]any{
						"type":        "string",
						"description": "Project number",
					},
					"soldDate": map[string]any{
						"type":        "string",
						"description": "Date sold (ISO 8601)",
					},
					"budgetYear": map[string]any{
						"type":        "integer",
						"description": "Budget year",
					},
					"sold": map[string]any{
						"type":        "boolean",
						"description": "Whether the project is sold",
					},
					"active": map[string]any{
						"type":        "boolean",
						"description": "Whether the project is active",
					},
					"status": map[string]any{
						"type":        "string",
						"description": "Project status",
					},
					"schedulingNotes": map[string]any{
						"type":        "string",
						"description": "Notes for scheduling",
					},
					"crewNotes": map[string]any{
						"type":        "string",
						"description": "Notes for crew",
					},
					"clientNotes": map[string]any{
						"type":        "string",
						"description": "Notes for client",
					},
					"completedDate": map[string]any{
						"type":        "string",
						"description": "Date completed (ISO 8601)",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "delete_project",
			Description: "Delete a project by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Project ID to delete",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "create_update_calendar_event",
			Description: "Create or update a calendar event. Set id to 0 (or omit) to create a new event, or provide an existing id to update.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Calendar event ID (0 or omit to create new)",
					},
					"projectId": map[string]any{
						"type":        "integer",
						"description": "Associated project ID",
					},
					"projectWorkareaId": map[string]any{
						"type":        "integer",
						"description": "Associated project work area ID",
					},
					"crewForemanEmail": map[string]any{
						"type":        "string",
						"description": "Email of the crew foreman assigned",
					},
					"allDay": map[string]any{
						"type":        "boolean",
						"description": "Whether this is an all-day event",
					},
					"start": map[string]any{
						"type":        "string",
						"description": "Start date/time (ISO 8601 format, required)",
					},
					"end": map[string]any{
						"type":        "string",
						"description": "End date/time (ISO 8601 format)",
					},
					"dailyManhours": map[string]any{
						"type":        "number",
						"description": "Daily manhours allocated",
					},
					"frozen": map[string]any{
						"type":        "boolean",
						"description": "Whether the event is frozen (locked)",
					},
					"notifications": map[string]any{
						"type":        "boolean",
						"description": "Whether to send notifications",
					},
				},
				"required": []any{"start"},
			},
		},
		{
			Name:        "delete_calendar_event",
			Description: "Delete a calendar event by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Calendar event ID to delete",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "create_update_item",
			Description: "Create or update a catalog item. Set id to 0 (or omit) to create a new item, or provide an existing id to update.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Item ID (0 or omit to create new)",
					},
					"name": map[string]any{
						"type":        "string",
						"description": "Item name (required)",
					},
					"description": map[string]any{
						"type":        "string",
						"description": "Item description",
					},
					"class": map[string]any{
						"type":        "integer",
						"description": "Item class: 0=material, 1=labor, 2=equipment, 3=subcontractor",
					},
					"categories": map[string]any{
						"type":        "string",
						"description": "Item categories",
					},
					"sku": map[string]any{
						"type":        "string",
						"description": "Stock keeping unit",
					},
					"units": map[string]any{
						"type":        "string",
						"description": "Unit of measure (e.g. each, sqft, hour)",
					},
					"cost": map[string]any{
						"type":        "integer",
						"description": "Cost in cents",
					},
					"taxable": map[string]any{
						"type":        "boolean",
						"description": "Whether the item is taxable",
					},
					"trackQuantity": map[string]any{
						"type":        "boolean",
						"description": "Whether to track inventory quantity",
					},
					"vendorId": map[string]any{
						"type":        "integer",
						"description": "Vendor ID",
					},
					"tags": map[string]any{
						"type":        "string",
						"description": "Comma-separated tags",
					},
					"isHidden": map[string]any{
						"type":        "boolean",
						"description": "Whether the item is hidden from lists",
					},
				},
				"required": []any{"name"},
			},
		},
		{
			Name:        "delete_item",
			Description: "Delete a catalog item by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Item ID to delete",
					},
				},
				"required": []any{"id"},
			},
		},
	}
}
