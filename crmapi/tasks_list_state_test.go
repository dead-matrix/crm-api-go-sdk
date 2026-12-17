package crmapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTasksList_State(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/staff/123/auth":
			fmt.Fprint(w, `{"status":"success","data":{"token":"jwt-1","expires_at":"2030-01-01T00:00:00Z"}}`)
		case "/api/tasks/list":
			fmt.Fprint(w, `{"status":"success","data":[
				{"id":1,"text":"a","hide":false,"state":"running"},
				{"id":2,"text":"b","hide":true}
			]}`)
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := mustNewClient(t, server.URL, server.Client())
	items, err := client.TasksList(context.Background(), 10, 1, nil, 20, 0)
	if err != nil {
		t.Fatalf("TasksList error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %v, want 2", items)
	}
	if items[0].State != "running" {
		t.Fatalf("state = %q, want running", items[0].State)
	}
	// Старая CRM без поля state: значение пустое, клиент показывает нейтрально.
	if items[1].State != "" || !items[1].Hide {
		t.Fatalf("legacy item = %+v", items[1])
	}
}
