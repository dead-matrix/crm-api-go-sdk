package crmapi

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

// Ответ новой CRM доходит целиком, старая без поля даёт пустой список.
func TestAccessResults_AITokens(t *testing.T) {
	rows := []AccessAITokens{
		{Function: "comment", Status: "returned", Tokens: 12000, Message: "Комментинг: возвращён остаток"},
		{Function: "captcha_solving", Status: "unknown", Message: "Остаток определить не удалось"},
	}
	wire := `,"ai_tokens":[
		{"function":"comment","status":"returned","tokens":12000,"message":"Комментинг: возвращён остаток"},
		{"function":"captcha_solving","status":"unknown","tokens":0,"message":"Остаток определить не удалось"}]`
	for _, tc := range []struct {
		name, field string
		want        []AccessAITokens
	}{
		{"new CRM", wire, rows},
		{"nothing to report", `,"ai_tokens":[]`, []AccessAITokens{}},
		{"old CRM", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newCRMTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				writeSuccess(w, `{"created":true,"user_id":1,"bot_id":1,"op":"grant","action":"add"`+tc.field+`}`)
			})
			client := mustNewClient(t, server.URL, server.Client())
			added, err := client.AddAccess(context.Background(), AddAccessInput{UserID: 1, BotID: 1, Action: ActionAdd})
			if err != nil {
				t.Fatal(err)
			}
			managed, err := client.ManageAccess(context.Background(), AccessManageInput{UserID: 1, BotID: 1, Op: "grant"})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(added.AITokens, tc.want) || !reflect.DeepEqual(managed.AITokens, tc.want) {
				t.Fatalf("AITokens = %+v / %+v, want %+v", added.AITokens, managed.AITokens, tc.want)
			}
		})
	}
}
