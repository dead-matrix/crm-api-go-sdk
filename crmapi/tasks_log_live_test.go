package crmapi

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTasksLogOfUnfinishedTask(t *testing.T) {
	line := strings.Repeat("я", 40) + "\n"
	big := strings.Repeat(line, 4*liveTaskLogLimit/len(line))
	complete, body := "", ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/staff/123/auth" {
			_, _ = w.Write([]byte(`{"status":"success","data":{"token":"jwt-1","expires_at":"2030-01-01T00:00:00Z"}}`))
			return
		}
		if r.URL.Query().Get("allow_running") != "true" {
			t.Errorf("query: %s", r.URL.RawQuery)
		}
		if complete != "" {
			w.Header().Set("X-Task-Log-Complete", complete)
		}
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	client := mustNewClient(t, server.URL, server.Client())

	for _, c := range []struct {
		name, complete, body  string
		incomplete, truncated bool
	}{
		{"идёт, лог короткий", "0", line, true, false},
		{"идёт, лог большой", "0", big, true, true},
		{"завершена, лог большой", "1", big, false, false},
		{"прежняя CRM без заголовка", "", big, false, false},
	} {
		complete, body = c.complete, c.body
		res, err := client.TasksLog(context.Background(), 1, "dm_mailing", 159, 1)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if res.Incomplete != c.incomplete || res.Truncated != c.truncated {
			t.Errorf("%s: incomplete %v, truncated %v", c.name, res.Incomplete, res.Truncated)
		}
		if !c.truncated && string(res.Content) != c.body {
			t.Errorf("%s: лог изменён", c.name)
		}
		if c.truncated && (len(res.Content) > liveTaskLogLimit || len(res.Content)%len(line) != 0 ||
			!bytes.HasSuffix([]byte(c.body), res.Content)) {
			t.Errorf("%s: %d байт, не целые последние строки", c.name, len(res.Content))
		}
	}
}

func TestReadTailLongLine(t *testing.T) {
	// 1 048 579 bytes: the limit falls inside a character.
	long := strings.Repeat("я", (liveTaskLogLimit+2)/2) + "x"
	for name, body := range map[string]string{
		"без переноса":            long,
		"перенос в конце":         long[:len(long)-1] + "\n",
		"строка больше 2 лимитов": strings.Repeat("я", 3*liveTaskLogLimit/2) + "x\n",
	} {
		got, truncated, err := readTail(strings.NewReader(body), liveTaskLogLimit)
		if err != nil || !truncated {
			t.Fatalf("%s: truncated %v, %v", name, truncated, err)
		}
		if !utf8.Valid(got) || len(got) < liveTaskLogLimit-4 || len(got) > liveTaskLogLimit || !strings.HasSuffix(body, string(got)) {
			t.Errorf("%s: %d байт, utf8 %v", name, len(got), utf8.Valid(got))
		}
	}
}
