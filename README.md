# synkedup-vega-mcp

An MCP (Model Context Protocol) server that gives AI assistants access to the SynkedUp business management platform. It exposes SynkedUp's customers, projects, calendar, catalog items, and users as MCP tools over stdio.

## Requirements

- Go 1.23+
- A SynkedUp account with API access

## Build

```bash
go build -o synkedup-vega-mcp .
```

## Configuration

The server requires three environment variables:

| Variable | Description |
|---|---|
| `SYNKEDUP_API_URL` | Base URL of the SynkedUp API |
| `SYNKEDUP_USERNAME` | Account username |
| `SYNKEDUP_PASSWORD` | Account password |

Optional: set `SYNKEDUP_MCP_DEBUG` to a file path to log all JSON-RPC traffic for debugging.

## Usage with Claude Desktop

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "synkedup": {
      "command": "/path/to/synkedup-vega-mcp",
      "env": {
        "SYNKEDUP_API_URL": "https://your-api-url",
        "SYNKEDUP_USERNAME": "your-username",
        "SYNKEDUP_PASSWORD": "your-password"
      }
    }
  }
}
```

## Available Tools

### Read

| Tool | Description |
|---|---|
| `list_customers` | Search and list customers with pagination |
| `get_customer` | Get detailed customer info by ID |
| `get_customer_tags` | Get available customer tags |
| `list_projects` | List open projects with pagination |
| `get_project` | Get detailed project/job info by ID |
| `get_project_visits` | Get scheduled visits for a project |
| `list_calendar_events` | List calendar events by date range |
| `get_calendar_event` | Get calendar event details by ID |
| `list_items` | List catalog items (materials, labor, equipment, etc.) |
| `get_item` | Get detailed catalog item info by ID |
| `list_users` | List all users in the organization |
| `list_active_users` | List active users only |
| `list_vendors` | List all vendors with search and pagination |
| `list_active_vendors` | List only active vendors |
| `get_vendor` | Get detailed vendor info by ID |
| `list_properties` | List properties for a customer |
| `get_property` | Get detailed property info by customer and property ID |
| `get_property_tags` | Get available property tags |
| `list_customer_invoices` | List invoices for a customer |
| `list_billing_projects` | List projects with billing info |
| `list_budgets` | List all budgets |
| `get_budgets_by_year` | Get budgets for a specific year |
| `list_budget_years` | List available budget years |
| `list_budget_worksheets` | List all budget worksheets |
| `get_budget_worksheet` | Get a budget worksheet by ID |
| `list_cost_codes` | List all cost codes |
| `list_divisions` | List all divisions |
| `list_division_groups` | List division groups |
| `list_crew` | List crew members |
| `list_foremen` | List foremen |
| `list_sales_people` | List sales people |
| `list_schedulers` | List schedulers |
| `list_sales_leads` | List all sales leads |

### Write

| Tool | Description |
|---|---|
| `create_update_customer` | Create or update a customer |
| `delete_customer` | Delete a customer |
| `create_project` | Create a new project |
| `update_project` | Update an existing project |
| `delete_project` | Delete a project |
| `create_update_calendar_event` | Create or update a calendar event |
| `delete_calendar_event` | Delete a calendar event |
| `create_update_item` | Create or update a catalog item |
| `delete_item` | Delete a catalog item |
| `create_estimate` | Create a new estimate for a customer |
| `delete_estimate` | Delete an estimate |
| `restore_estimate` | Restore a deleted estimate |
| `create_update_vendor` | Create or update a vendor |
| `delete_vendor` | Delete a vendor |
| `create_update_property` | Create or update a customer property |
| `delete_property` | Delete a customer property |
| `create_update_budget_worksheet` | Create or update a budget worksheet |
| `copy_budget_worksheet` | Copy a budget worksheet |
| `delete_budget_worksheet` | Delete a budget worksheet |
| `apply_budget_worksheet` | Apply a budget worksheet to a year |
| `create_update_consultation` | Create or update a consultation |

## Testing

```bash
go test ./...
```
