package crmapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	taskAccountJSON  = `{"id":"18","telegramId":"5000000000","fullName":null,"username":"demo","phone":null,"state":"frozen"}`
	taskActivityJSON = `{"taskType":"liker","taskId":160,"tool":"Лайкер","title":null,"startedAt":"2026-12-27T09:10:00Z","activity":"dropped","reason":"Пауза"}`
	taskPageJSON     = `{"account":` + taskAccountJSON + `,"asOf":"2026-12-27T09:30:00Z","items":[` + taskActivityJSON + `],"hasMore":false}`
)

func accountTasksClient(t *testing.T, path, body string, status int, response string, wantMembership ...string) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/staff/123/auth" {
			if r.Header.Values("X-Task-Membership") != nil {
				t.Error("membership header sent during authentication")
			}
			fmt.Fprintf(w, `{"status":"success","data":{"token":"test","expires_at":"%s"}}`, time.Now().Add(time.Hour).Format(time.RFC3339))
			return
		}
		if r.URL.RequestURI() != path || r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("X-Staff-ID") != "123" {
			t.Errorf("unexpected CRM request for %s", path)
		}
		if got := r.Header.Values("X-Task-Membership"); !reflect.DeepEqual(got, wantMembership) {
			t.Errorf("X-Task-Membership = %q, want %q", got, wantMembership)
		}
		if body == "" {
			if r.Method != http.MethodGet || r.ContentLength != 0 {
				t.Error("expected GET without body")
			}
		} else {
			var got, want map[string]any
			if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&got) != nil ||
				json.Unmarshal([]byte(body), &want) != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("unexpected POST request for %s", path)
			}
		}
		w.WriteHeader(status)
		fmt.Fprint(w, response)
	}))
	t.Cleanup(server.Close)
	return mustNewClient(t, server.URL, server.Client())
}

func TestAccountTasksAvailable(t *testing.T) {
	for _, tc := range []struct {
		name               string
		status             int
		response           string
		available, wantErr bool
	}{
		{"v1", 200, `{"status":"success","data":{"version":1}}`, true, false},
		{"future", 200, `{"status":"success","data":{"version":2}}`, false, false},
		{"legacy", 404, `{"detail":"Not Found"}`, false, false},
		{"plain404", 404, "Not Found", false, false},
		{"forbidden", 403, `{"status":"error"}`, false, true},
		{"missing", 200, `{"status":"success","data":{}}`, false, true},
		{"string", 200, `{"status":"success","data":{"version":"1"}}`, false, true},
		{"error", 503, `{"status":"error"}`, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := accountTasksClient(t, "/api/accounts/task-capabilities", "", tc.status, tc.response)
			got, err := client.AccountTasksAvailable(context.Background())
			if got != tc.available || (err != nil) != tc.wantErr {
				t.Fatalf("available=%v err=%v", got, err)
			}
		})
	}
}

func TestAccountTasksAuthNotFound(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	client := mustNewClient(t, server.URL, server.Client())
	if available, err := client.AccountTasksAvailable(context.Background()); err == nil || available {
		t.Fatalf("staff lookup failure suppressed: available=%v err=%v", available, err)
	}
}

func TestSearchTaskAccounts(t *testing.T) {
	account := strings.Replace(taskAccountJSON, `"phone":null`, `"phone":"+7000"`, 1)
	data := `{"items":[` + account + `],"hasMore":true}`
	client := accountTasksClient(t, "/api/accounts/task-search",
		`{"user_id":5000000001,"bot_id":1,"include_phone":true,"q":"+7 (000)","offset":4,"limit":1}`, 200,
		`{"status":"success","data":`+data+`}`)
	page, err := client.SearchTaskAccounts(context.Background(), 5000000001, true, "+7 (000)", 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	assertAccountTasksJSON(t, page, data)
}

func assertAccountTasksJSON(t *testing.T, page any, want string) {
	t.Helper()
	raw, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	var gotJSON, wantJSON any
	if json.Unmarshal(raw, &gotJSON) != nil || json.Unmarshal([]byte(want), &wantJSON) != nil || !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Error("page differs from v1 response")
	}
}

const searchBody = `{"user_id":7,"bot_id":1,"include_phone":false,"q":"","offset":0,"limit":20}`
const activityBody = `{"user_id":7,"bot_id":1,"include_phone":false,"accountId":"18","offset":10,"limit":10}`

func TestSearchTaskAccountsPages(t *testing.T) {
	for name, data := range map[string]string{
		"empty":           `{"items":[],"hasMore":false}`,
		"null":            `null`,
		"missingItems":    `{"hasMore":false}`,
		"missingHasMore":  `{"items":[]}`,
		"shortPage":       `{"items":[],"hasMore":true}`,
		"missingNullable": `{"items":[` + strings.Replace(taskAccountJSON, `"phone":null,`, "", 1) + `],"hasMore":false}`,
		"hiddenPhone":     `{"items":[` + strings.Replace(taskAccountJSON, `"phone":null`, `"phone":"123"`, 1) + `],"hasMore":false}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := accountTasksClient(t, "/api/accounts/task-search", searchBody, 200, `{"status":"success","data":`+data+`}`)
			page, err := client.SearchTaskAccounts(context.Background(), 7, false, "", 0, 20)
			if name == "empty" {
				if err != nil {
					t.Fatal(err)
				}
				assertAccountTasksJSON(t, page, data)
			} else if err == nil || page != nil {
				t.Error("accepted incomplete or unauthorized response")
			}
		})
	}
}

func TestGetAccountActivity(t *testing.T) {
	for name, data := range map[string]string{
		"valid":         taskPageJSON,
		"membership":    strings.Replace(taskPageJSON, "dropped", "in_task", 1),
		"foreign":       strings.Replace(taskPageJSON, `"18"`, `"19"`, 1),
		"missingReason": strings.Replace(taskPageJSON, `"Пауза"`, "null", 1),
		"missingTitle":  strings.Replace(taskPageJSON, `"title":null,`, "", 1),
		"badTime":       strings.Replace(taskPageJSON, "09:30:00Z", "09:30:00", 1),
		"invalidTask":   strings.Replace(taskPageJSON, "160", "9007199254740992", 1),
		"missingPage":   `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := accountTasksClient(t, "/api/accounts/task-activity", activityBody, 200, `{"status":"success","data":`+data+`}`)
			page, err := client.GetAccountActivity(context.Background(), 7, false, "18", 10, 10)
			if name == "valid" {
				if err != nil {
					t.Fatal(err)
				}
				assertAccountTasksJSON(t, page, data)
			} else if err == nil || page != nil {
				t.Error("accepted invalid account activity page")
			}
		})
	}
}

func TestGetAccountActivityWithMembership(t *testing.T) {
	membership := strings.Replace(taskPageJSON, "dropped", "in_task", 1)
	for _, tc := range []struct {
		name, data string
		valid      bool
	}{
		{"legacyCRM", taskPageJSON, true},
		{"membership", membership, true},
		{"missingReason", strings.Replace(membership, `,"reason":"Пауза"`, "", 1), false},
		{"nullReason", strings.Replace(membership, `"Пауза"`, "null", 1), false},
		{"emptyReason", strings.Replace(membership, "Пауза", "", 1), false},
		{"blankReason", strings.Replace(membership, "Пауза", "  ", 1), false},
		{"unsupported", strings.Replace(membership, "in_task", "future", 1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := accountTasksClient(t, "/api/accounts/task-activity", activityBody, 200, `{"status":"success","data":`+tc.data+`}`, "1")
			page, err := client.GetAccountActivityWithMembership(context.Background(), 7, false, "18", 10, 10)
			if tc.valid {
				if err != nil {
					t.Fatal(err)
				}
				assertAccountTasksJSON(t, page, tc.data)
			} else if err == nil || page != nil {
				t.Error("accepted invalid account activity page")
			}
		})
	}
}

func TestAccountTasksErrors(t *testing.T) {
	ctx := context.Background()
	client := accountTasksClient(t, "/api/accounts/task-search", searchBody, 503, `{"status":"error","code":"unavailable"}`)
	var apiErr *APIError
	if page, err := client.SearchTaskAccounts(ctx, 7, false, "", 0, 20); page != nil || !errors.As(err, &apiErr) || apiErr.Status != 503 {
		t.Fatalf("expected 503, got %v", err)
	}
	client = accountTasksClient(t, "/api/accounts/task-activity", activityBody, 404, `{"status":"error"}`)
	if page, err := client.GetAccountActivity(ctx, 7, false, "18", 10, 10); page != nil || !errors.As(err, &apiErr) || apiErr.Status != 404 {
		t.Fatalf("expected 404, got %v", err)
	}
}

func TestAccountTasksValidation(t *testing.T) {
	ctx := context.Background()
	client := &Client{}
	_, badQuery := client.SearchTaskAccounts(ctx, 1, false, strings.Repeat("я", 129), 0, 20)
	_, badUser := client.SearchTaskAccounts(ctx, 0, false, "", 0, 20)
	_, badOffset := client.SearchTaskAccounts(ctx, 1, false, "", -1, 20)
	_, badSearchLimit := client.SearchTaskAccounts(ctx, 1, false, "", 0, 21)
	_, badAccount := client.GetAccountActivity(ctx, 1, false, "0", 0, 10)
	_, badActivityLimit := client.GetAccountActivity(ctx, 1, false, "18", 0, 11)
	for _, err := range []error{badQuery, badUser, badOffset, badSearchLimit, badAccount, badActivityLimit} {
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) {
			t.Errorf("expected ValidationError, got %v", err)
		}
	}
}
