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
	// Vendors (read)
	"list_vendors":        handleListVendors,
	"list_active_vendors": handleListActiveVendors,
	"get_vendor":          handleGetVendor,
	// Properties (read)
	"list_properties":   handleListProperties,
	"get_property":       handleGetProperty,
	"get_property_tags": handleGetPropertyTags,
	// Invoices & Billing (read)
	"list_customer_invoices": handleListCustomerInvoices,
	"list_billing_projects":  handleListBillingProjects,
	// Budgets (read)
	"list_budgets":       handleListBudgets,
	"get_budgets_by_year": handleGetBudgetsByYear,
	"list_budget_years":  handleListBudgetYears,
	// Budget Worksheets (read)
	"list_budget_worksheets": handleListBudgetWorksheets,
	"get_budget_worksheet":   handleGetBudgetWorksheet,
	// Cost Codes & Divisions (read)
	"list_cost_codes":      handleListCostCodes,
	"list_divisions":       handleListDivisions,
	"list_division_groups": handleListDivisionGroups,
	// User Filters (read)
	"list_crew":         handleListCrew,
	"list_foremen":      handleListForemen,
	"list_sales_people": handleListSalesPeople,
	"list_schedulers":   handleListSchedulers,
	// Sales Leads (read)
	"list_sales_leads": handleListSalesLeads,
	// Account & Tenant (read)
	"get_account":   handleGetAccount,
	"get_my_tenant": handleGetMyTenant,
	// Time Tracking (read)
	"list_timecards":        handleListTimecards,
	"get_timecard":          handleGetTimecard,
	"get_timesheet":         handleGetTimesheet,
	"list_timesheet_filters": handleListTimesheetFilters,
	// Templates (read)
	"list_templates": handleListTemplates,
	"get_template":   handleGetTemplate,
	// Visits (read)
	"list_visits": handleListVisits,
	// Consultations (read)
	"list_consultations": handleListConsultations,
	// Proposals (read)
	"list_proposals": handleListProposals,
	// Attachments (read)
	"list_customer_attachment_folders":  handleListCustomerAttachmentFolders,
	"list_customer_attachments":         handleListCustomerAttachments,
	"list_property_attachment_folders":  handleListPropertyAttachmentFolders,
	"list_property_attachments":         handleListPropertyAttachments,
	"list_job_attachments":              handleListJobAttachments,
	"get_attachment_tags":               handleGetAttachmentTags,
	// Item metadata (read)
	"list_item_categories": handleListItemCategories,
	"list_item_tags":       handleListItemTags,
	"get_item_projects":    handleGetItemProjects,
	// Deleted records (read)
	"list_deleted_customers":  handleListDeletedCustomers,
	"list_deleted_jobs":       handleListDeletedJobs,
	"list_deleted_templates":  handleListDeletedTemplates,
	// Misc read
	"list_canned_responses": handleListCannedResponses,
	"list_email_templates":  handleListEmailTemplates,
	"get_sales_progress":    handleGetSalesProgress,
	"get_customer_emails":   handleGetCustomerEmails,
	// Scheduling (read)
	"list_scheduling_events":      handleListSchedulingEvents,
	"get_scheduling_event_detail": handleGetSchedulingEventDetail,
	// Routing (read)
	"list_routes":          handleListRoutes,
	"get_route":            handleGetRoute,
	"list_route_schedules": handleListRouteSchedules,
	// Jobs web (read)
	"search_jobs": handleSearchJobs,
	// Invoicing (read)
	"list_tax_rates":         handleListTaxRates,
	"get_invoicing_settings": handleGetInvoicingSettings,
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
	// Estimates (write)
	"create_estimate":  handleCreateEstimate,
	"delete_estimate":  handleDeleteEstimate,
	"restore_estimate": handleRestoreEstimate,
	// Vendors (write)
	"create_update_vendor": handleCreateUpdateVendor,
	"delete_vendor":        handleDeleteVendor,
	// Properties (write)
	"create_update_property": handleCreateUpdateProperty,
	"delete_property":        handleDeleteProperty,
	// Budget Worksheets (write)
	"create_update_budget_worksheet": handleCreateUpdateBudgetWorksheet,
	"copy_budget_worksheet":          handleCopyBudgetWorksheet,
	"delete_budget_worksheet":        handleDeleteBudgetWorksheet,
	"apply_budget_worksheet":         handleApplyBudgetWorksheet,
	// Consultations (write)
	"create_update_consultation": handleCreateUpdateConsultation,
	// Tickets (write)
	"create_ticket":  handleCreateTicket,
	"delete_ticket":  handleDeleteTicket,
	"restore_ticket": handleRestoreTicket,
	// Maintenance (write)
	"create_maintenance":  handleCreateMaintenance,
	"delete_maintenance":  handleDeleteMaintenance,
	"restore_maintenance": handleRestoreMaintenance,
	// Restore operations (write)
	"restore_project":  handleRestoreProject,
	"restore_customer": handleRestoreCustomer,
	// Templates (write)
	"delete_template":  handleDeleteTemplate,
	"restore_template": handleRestoreTemplate,
	// Visits (write)
	"create_update_visit": handleCreateUpdateVisit,
	// Items (write)
	"retire_item":  handleRetireItem,
	"restore_item": handleRestoreItem,
	// Sales Leads (write)
	"create_update_sales_lead": handleCreateUpdateSalesLead,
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

// --- Vendors (read) ---

func handleListVendors(client *APIClient, args map[string]any) (string, error) {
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
	body, err := client.Get("/api/vendors", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListActiveVendors(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/vendors/active", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetVendor(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/vendors/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Properties (read) ---

func handleListProperties(client *APIClient, args map[string]any) (string, error) {
	customerId, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: customerId")
	}
	params := url.Values{}
	if v, ok := boolArg(args, "excludeInactive"); ok {
		params.Set("excludeInactive", strconv.FormatBool(v))
	}
	body, err := client.Get(fmt.Sprintf("/api/customers/%d/properties", customerId), params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetProperty(client *APIClient, args map[string]any) (string, error) {
	customerId, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: customerId")
	}
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/customers/%d/properties/%d", customerId, id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetPropertyTags(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "search"); ok {
		params.Set("search", v)
	}
	body, err := client.Get("/api/properties/tags", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Invoices & Billing (read) ---

func handleListCustomerInvoices(client *APIClient, args map[string]any) (string, error) {
	customerId, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: customerId")
	}
	body, err := client.Get(fmt.Sprintf("/api/invoices/customer/%d", customerId), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListBillingProjects(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "startDate"); ok {
		params.Set("startDate", v)
	}
	if v, ok := stringArg(args, "endDate"); ok {
		params.Set("endDate", v)
	}
	body, err := client.Get("/api/billing/projects", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Budgets (read) ---

func handleListBudgets(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/budgets", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetBudgetsByYear(client *APIClient, args map[string]any) (string, error) {
	year, ok := intArg(args, "year")
	if !ok {
		return "", fmt.Errorf("missing required parameter: year")
	}
	body, err := client.Get(fmt.Sprintf("/api/budgets/%d", year), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListBudgetYears(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := boolArg(args, "includeNext"); ok {
		params.Set("includeNext", strconv.FormatBool(v))
	}
	if v, ok := boolArg(args, "includeMissing"); ok {
		params.Set("includeMissing", strconv.FormatBool(v))
	}
	body, err := client.Get("/api/budgets/years", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Cost Codes & Divisions (read) ---

func handleListCostCodes(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/costcodes", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListDivisions(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/divisions", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListDivisionGroups(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := boolArg(args, "onlySchedulable"); ok {
		params.Set("onlySchedulable", strconv.FormatBool(v))
	}
	body, err := client.Get("/api/divisions/groups", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- User Filters (read) ---

func handleListCrew(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/users/crew", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListForemen(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/users/foremen", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListSalesPeople(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/users/sales", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListSchedulers(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/users/schedulers", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Sales Leads (read) ---

func handleListSalesLeads(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/salesleads", nil)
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

// --- Estimates (write) ---

func handleCreateEstimate(client *APIClient, args map[string]any) (string, error) {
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

	resp, err := client.Post("/api/estimates/create", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteEstimate(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/estimates/%d", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Estimate %d deleted", id), nil
}

func handleRestoreEstimate(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	resp, err := client.Post(fmt.Sprintf("/api/estimates/restore/%d", id), map[string]any{})
	if err != nil {
		return "", err
	}
	if len(resp) == 0 {
		return fmt.Sprintf("Estimate %d restored", id), nil
	}
	return string(resp), nil
}

// --- Vendors (write) ---

func handleCreateUpdateVendor(client *APIClient, args map[string]any) (string, error) {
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
	if v, ok := stringArg(args, "contactName"); ok {
		body["contactName"] = v
	}
	if v, ok := stringArg(args, "phone"); ok {
		body["phone"] = v
	}
	if v, ok := stringArg(args, "email"); ok {
		body["email"] = v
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
	if v, ok := stringArg(args, "website"); ok {
		body["website"] = v
	}
	if v, ok := stringArg(args, "notes"); ok {
		body["notes"] = v
	}
	if v, ok := boolArg(args, "isActive"); ok {
		body["isActive"] = v
	}

	resp, err := client.Post("/api/vendors", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteVendor(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/vendors/%d", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Vendor %d deleted", id), nil
}

// --- Properties (write) ---

func handleCreateUpdateProperty(client *APIClient, args map[string]any) (string, error) {
	customerId, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("customerId is required")
	}

	body := map[string]any{}

	if v, ok := intArg(args, "id"); ok {
		body["id"] = v
	}
	if v, ok := stringArg(args, "name"); ok {
		body["name"] = v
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
	if v, ok := stringArg(args, "tags"); ok {
		body["tags"] = v
	}
	if v, ok := stringArg(args, "notes"); ok {
		body["notes"] = v
	}
	if v, ok := boolArg(args, "isActive"); ok {
		body["isActive"] = v
	}

	resp, err := client.Post(fmt.Sprintf("/api/customers/%d/properties", customerId), body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteProperty(client *APIClient, args map[string]any) (string, error) {
	customerId, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("customerId is required")
	}
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/customers/%d/properties/%d", customerId, id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Property %d deleted", id), nil
}

// --- Budget Worksheets (read) ---

func handleListBudgetWorksheets(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/web/budgets/worksheets", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetBudgetWorksheet(client *APIClient, args map[string]any) (string, error) {
	id, ok := stringArg(args, "id")
	if !ok || id == "" {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/web/budgets/worksheets/%s", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Budget Worksheets (write) ---

func handleCreateUpdateBudgetWorksheet(client *APIClient, args map[string]any) (string, error) {
	title, ok := stringArg(args, "title")
	if !ok || title == "" {
		return "", fmt.Errorf("title is required")
	}

	body := map[string]any{
		"title": title,
	}

	if v, ok := stringArg(args, "budgetWorksheetId"); ok {
		body["budgetWorksheetId"] = v
	}
	if v, ok := args["data"]; ok {
		body["data"] = v
	}

	resp, err := client.Post("/api/web/budgets/worksheets", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleCopyBudgetWorksheet(client *APIClient, args map[string]any) (string, error) {
	id, ok := stringArg(args, "id")
	if !ok || id == "" {
		return "", fmt.Errorf("missing required parameter: id")
	}
	title, ok := stringArg(args, "title")
	if !ok || title == "" {
		return "", fmt.Errorf("title is required")
	}

	body := map[string]any{
		"title": title,
	}

	resp, err := client.Post(fmt.Sprintf("/api/web/budgets/worksheets/%s/copy", id), body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteBudgetWorksheet(client *APIClient, args map[string]any) (string, error) {
	id, ok := stringArg(args, "id")
	if !ok || id == "" {
		return "", fmt.Errorf("missing required parameter: id")
	}
	_, err := client.Delete(fmt.Sprintf("/api/web/budgets/worksheets/%s", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Budget worksheet %s deleted", id), nil
}

func handleApplyBudgetWorksheet(client *APIClient, args map[string]any) (string, error) {
	id, ok := stringArg(args, "id")
	if !ok || id == "" {
		return "", fmt.Errorf("missing required parameter: id")
	}
	year, ok := intArg(args, "year")
	if !ok {
		return "", fmt.Errorf("missing required parameter: year")
	}

	resp, err := client.Post(fmt.Sprintf("/api/web/budgets/worksheet/%s/apply/%d", id, year), nil)
	if err != nil {
		return "", err
	}
	if len(resp) == 0 {
		return fmt.Sprintf("Budget worksheet %s applied to year %d", id, year), nil
	}
	return string(resp), nil
}

// --- Consultations (write) ---

func handleCreateUpdateConsultation(client *APIClient, args map[string]any) (string, error) {
	customerId, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("customerId is required")
	}

	body := map[string]any{
		"customerId": customerId,
	}

	if v, ok := intArg(args, "id"); ok {
		body["id"] = v
	}
	if v, ok := intArg(args, "propertyId"); ok {
		body["propertyId"] = v
	}
	if v, ok := stringArg(args, "assignedToEmail"); ok {
		body["assignedToEmail"] = v
	}
	if v, ok := stringArg(args, "date"); ok {
		body["date"] = v
	}
	if v, ok := stringArg(args, "time"); ok {
		body["time"] = v
	}
	if v, ok := stringArg(args, "notes"); ok {
		body["notes"] = v
	}
	if v, ok := stringArg(args, "status"); ok {
		body["status"] = v
	}

	resp, err := client.Post("/api/consultations/addEditConsultation", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

// --- Account & Tenant (read) ---

func handleGetAccount(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/account", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetMyTenant(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/tenants/my", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Time Tracking (read) ---

func handleListTimecards(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "start"); ok {
		params.Set("start", v)
	}
	if v, ok := stringArg(args, "end"); ok {
		params.Set("end", v)
	}
	if v, ok := intArg(args, "page"); ok {
		params.Set("page", strconv.Itoa(v))
	}
	if v, ok := intArg(args, "limit"); ok {
		params.Set("limit", strconv.Itoa(v))
	}
	body, err := client.Get("/api/v2/time/cards", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetTimecard(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/v2/time/cards/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetTimesheet(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/v2/time/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListTimesheetFilters(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/v2/time/filters", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Templates (read) ---

func handleListTemplates(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/templates", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetTemplate(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/templates/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Visits (read) ---

func handleListVisits(client *APIClient, args map[string]any) (string, error) {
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
	body, err := client.Get("/api/mobile/visits", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Consultations (read) ---

func handleListConsultations(client *APIClient, args map[string]any) (string, error) {
	body := map[string]any{}
	if v, ok := stringArg(args, "start"); ok {
		body["start"] = v
	}
	if v, ok := stringArg(args, "end"); ok {
		body["end"] = v
	}
	if v, ok := stringArg(args, "status"); ok {
		body["status"] = v
	}
	if v, ok := intArg(args, "page"); ok {
		body["page"] = v
	}
	if v, ok := intArg(args, "limit"); ok {
		body["limit"] = v
	}
	resp, err := client.Post("/api/consultations/dynamic", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

// --- Proposals (read) ---

func handleListProposals(client *APIClient, args map[string]any) (string, error) {
	jobId, ok := intArg(args, "jobId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: jobId")
	}
	body, err := client.Get(fmt.Sprintf("/api/web/proposals/%d", jobId), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Attachments (read) ---

func handleListCustomerAttachmentFolders(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: customerId")
	}
	body, err := client.Get(fmt.Sprintf("/api/attachments/customers/%d/folders", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListCustomerAttachments(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: customerId")
	}
	folder, ok := stringArg(args, "folder")
	if !ok || folder == "" {
		return "", fmt.Errorf("missing required parameter: folder")
	}
	body, err := client.Get(fmt.Sprintf("/api/attachments/customers/%d/folders/%s", id, url.PathEscape(folder)), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListPropertyAttachmentFolders(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "propertyId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: propertyId")
	}
	body, err := client.Get(fmt.Sprintf("/api/attachments/properties/%d/folders", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListPropertyAttachments(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "propertyId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: propertyId")
	}
	folder, ok := stringArg(args, "folder")
	if !ok || folder == "" {
		return "", fmt.Errorf("missing required parameter: folder")
	}
	body, err := client.Get(fmt.Sprintf("/api/attachments/properties/%d/folders/%s", id, url.PathEscape(folder)), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListJobAttachments(client *APIClient, args map[string]any) (string, error) {
	jobId, ok := intArg(args, "jobId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: jobId")
	}
	body, err := client.Get(fmt.Sprintf("/api/web/attachments/jobs/%d", jobId), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetAttachmentTags(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/attachments/tags", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Item metadata (read) ---

func handleListItemCategories(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/items/categories", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListItemTags(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/items/tags", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetItemProjects(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "itemId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: itemId")
	}
	body, err := client.Get(fmt.Sprintf("/api/items/projectsForItem/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Deleted records (read) ---

func handleListDeletedCustomers(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/customers/deleted", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListDeletedJobs(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/web/jobs/deleted", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListDeletedTemplates(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/templates/deleted", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Misc read ---

func handleListCannedResponses(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/cannedresponses", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListEmailTemplates(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/web/email-templates", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetSalesProgress(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/web/dashboard/sales-progress", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetCustomerEmails(client *APIClient, args map[string]any) (string, error) {
	customerId, ok := intArg(args, "customerId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: customerId")
	}
	body, err := client.Get(fmt.Sprintf("/api/web/customers/%d/emails", customerId), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Scheduling (read) ---

func handleListSchedulingEvents(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "start"); ok {
		params.Set("start", v)
	}
	if v, ok := stringArg(args, "end"); ok {
		params.Set("end", v)
	}
	if v, ok := stringArg(args, "date"); ok {
		params.Set("date", v)
	}
	body, err := client.Get("/api/web/scheduling/events", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetSchedulingEventDetail(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("missing required parameter: id")
	}
	body, err := client.Get(fmt.Sprintf("/api/web/scheduling/events/detail/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Routing (read) ---

func handleListRoutes(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/web/routing", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetRoute(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "routeId")
	if !ok {
		return "", fmt.Errorf("missing required parameter: routeId")
	}
	body, err := client.Get(fmt.Sprintf("/api/web/routing/%d", id), nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleListRouteSchedules(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/web/routing/schedules", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Jobs web (read) ---

func handleSearchJobs(client *APIClient, args map[string]any) (string, error) {
	params := url.Values{}
	if v, ok := stringArg(args, "search"); ok {
		params.Set("search", v)
	}
	if v, ok := stringArg(args, "status"); ok {
		params.Set("status", v)
	}
	if v, ok := intArg(args, "page"); ok {
		params.Set("page", strconv.Itoa(v))
	}
	if v, ok := intArg(args, "limit"); ok {
		params.Set("limit", strconv.Itoa(v))
	}
	body, err := client.Get("/api/web/jobs/search", params)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// --- Invoicing (read) ---

func handleListTaxRates(client *APIClient, args map[string]any) (string, error) {
	body, err := client.Get("/api/web/invoicing/tax-rates", nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleGetInvoicingSettings(client *APIClient, args map[string]any) (string, error) {
	resp, err := client.Post("/api/web/invoicing/settings", map[string]any{})
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

// --- Tickets (write) ---

func handleCreateTicket(client *APIClient, args map[string]any) (string, error) {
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

	resp, err := client.Post("/api/tickets/create", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteTicket(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/tickets/%d", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Ticket %d deleted", id), nil
}

func handleRestoreTicket(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	resp, err := client.Post(fmt.Sprintf("/api/tickets/restore/%d", id), map[string]any{})
	if err != nil {
		return "", err
	}
	if len(resp) == 0 {
		return fmt.Sprintf("Ticket %d restored", id), nil
	}
	return string(resp), nil
}

// --- Maintenance (write) ---

func handleCreateMaintenance(client *APIClient, args map[string]any) (string, error) {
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

	resp, err := client.Post("/api/maintenance/create", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

func handleDeleteMaintenance(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/maintenance/%d", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Maintenance %d deleted", id), nil
}

func handleRestoreMaintenance(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	resp, err := client.Post(fmt.Sprintf("/api/maintenance/restore/%d", id), map[string]any{})
	if err != nil {
		return "", err
	}
	if len(resp) == 0 {
		return fmt.Sprintf("Maintenance %d restored", id), nil
	}
	return string(resp), nil
}

// --- Restore operations (write) ---

func handleRestoreProject(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	resp, err := client.Post(fmt.Sprintf("/api/projects/restore/%d", id), map[string]any{})
	if err != nil {
		return "", err
	}
	if len(resp) == 0 {
		return fmt.Sprintf("Project %d restored", id), nil
	}
	return string(resp), nil
}

func handleRestoreCustomer(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	resp, err := client.Post(fmt.Sprintf("/api/customers/restore/%d", id), map[string]any{})
	if err != nil {
		return "", err
	}
	if len(resp) == 0 {
		return fmt.Sprintf("Customer %d restored", id), nil
	}
	return string(resp), nil
}

// --- Templates (write) ---

func handleDeleteTemplate(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	_, err := client.Delete(fmt.Sprintf("/api/templates/%d", id))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Template %d deleted", id), nil
}

func handleRestoreTemplate(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	resp, err := client.Post(fmt.Sprintf("/api/templates/restore/%d", id), map[string]any{})
	if err != nil {
		return "", err
	}
	if len(resp) == 0 {
		return fmt.Sprintf("Template %d restored", id), nil
	}
	return string(resp), nil
}

// --- Visits (write) ---

func handleCreateUpdateVisit(client *APIClient, args map[string]any) (string, error) {
	body := map[string]any{}

	if v, ok := intArg(args, "id"); ok {
		body["id"] = v
	}
	if v, ok := intArg(args, "projectId"); ok {
		body["projectId"] = v
	}
	if v, ok := intArg(args, "calendarEventId"); ok {
		body["calendarEventId"] = v
	}
	if v, ok := stringArg(args, "date"); ok {
		body["date"] = v
	}
	if v, ok := stringArg(args, "notes"); ok {
		body["notes"] = v
	}
	if v, ok := stringArg(args, "status"); ok {
		body["status"] = v
	}

	resp, err := client.Post("/api/mobile/visits", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}

// --- Items (write) ---

func handleRetireItem(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	resp, err := client.Post(fmt.Sprintf("/api/items/retire/%d", id), map[string]any{})
	if err != nil {
		return "", err
	}
	if len(resp) == 0 {
		return fmt.Sprintf("Item %d retired", id), nil
	}
	return string(resp), nil
}

func handleRestoreItem(client *APIClient, args map[string]any) (string, error) {
	id, ok := intArg(args, "id")
	if !ok {
		return "", fmt.Errorf("id is required")
	}
	resp, err := client.Post(fmt.Sprintf("/api/items/restore/%d", id), map[string]any{})
	if err != nil {
		return "", err
	}
	if len(resp) == 0 {
		return fmt.Sprintf("Item %d restored", id), nil
	}
	return string(resp), nil
}

// --- Sales Leads (write) ---

func handleCreateUpdateSalesLead(client *APIClient, args map[string]any) (string, error) {
	body := map[string]any{}

	if v, ok := intArg(args, "id"); ok {
		body["id"] = v
	}
	if v, ok := stringArg(args, "name"); ok {
		body["name"] = v
	}
	if v, ok := stringArg(args, "color"); ok {
		body["color"] = v
	}
	if v, ok := boolArg(args, "isActive"); ok {
		body["isActive"] = v
	}
	if v, ok := intArg(args, "sortOrder"); ok {
		body["sortOrder"] = v
	}

	resp, err := client.Post("/api/web/sales-leads", body)
	if err != nil {
		return "", err
	}
	return string(resp), nil
}
