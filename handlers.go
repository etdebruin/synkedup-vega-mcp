package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// ToolHandler is a function that handles a tool call.
type ToolHandler func(client *APIClient, args map[string]any) (string, error)

// ToolHandlers maps tool names to their handler functions.
var ToolHandlers = map[string]ToolHandler{
	// Read tools
	"list_customers":       handleListCustomers,
	"get_customer":         handleGetCustomer,
	"get_customer_tags":    handleGetCustomerTags,
	"list_projects":        handleListProjects,
	"get_project":          handleGetProject,
	"get_project_visits":   handleGetProjectVisits,
	"list_calendar_events": handleListCalendarEvents,
	"get_calendar_event":   handleGetCalendarEvent,
	"list_items":           handleListItems,
	"get_item":             handleGetItem,
	"list_users":           handleListUsers,
	"list_active_users":    handleListActiveUsers,
	// Write tools
	"create_update_customer":       handleCreateUpdateCustomer,
	"delete_customer":              handleDeleteCustomer,
	"create_project":               handleCreateProject,
	"update_project":               handleUpdateProject,
	"delete_project":               handleDeleteProject,
	"create_update_calendar_event": handleCreateUpdateCalendarEvent,
	"delete_calendar_event":        handleDeleteCalendarEvent,
	"create_update_item":           handleCreateUpdateItem,
	"delete_item":                  handleDeleteItem,
}

func handleListCustomers(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "search"); ok {
		params.Set("search", v)
	}
	if v, ok := intArg(args, "page"); ok {
		params.Set("page", strconv.Itoa(v))
	}
	if v, ok := intArg(args, "limit"); ok {
		params.Set("limit", strconv.Itoa(v))
	}
	if v, ok := boolArg(args, "isCustomer"); ok {
		params.Set("isCustomer", strconv.FormatBool(v))
	}
	if v, ok := boolArg(args, "isLead"); ok {
		params.Set("isLead", strconv.FormatBool(v))
	}
	body, err := client.Get("/api/customers", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetCustomer(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/customers/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetCustomerTags(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "search"); ok {
		params.Set("search", v)
	}
	body, err := client.Get("/api/customers/tags", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListProjects(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "search"); ok {
		params.Set("search", v)
	}
	if v, ok := intArg(args, "page"); ok {
		params.Set("page", strconv.Itoa(v))
	}
	if v, ok := intArg(args, "limit"); ok {
		params.Set("limit", strconv.Itoa(v))
	}
	body, err := client.Get("/api/calendar/open", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetProject(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/jobs/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetProjectVisits(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/jobs/%d/visits", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListCalendarEvents(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "start"); ok {
		params.Set("start", v)
	}
	if v, ok := stringArg(args, "end"); ok {
		params.Set("end", v)
	}
	if v, ok := intArg(args, "projectId"); ok {
		params.Set("projectId", strconv.Itoa(v))
	}
	if v, ok := intArg(args, "customerId"); ok {
		params.Set("customerId", strconv.Itoa(v))
	}
	body, err := client.Get("/api/calendar", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetCalendarEvent(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/calendar/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListItems(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "search"); ok {
		params.Set("search", v)
	}
	if v, ok := intArg(args, "page"); ok {
		params.Set("page", strconv.Itoa(v))
	}
	if v, ok := intArg(args, "limit"); ok {
		params.Set("limit", strconv.Itoa(v))
	}
	if v, ok := stringArg(args, "sku"); ok {
		params.Set("sku", v)
	}
	if v, ok := intArg(args, "classId"); ok {
		params.Set("classId", strconv.Itoa(v))
	}
	body, err := client.Get("/api/items", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetItem(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/items/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListUsers(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/users", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListActiveUsers(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/users/active", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// Argument extraction helpers

func stringArg(args map[string]any, key string) (string, bool) {
	v, ok := args[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func intArg(args map[string]any, key string) (int, bool) {
	v, ok := args[key]
	if !ok {
		return 0, false
	}
	// JSON numbers decode as float64
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case json.Number:
		i, err := n.Int64()
		if err != nil {
			return 0, false
		}
		return int(i), true
	}
	return 0, false
}

func boolArg(args map[string]any, key string) (bool, bool) {
	v, ok := args[key]
	if !ok {
		return false, false
	}
	b, ok := v.(bool)
	return b, ok
}

func floatArg(args map[string]any, key string) (float64, bool) {
	v, ok := args[key]
	if !ok {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		if err != nil {
			return 0, false
		}
		return f, true
	}
	return 0, false
}

func arrayArg(args map[string]any, key string) ([]any, bool) {
	v, ok := args[key]
	if !ok {
		return nil, false
	}
	a, ok := v.([]any)
	return a, ok
}

// --- Write handlers ---

func handleCreateUpdateCustomer(client *APIClient, args map[string]any) (string, error) {
	displayName, ok := stringArg(args, "displayName")
	if !ok || displayName == "" {
		return "", fmt.Errorf("displayName is required")
	}

	body := map[string]any{
		"displayName": displayName,
	}

	if v, ok := intArg(args, "id"); ok {
		body["id"] = v
	}
	if v, ok := stringArg(args, "company"); ok {
		body["company"] = v
	}
	if v, ok := stringArg(args, "firstName"); ok {
		body["firstName"] = v
	}
	if v, ok := stringArg(args, "lastName"); ok {
		body["lastName"] = v
	}
	if v, ok := stringArg(args, "address1"); ok {
		body["address1"] = v
	}
	if v, ok := stringArg(args, "address2"); ok {
		body["address2"] = v
	}
	if v, ok := stringArg(args, "city"); ok {
		body["city"] = v
	}
	if v, ok := stringArg(args, "state"); ok {
		body["state"] = v
	}
	if v, ok := stringArg(args, "zip"); ok {
		body["zip"] = v
	}
	if v, ok := stringArg(args, "countryCode"); ok {
		body["countryCode"] = v
	}
	if v, ok := boolArg(args, "isCustomer"); ok {
		body["isCustomer"] = v
	}
	if v, ok := boolArg(args, "isActive"); ok {
		body["isActive"] = v
	}
	if v, ok := stringArg(args, "tags"); ok {
		body["tags"] = v
	}
	if v, ok := stringArg(args, "notes"); ok {
		body["notes"] = v
	}
	if v, ok := stringArg(args, "salesLead"); ok {
		body["salesLead"] = v
	}
	if v, ok := arrayArg(args, "emails"); ok {
		body["emails"] = v
	}
	if v, ok := arrayArg(args, "phones"); ok {
		body["phones"] = v
	}

	resp, err := client.Post("/api/customers", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteCustomer(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/customers/%d", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Customer %d deleted", id), nil
}

func handleCreateProject(client *APIClient, args map[string]any) (string, error) {
	customerId, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("customerId is required")
	}

	body := map[string]any{
		"customerId": customerId,
	}

	if v, ok := intArg(args, "propertyId"); ok {
		body["propertyId"] = v
	}
	if v, ok := stringArg(args, "company"); ok {
		body["company"] = v
	}
	if v, ok := stringArg(args, "firstName"); ok {
		body["firstName"] = v
	}
	if v, ok := stringArg(args, "lastName"); ok {
		body["lastName"] = v
	}
	if v, ok := stringArg(args, "address1"); ok {
		body["address1"] = v
	}
	if v, ok := stringArg(args, "city"); ok {
		body["city"] = v
	}
	if v, ok := stringArg(args, "state"); ok {
		body["state"] = v
	}
	if v, ok := stringArg(args, "zip"); ok {
		body["zip"] = v
	}
	if v, ok := stringArg(args, "nickname"); ok {
		body["nickname"] = v
	}
	if v, ok := stringArg(args, "phoneNumber"); ok {
		body["phoneNumber"] = v
	}
	if v, ok := stringArg(args, "email"); ok {
		body["email"] = v
	}

	resp, err := client.Post("/api/projects/create", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleUpdateProject(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}

	body := map[string]any{
		"id": id,
	}

	if v, ok := stringArg(args, "name"); ok {
		body["name"] = v
	}
	if v, ok := stringArg(args, "no"); ok {
		body["no"] = v
	}
	if v, ok := stringArg(args, "soldDate"); ok {
		body["soldDate"] = v
	}
	if v, ok := intArg(args, "budgetYear"); ok {
		body["budgetYear"] = v
	}
	if v, ok := boolArg(args, "sold"); ok {
		body["sold"] = v
	}
	if v, ok := boolArg(args, "active"); ok {
		body["active"] = v
	}
	if v, ok := stringArg(args, "status"); ok {
		body["status"] = v
	}
	if v, ok := stringArg(args, "schedulingNotes"); ok {
		body["schedulingNotes"] = v
	}
	if v, ok := stringArg(args, "crewNotes"); ok {
		body["crewNotes"] = v
	}
	if v, ok := stringArg(args, "clientNotes"); ok {
		body["clientNotes"] = v
	}
	if v, ok := stringArg(args, "completedDate"); ok {
		body["completedDate"] = v
	}

	resp, err := client.Post("/api/jobs", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteProject(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/projects/%d", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Project %d deleted", id), nil
}

func handleCreateUpdateCalendarEvent(client *APIClient, args map[string]any) (string, error) {
	start, ok := stringArg(args, "start")
	if !ok || start == "" {
		return "", fmt.Errorf("start is required")
	}

	body := map[string]any{
		"start": start,
	}

	if v, ok := intArg(args, "id"); ok {
		body["id"] = v
	}
	if v, ok := intArg(args, "projectId"); ok {
		body["projectId"] = v
	}
	if v, ok := intArg(args, "projectWorkareaId"); ok {
		body["projectWorkareaId"] = v
	}
	if v, ok := stringArg(args, "crewForemanEmail"); ok {
		body["crewForemanEmail"] = v
	}
	if v, ok := boolArg(args, "allDay"); ok {
		body["allDay"] = v
	}
	if v, ok := stringArg(args, "end"); ok {
		body["end"] = v
	}
	if v, ok := floatArg(args, "dailyManhours"); ok {
		body["dailyManhours"] = v
	}
	if v, ok := boolArg(args, "frozen"); ok {
		body["frozen"] = v
	}
	if v, ok := boolArg(args, "notifications"); ok {
		body["notifications"] = v
	}

	resp, err := client.Post("/api/calendar", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteCalendarEvent(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/calendar/%d", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Calendar event %d deleted", id), nil
}

func handleCreateUpdateItem(client *APIClient, args map[string]any) (string, error) {
	name, ok := stringArg(args, "name")
	if !ok || name == "" {
		return "", fmt.Errorf("name is required")
	}

	body := map[string]any{
		"name": name,
	}

	if v, ok := intArg(args, "id"); ok {
		body["id"] = v
	}
	if v, ok := stringArg(args, "description"); ok {
		body["description"] = v
	}
	if v, ok := intArg(args, "class"); ok {
		body["class"] = v
	}
	if v, ok := stringArg(args, "categories"); ok {
		body["categories"] = v
	}
	if v, ok := stringArg(args, "sku"); ok {
		body["sku"] = v
	}
	if v, ok := stringArg(args, "units"); ok {
		body["units"] = v
	}
	if v, ok := intArg(args, "cost"); ok {
		body["cost"] = v
	}
	if v, ok := boolArg(args, "taxable"); ok {
		body["taxable"] = v
	}
	if v, ok := boolArg(args, "trackQuantity"); ok {
		body["trackQuantity"] = v
	}
	if v, ok := intArg(args, "vendorId"); ok {
		body["vendorId"] = v
	}
	if v, ok := stringArg(args, "tags"); ok {
		body["tags"] = v
	}
	if v, ok := boolArg(args, "isHidden"); ok {
		body["isHidden"] = v
	}

	resp, err := client.Post("/api/items", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteItem(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/items/%d", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Item %d deleted", id), nil
}
