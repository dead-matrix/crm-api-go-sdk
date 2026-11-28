package crmapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSupportTaskResponseCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name      string
		info      string
		profile   string
		available bool
	}{
		{"legacy", `{"text":"report"}`, `{"likes":3}`, false},
		{"unavailable", `{"text":"report"}`, `{"likes":3,"dm_mailing":null,"trafftrust":null}`, false},
		{"available", `{"text":"report","account_ids":[42],"account_sessions":["account-42"]}`,
			`{"likes":3,"dm_mailing":{"sent_today":0,"sent_total":0},"trafftrust":{"accounts":2,"steps":4,"errors":1}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/staff/123/auth":
					expiresAt := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
					fmt.Fprintf(w, `{"status":"success","data":{"token":"test-jwt","expires_at":"%s"}}`, expiresAt)
				case "/api/tasks/info":
					if r.URL.Query().Get("task_id") != "7" || r.URL.Query().Get("task_type") != "dm_mailing" {
						t.Errorf("task query = %s", r.URL.RawQuery)
					}
					fmt.Fprintf(w, `{"status":"success","data":%s}`, tc.info)
				case "/api/profile/statistics":
					fmt.Fprintf(w, `{"status":"success","data":%s}`, tc.profile)
				case "/api/tasks/log":
					w.WriteHeader(http.StatusNotFound)
					fmt.Fprint(w, `{"status":"error","message":"Лог не найден","code":"log_missing"}`)
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()
			client := mustNewClient(t, server.URL, server.Client())

			ctx := context.Background()
			info, err := client.TasksInfo(ctx, 5, 1, "dm_mailing", 7)
			if err != nil || info.Text != "report" {
				t.Fatalf("TasksInfo = %+v, %v", info, err)
			}
			profile, err := client.ProfileStatistics(ctx, 5)
			if err != nil || profile.Likes != 3 {
				t.Fatalf("ProfileStatistics = %+v, %v", profile, err)
			}
			if tc.available {
				if len(info.AccountIDs) != 1 || info.AccountIDs[0] != 42 ||
					len(info.AccountSessions) != 1 || info.AccountSessions[0] != "account-42" {
					t.Fatalf("card account links = %+v", info)
				}
				if profile.DmMailing == nil || *profile.DmMailing != (DmMailingStatistics{}) ||
					profile.TraffTrust == nil || *profile.TraffTrust != (TraffTrustStatistics{Accounts: 2, Steps: 4, Errors: 1}) {
					t.Fatalf("profile counters = %+v, %+v", profile.DmMailing, profile.TraffTrust)
				}
			} else if info.AccountIDs != nil || info.AccountSessions != nil ||
				profile.DmMailing != nil || profile.TraffTrust != nil {
				t.Fatalf("missing fields should stay nil: %+v, %+v", info, profile)
			}

			_, err = client.TasksLog(ctx, 5, "dm_mailing", 7, 1)
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.Code != "log_missing" || apiErr.Status != http.StatusNotFound {
				t.Fatalf("TasksLog error = %v", err)
			}
		})
	}
}
