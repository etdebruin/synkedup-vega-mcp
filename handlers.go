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
	"list_customers":      handleListCustomers,
	"get_customer":        handleGetCustomer,
	"get_customer_tags":   handleGetCustomerTags,
	"list_projects":       handleListProjects,
	"get_project":         handleGetProject,
	"get_project_visits":  handleGetProjectVisits,
	"list_calendar_events": handleListCalendarEvents,
	"get_calendar_event":  handleGetCalendarEvent,
	"list_items":          handleListItems,
	"get_item":            handleGetItem,
	"list_users":          handleListUsers,
	"list_active_users":   handleListActiveUsers,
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
