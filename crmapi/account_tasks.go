package crmapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type TaskAccount struct {
	ID         string  `json:"id"`
	TelegramID *string `json:"telegramId"`
	FullName   *string `json:"fullName"`
	Username   *string `json:"username"`
	Phone      *string `json:"phone"`
	State      string  `json:"state"`
}

type TaskAccountsPage struct {
	Items   []TaskAccount `json:"items"`
	HasMore bool          `json:"hasMore"`
}

type AccountTaskActivity struct {
	TaskType  string  `json:"taskType"`
	TaskID    int64   `json:"taskId"`
	Tool      string  `json:"tool"`
	Title     *string `json:"title"`
	StartedAt string  `json:"startedAt"`
	Activity  string  `json:"activity"`
	Reason    *string `json:"reason"`
}

type AccountActivityPage struct {
	Account TaskAccount           `json:"account"`
	AsOf    string                `json:"asOf"`
	Items   []AccountTaskActivity `json:"items"`
	HasMore bool                  `json:"hasMore"`
}

func (c *Client) AccountTasksAvailable(ctx context.Context) (bool, error) {
	// A 404 during staff authentication is not a missing capability route.
	if _, err := c.ensureJWT(ctx); err != nil {
		return false, err
	}
	var out struct {
		Version *int `json:"version"`
	}
	if err := c.get(ctx, "/api/accounts/task-capabilities", nil, true, &out); err != nil {
		var apiErr *APIError
		var httpErr *HTTPError
		if (errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound) ||
			(errors.As(err, &httpErr) && httpErr.Status == http.StatusNotFound) {
			return false, nil
		}
		return false, err
	}
	if out.Version == nil {
		return false, &HTTPError{Message: "missing account tasks version"}
	}
	return *out.Version == 1, nil
}

type accountTasksRequest struct {
	UserID       int64   `json:"user_id"`
	BotID        int     `json:"bot_id"`
	IncludePhone bool    `json:"include_phone"`
	Offset       int     `json:"offset"`
	Limit        int     `json:"limit"`
	Q            *string `json:"q,omitempty"`
	AccountID    string  `json:"accountId,omitempty"`
}

type accountTasksResponse struct {
	Items   []json.RawMessage `json:"items"`
	HasMore *bool             `json:"hasMore"`
	Account json.RawMessage   `json:"account"`
	AsOf    string            `json:"asOf"`
}

func (r accountTasksResponse) validPage(limit int) bool {
	return r.Items != nil && r.HasMore != nil && len(r.Items) <= limit && (!*r.HasMore || len(r.Items) == limit)
}

// Nullable fields are required by v1. A nil pointer alone cannot distinguish
// an explicit null from an incomplete record.
func decodeAccountTaskRow(raw json.RawMessage, dst any, nullable ...string) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return false
	}
	for _, key := range nullable {
		if _, ok := fields[key]; !ok {
			return false
		}
	}
	return json.Unmarshal(raw, dst) == nil
}

func validTaskAccountID(id string) bool {
	n, err := strconv.ParseInt(id, 10, 64)
	return err == nil && n > 0 && strconv.FormatInt(n, 10) == id
}

func (a *TaskAccount) decode(raw json.RawMessage, includePhone bool) bool {
	if !decodeAccountTaskRow(raw, a, "telegramId", "fullName", "username", "phone") ||
		!validTaskAccountID(a.ID) || (!includePhone && a.Phone != nil) {
		return false
	}
	switch a.State {
	case "connected", "ready", "offline", "frozen", "removed", "invalid", "unknown":
		return true
	}
	return false
}

func (a *AccountTaskActivity) decode(raw json.RawMessage, includeMembership bool) bool {
	if !decodeAccountTaskRow(raw, a, "title", "reason") || strings.TrimSpace(a.TaskType) == "" ||
		strings.TrimSpace(a.Tool) == "" || a.TaskID < 1 || a.TaskID > 1<<53-1 {
		return false
	}
	if _, err := time.Parse(time.RFC3339, a.StartedAt); err != nil {
		return false
	}
	switch a.Activity {
	case "working", "unknown":
		return true
	case "dropped", "assigned", "in_task":
		if a.Activity == "in_task" && !includeMembership {
			return false
		}
		return a.Reason != nil && strings.TrimSpace(*a.Reason) != ""
	}
	return false
}

func (c *Client) SearchTaskAccounts(ctx context.Context, userID int64, includePhone bool, q string, offset, limit int) (*TaskAccountsPage, error) {
	if userID <= 0 || !utf8.ValidString(q) || utf8.RuneCountInString(q) > 128 || offset < 0 || limit < 1 || limit > 20 {
		return nil, &ValidationError{Message: "invalid account task search parameters"}
	}
	req := accountTasksRequest{UserID: userID, BotID: 1, IncludePhone: includePhone, Q: &q, Offset: offset, Limit: limit}
	var out accountTasksResponse
	if err := c.post(ctx, "/api/accounts/task-search", nil, true, req, &out); err != nil {
		return nil, err
	}
	if !out.validPage(limit) {
		return nil, &HTTPError{Message: "invalid account task search page"}
	}
	page := TaskAccountsPage{Items: make([]TaskAccount, len(out.Items)), HasMore: *out.HasMore}
	for i, raw := range out.Items {
		if !page.Items[i].decode(raw, includePhone) {
			return nil, &HTTPError{Message: "invalid task account"}
		}
	}
	return &page, nil
}

func (c *Client) GetAccountActivity(ctx context.Context, userID int64, includePhone bool, accountID string, offset, limit int) (*AccountActivityPage, error) {
	return c.getAccountActivity(ctx, userID, includePhone, accountID, offset, limit, false)
}

// GetAccountActivityWithMembership also accepts in_task entries when supported by the CRM.
func (c *Client) GetAccountActivityWithMembership(ctx context.Context, userID int64, includePhone bool, accountID string, offset, limit int) (*AccountActivityPage, error) {
	return c.getAccountActivity(ctx, userID, includePhone, accountID, offset, limit, true)
}

func (c *Client) getAccountActivity(ctx context.Context, userID int64, includePhone bool, accountID string, offset, limit int, includeMembership bool) (*AccountActivityPage, error) {
	if userID <= 0 || !validTaskAccountID(accountID) || offset < 0 || limit < 1 || limit > 10 {
		return nil, &ValidationError{Message: "invalid account activity parameters"}
	}
	req := accountTasksRequest{UserID: userID, BotID: 1, IncludePhone: includePhone, AccountID: accountID, Offset: offset, Limit: limit}
	var headers map[string]string
	if includeMembership {
		headers = map[string]string{"X-Task-Membership": "1"}
	}
	var out accountTasksResponse
	if err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/api/accounts/task-activity", headers, nil, true, req, &out); err != nil {
		return nil, err
	}
	var account TaskAccount
	_, err := time.Parse(time.RFC3339, out.AsOf)
	if err != nil || !out.validPage(limit) || !account.decode(out.Account, includePhone) || account.ID != accountID {
		return nil, &HTTPError{Message: "invalid account activity page"}
	}
	page := AccountActivityPage{Account: account, AsOf: out.AsOf, Items: make([]AccountTaskActivity, len(out.Items)), HasMore: *out.HasMore}
	for i, raw := range out.Items {
		if !page.Items[i].decode(raw, includeMembership) {
			return nil, &HTTPError{Message: "invalid account task activity"}
		}
	}
	return &page, nil
}
