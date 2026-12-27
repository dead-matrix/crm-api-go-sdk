package crmapi

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestExtendAccess_IdempotencyKey(t *testing.T) {
	account := int64(77)
	key, empty := "ключ 1&2", ""
	for name, tc := range map[string]struct {
		in    ExtendAccessInput
		query string
	}{
		"key":           {ExtendAccessInput{UserID: 42, BotID: 10, Days: 3, IdempotencyKey: &key}, "bot_id=10&days=3&idempotency_key=%D0%BA%D0%BB%D1%8E%D1%87+1%262"},
		"account + key": {ExtendAccessInput{UserID: 42, BotID: 10, Days: 3, AccountID: &account, IdempotencyKey: &key}, "bot_id=10&days=3&idempotency_key=%D0%BA%D0%BB%D1%8E%D1%87+1%262"},
		"no key":        {ExtendAccessInput{UserID: 42, BotID: 10, Days: 3}, "bot_id=10&days=3"},
		"empty key":     {ExtendAccessInput{UserID: 42, BotID: 10, Days: 3, IdempotencyKey: &empty}, "bot_id=10&days=3"},
	} {
		t.Run(name, func(t *testing.T) {
			var query string
			server := newCRMTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				wantRequest(t, r, http.MethodPost, "/api/users/42/access/extend")
				query = r.URL.RawQuery
				writeSuccess(w, `{"user_id":42,"access_end":null}`)
			})
			if _, err := mustNewClient(t, server.URL, server.Client()).ExtendAccess(context.Background(), tc.in); err != nil {
				t.Fatal(err)
			}
			if query != tc.query {
				t.Fatalf("query = %q, want %q", query, tc.query)
			}
		})
	}
}

func TestExtendAccess_KeyLength(t *testing.T) {
	calls := 0
	server := newCRMTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		writeSuccess(w, `{"user_id":42}`)
	})
	client := mustNewClient(t, server.URL, server.Client())
	for _, n := range []int{64, 65} {
		key := strings.Repeat("я", n)
		_, err := client.ExtendAccess(context.Background(), ExtendAccessInput{UserID: 42, BotID: 1, Days: 3, IdempotencyKey: &key})
		var validation *ValidationError
		if got := errors.As(err, &validation); got != (n > 64) {
			t.Fatalf("%d symbols: err = %v", n, err)
		}
	}
	if calls != 1 {
		t.Fatalf("CRM calls = %d, want 1", calls)
	}
}

func TestExtendAccess_AITokens(t *testing.T) {
	for name, tc := range map[string]struct {
		field string
		want  []AccessAITokens
	}{
		"rows":    {`,"ai_tokens":[{"function":"comment","status":"returned","tokens":12000,"message":"Возвращён остаток"}]`, []AccessAITokens{{Function: "comment", Status: "returned", Tokens: 12000, Message: "Возвращён остаток"}}},
		"empty":   {`,"ai_tokens":[]`, []AccessAITokens{}},
		"old CRM": {"", nil},
	} {
		t.Run(name, func(t *testing.T) {
			server := newCRMTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				writeSuccess(w, `{"user_id":42,"access_end":null`+tc.field+`}`)
			})
			res, err := mustNewClient(t, server.URL, server.Client()).ExtendUserAccess(context.Background(), 42, 1, 3)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(res.AITokens, tc.want) {
				t.Fatalf("AITokens = %+v, want %+v", res.AITokens, tc.want)
			}
		})
	}
}
