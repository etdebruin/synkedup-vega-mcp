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

		// --- Vendors (read) ---

		{
			Name:        "list_vendors",
			Description: "List all vendors with optional search and pagination.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"search": map[string]any{
						"type":        "string",
						"description": "Search text to filter vendors",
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
			Name:        "list_active_vendors",
			Description: "List only active vendors.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "get_vendor",
			Description: "Get detailed vendor information by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Vendor ID",
					},
				},
				"required": []any{"id"},
			},
		},

		// --- Properties (read) ---

		{
			Name:        "list_properties",
			Description: "List properties for a customer. Returns property summaries including address and tags.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"customerId": map[string]any{
						"type":        "integer",
						"description": "Customer ID (required)",
					},
					"excludeInactive": map[string]any{
						"type":        "boolean",
						"description": "Exclude inactive properties (default: false)",
					},
				},
				"required": []any{"customerId"},
			},
		},
		{
			Name:        "get_property",
			Description: "Get detailed property information by customer and property ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"customerId": map[string]any{
						"type":        "integer",
						"description": "Customer ID",
					},
					"id": map[string]any{
						"type":        "integer",
						"description": "Property ID",
					},
				},
				"required": []any{"customerId", "id"},
			},
		},
		{
			Name:        "get_property_tags",
			Description: "Get available property tags. Useful for filtering or categorizing properties.",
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

		// --- Invoices & Billing (read) ---

		{
			Name:        "list_customer_invoices",
			Description: "List invoices for a specific customer.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"customerId": map[string]any{
						"type":        "integer",
						"description": "Customer ID (required)",
					},
				},
				"required": []any{"customerId"},
			},
		},
		{
			Name:        "list_billing_projects",
			Description: "List projects with billing information, optionally filtered by date range.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"startDate": map[string]any{
						"type":        "string",
						"description": "Start date filter (ISO 8601 format)",
					},
					"endDate": map[string]any{
						"type":        "string",
						"description": "End date filter (ISO 8601 format)",
					},
				},
			},
		},

		// --- Budgets (read) ---

		{
			Name:        "list_budgets",
			Description: "List all budgets.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "get_budgets_by_year",
			Description: "Get budgets for a specific year.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"year": map[string]any{
						"type":        "integer",
						"description": "Budget year (required)",
					},
				},
				"required": []any{"year"},
			},
		},
		{
			Name:        "list_budget_years",
			Description: "List available budget years.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"includeNext": map[string]any{
						"type":        "boolean",
						"description": "Include next year in results",
					},
					"includeMissing": map[string]any{
						"type":        "boolean",
						"description": "Include years with missing budgets",
					},
				},
			},
		},

		// --- Budget Worksheets (read) ---

		{
			Name:        "list_budget_worksheets",
			Description: "List all budget worksheets. Returns worksheet summaries including ID, title, applied status, and timestamps.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "get_budget_worksheet",
			Description: "Get a budget worksheet by ID. Returns full worksheet details including data.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "string",
						"description": "Budget worksheet ID (GUID)",
					},
				},
				"required": []any{"id"},
			},
		},

		// --- Cost Codes & Divisions (read) ---

		{
			Name:        "list_cost_codes",
			Description: "List all cost codes.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "list_divisions",
			Description: "List all divisions.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "list_division_groups",
			Description: "List division groups, optionally filtered to only schedulable groups.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"onlySchedulable": map[string]any{
						"type":        "boolean",
						"description": "Only return schedulable division groups",
					},
				},
			},
		},

		// --- User Filters (read) ---

		{
			Name:        "list_crew",
			Description: "List crew members.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "list_foremen",
			Description: "List foremen.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "list_sales_people",
			Description: "List sales people.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "list_schedulers",
			Description: "List schedulers.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},

		// --- Sales Leads (read) ---

		{
			Name:        "list_sales_leads",
			Description: "List all sales leads.",
			InputSchema: map[string]any{
				"type":       "object",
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

		// --- Estimates (write) ---

		{
			Name:        "create_estimate",
			Description: "Create a new estimate for a customer. Uses the same fields as create_project. Estimates are projects with type=1.",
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
						"description": "Company name for the estimate",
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
						"description": "Estimate address",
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
						"description": "Estimate nickname",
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
			Name:        "delete_estimate",
			Description: "Delete an estimate by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Estimate ID to delete",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "restore_estimate",
			Description: "Restore a previously deleted estimate by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Estimate ID to restore",
					},
				},
				"required": []any{"id"},
			},
		},

		// --- Vendors (write) ---

		{
			Name:        "create_update_vendor",
			Description: "Create or update a vendor. Set id to 0 (or omit) to create a new vendor, or provide an existing id to update.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Vendor ID (0 or omit to create new)",
					},
					"name": map[string]any{
						"type":        "string",
						"description": "Vendor name (required)",
					},
					"contactName": map[string]any{
						"type":        "string",
						"description": "Contact person name",
					},
					"phone": map[string]any{
						"type":        "string",
						"description": "Phone number",
					},
					"email": map[string]any{
						"type":        "string",
						"description": "Email address",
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
					"website": map[string]any{
						"type":        "string",
						"description": "Website URL",
					},
					"notes": map[string]any{
						"type":        "string",
						"description": "Notes about the vendor",
					},
					"isActive": map[string]any{
						"type":        "boolean",
						"description": "Whether the vendor is active",
					},
				},
				"required": []any{"name"},
			},
		},
		{
			Name:        "delete_vendor",
			Description: "Delete a vendor by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Vendor ID to delete",
					},
				},
				"required": []any{"id"},
			},
		},

		// --- Properties (write) ---

		{
			Name:        "create_update_property",
			Description: "Create or update a customer property. Set id to 0 (or omit) to create a new property, or provide an existing id to update.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"customerId": map[string]any{
						"type":        "integer",
						"description": "Customer ID (required)",
					},
					"id": map[string]any{
						"type":        "integer",
						"description": "Property ID (0 or omit to create new)",
					},
					"name": map[string]any{
						"type":        "string",
						"description": "Property name",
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
					"tags": map[string]any{
						"type":        "string",
						"description": "Comma-separated tags",
					},
					"notes": map[string]any{
						"type":        "string",
						"description": "Notes about the property",
					},
					"isActive": map[string]any{
						"type":        "boolean",
						"description": "Whether the property is active",
					},
				},
				"required": []any{"customerId"},
			},
		},
		{
			Name:        "delete_property",
			Description: "Delete a customer property by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"customerId": map[string]any{
						"type":        "integer",
						"description": "Customer ID",
					},
					"id": map[string]any{
						"type":        "integer",
						"description": "Property ID to delete",
					},
				},
				"required": []any{"customerId", "id"},
			},
		},

		// --- Budget Worksheets (write) ---

		{
			Name:        "create_update_budget_worksheet",
			Description: "Create or update a budget worksheet. Omit budgetWorksheetId to create a new worksheet, or provide an existing ID to update.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"budgetWorksheetId": map[string]any{
						"type":        "string",
						"description": "Worksheet ID (GUID, omit to create new)",
					},
					"title": map[string]any{
						"type":        "string",
						"description": "Worksheet title (required)",
					},
					"data": map[string]any{
						"type":        "object",
						"description": "Worksheet data (opaque JSON object)",
					},
				},
				"required": []any{"title"},
			},
		},
		{
			Name:        "copy_budget_worksheet",
			Description: "Copy a budget worksheet to a new worksheet with the given title.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "string",
						"description": "Worksheet ID to copy (GUID)",
					},
					"title": map[string]any{
						"type":        "string",
						"description": "Title for the new worksheet copy",
					},
				},
				"required": []any{"id", "title"},
			},
		},
		{
			Name:        "delete_budget_worksheet",
			Description: "Delete a budget worksheet by ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "string",
						"description": "Worksheet ID to delete (GUID)",
					},
				},
				"required": []any{"id"},
			},
		},
		{
			Name:        "apply_budget_worksheet",
			Description: "Apply a budget worksheet to a specific year.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "string",
						"description": "Worksheet ID to apply (GUID)",
					},
					"year": map[string]any{
						"type":        "integer",
						"description": "Year to apply the worksheet to",
					},
				},
				"required": []any{"id", "year"},
			},
		},

		// --- Consultations (write) ---

		{
			Name:        "create_update_consultation",
			Description: "Create or update a consultation. Set id to 0 (or omit) to create new, or provide an existing id to update.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "Consultation ID (0 or omit to create new)",
					},
					"customerId": map[string]any{
						"type":        "integer",
						"description": "Customer ID (required)",
					},
					"propertyId": map[string]any{
						"type":        "integer",
						"description": "Property ID",
					},
					"assignedToEmail": map[string]any{
						"type":        "string",
						"description": "Email of the user assigned to the consultation",
					},
					"date": map[string]any{
						"type":        "string",
						"description": "Consultation date (ISO 8601 format)",
					},
					"time": map[string]any{
						"type":        "string",
						"description": "Consultation time",
					},
					"notes": map[string]any{
						"type":        "string",
						"description": "Consultation notes",
					},
					"status": map[string]any{
						"type":        "string",
						"description": "Consultation status",
					},
				},
				"required": []any{"customerId"},
			},
		},
	}
}
