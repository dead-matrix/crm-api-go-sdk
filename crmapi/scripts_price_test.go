package crmapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestScriptsPriceLeavesOptionSetToCRM(t *testing.T) {
	var got []int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/staff/123/auth" {
			_, _ = w.Write([]byte(`{"status":"success","data":{"token":"jwt-1","expires_at":"2030-01-01T00:00:00Z"}}`))
			return
		}
		var body struct {
			Options []int64 `json:"options"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		got = body.Options
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":[{"text":"t","media":["https://cdn.test/chat_cloner.png"]}]}`))
	}))
	defer server.Close()
	client := mustNewClient(t, server.URL, server.Client())

	all := []int64{0, 7, 1, 2, 3, 9, 5, 4, 6, 8}
	items, err := client.ScriptsPrice(context.Background(), all)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, all) || len(items) != 1 || items[0].Media[0] != "https://cdn.test/chat_cloner.png" {
		t.Fatalf("options %v, items %+v", got, items)
	}

	for _, bad := range [][]int64{nil, {-1}, make([]int64, maxPriceOptions+1)} {
		var invalid *ValidationError
		if _, err := client.ScriptsPrice(context.Background(), bad); !errors.As(err, &invalid) {
			t.Errorf("%d options: %v", len(bad), err)
		}
	}
}
