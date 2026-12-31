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
)

func settleServer(t *testing.T, status int, reply string, bodies *[]map[string]any) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/staff/123/auth" {
			fmt.Fprint(w, `{"status":"success","data":{"token":"jwt-1","expires_at":"2030-01-01T00:00:00Z"}}`)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		*bodies = append(*bodies, body)
		w.WriteHeader(status)
		fmt.Fprint(w, reply)
	}))
	t.Cleanup(server.Close)
	return mustNewClient(t, server.URL, server.Client())
}

func settledReply(extra string) string {
	return `{"status":"success","data":{"status":"settled","withdrawal_id":7,"paid_usd":30,"available_after_usd":5,"method":"wallet"` + extra + `}}`
}

func TestWithdrawSettleSendsKeyAndReadsReplayed(t *testing.T) {
	yes, no := true, false
	for name, tc := range map[string]struct {
		extra string
		want  *bool
	}{
		"повтор":     {`,"replayed":true`, &yes},
		"первый":     {`,"replayed":false`, &no},
		"старая CRM": {"", nil},
	} {
		t.Run(name, func(t *testing.T) {
			var bodies []map[string]any
			client := settleServer(t, http.StatusOK, settledReply(tc.extra), &bodies)
			key, id, seen := "intent-1", int64(7), int64(3500)
			res, err := client.WithdrawSettle(context.Background(), WithdrawSettleInput{
				UserID: 42, AmountMinor: 3000, Method: " Wallet ", WithdrawalID: &id, IdempotencyKey: &key,
				ExpectedAvailableMinor: &seen,
			})
			if err != nil {
				t.Fatalf("WithdrawSettle() error = %v", err)
			}
			if !reflect.DeepEqual(res.Replayed, tc.want) {
				t.Fatalf("Replayed = %v, want %v", res.Replayed, tc.want)
			}
			want := []map[string]any{{
				"user_id": 42.0, "amount_minor": 3000.0, "method": "wallet",
				"withdrawal_id": 7.0, "idempotency_key": "intent-1", "expected_available_minor": 3500.0,
			}}
			if !reflect.DeepEqual(bodies, want) {
				t.Fatalf("bodies = %v, want %v", bodies, want)
			}
		})
	}
}

func TestReferralsWithdrawSettleBodyHasNoKey(t *testing.T) {
	var bodies []map[string]any
	client := settleServer(t, http.StatusOK, settledReply(""), &bodies)
	if _, err := client.ReferralsWithdrawSettle(context.Background(), 42, 3000, "wallet", nil); err != nil {
		t.Fatalf("ReferralsWithdrawSettle() error = %v", err)
	}
	want := []map[string]any{{"user_id": 42.0, "amount_minor": 3000.0, "method": "wallet"}}
	if !reflect.DeepEqual(bodies, want) {
		t.Fatalf("bodies = %v, want %v", bodies, want)
	}
}

func TestWithdrawSettleRefusesBadInputLocally(t *testing.T) {
	key, seen := strings.Repeat("к", 65), int64(-1)
	for name, in := range map[string]WithdrawSettleInput{
		"длинный ключ":          {UserID: 42, AmountMinor: 3000, Method: "wallet", IdempotencyKey: &key},
		"отрицательный остаток": {UserID: 42, AmountMinor: 3000, Method: "wallet", ExpectedAvailableMinor: &seen},
	} {
		t.Run(name, func(t *testing.T) {
			var bodies []map[string]any
			client := settleServer(t, http.StatusOK, settledReply(""), &bodies)
			_, err := client.WithdrawSettle(context.Background(), in)
			var invalid *ValidationError
			if !errors.As(err, &invalid) || len(bodies) != 0 {
				t.Fatalf("err = %v, запросов %d; нужна ValidationError без запроса", err, len(bodies))
			}
		})
	}
}

func TestWithdrawSettleKeyConflictIsAnError(t *testing.T) {
	var bodies []map[string]any
	client := settleServer(t, http.StatusConflict, `{"detail":"Этот ключ уже провёл другой вывод"}`, &bodies)
	key := "intent-1"
	res, err := client.WithdrawSettle(context.Background(), WithdrawSettleInput{
		UserID: 42, AmountMinor: 3000, Method: "wallet", IdempotencyKey: &key,
	})
	if err == nil || res != nil || len(bodies) != 1 {
		t.Fatalf("res = %v, err = %v, запросов %d; нужна ошибка после одного запроса", res, err, len(bodies))
	}
	t.Logf("%T: %v", err, err)
}
