package httpserver

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLogRequests(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte(`{"code":0,"msg":"操作成功"}`))
		case "/biz":
			body, _ := io.ReadAll(r.Body)
			if string(body) != `{"a":1}` {
				t.Fatalf("handler body %q", body)
			}
			_, _ = w.Write([]byte(`{"code":40000,"msg":"请传入Code"}`))
		case "/boom":
			http.Error(w, "boom", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	})
	h := logRequests(log, next)

	t.Run("success is quiet", func(t *testing.T) {
		buf.Reset()
		req := httptest.NewRequest(http.MethodGet, "/ok", nil)
		h.ServeHTTP(httptest.NewRecorder(), req)
		if buf.Len() != 0 {
			t.Fatalf("log %s", buf.String())
		}
	})

	t.Run("business failure logs request and response", func(t *testing.T) {
		buf.Reset()
		req := httptest.NewRequest(http.MethodPost, "/biz?code=abc", strings.NewReader(`{"a":1}`))
		h.ServeHTTP(httptest.NewRecorder(), req)
		got := buf.String()
		for _, want := range []string{`path=/biz`, `query="code=abc"`, `body="{\"a\":1}"`, `response="{\"code\":40000,\"msg\":\"请传入Code\"}"`} {
			if !strings.Contains(got, want) {
				t.Fatalf("log %s missing %s", got, want)
			}
		}
	})

	t.Run("server error keeps the status line", func(t *testing.T) {
		buf.Reset()
		req := httptest.NewRequest(http.MethodGet, "/boom?code=abc", nil)
		h.ServeHTTP(httptest.NewRecorder(), req)
		got := buf.String()
		for _, want := range []string{"method=GET", "path=/boom", "status=500", "duration="} {
			if !strings.Contains(got, want) {
				t.Fatalf("log %s missing %s", got, want)
			}
		}
		if strings.Contains(got, "query=") || strings.Contains(got, "response=") {
			t.Fatalf("log %s", got)
		}
	})
}
