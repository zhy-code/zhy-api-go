package httpserver

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORS(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(log, Deps{})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "http://m.zhyan.vip")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://m.zhyan.vip" {
		t.Fatalf("allow origin %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}

	req = httptest.NewRequest(http.MethodOptions, "/oauth/wechat/work/notice-application", nil)
	req.Header.Set("Origin", "https://m.zhyan.vip")
	req.Header.Set("Access-Control-Request-Headers", "WechatToken")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "WechatToken") {
		t.Fatalf("headers %q", rec.Header().Get("Access-Control-Allow-Headers"))
	}

	req = httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "https://example.com")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("allow origin %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestRoutes(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(log, Deps{})

	tests := []struct {
		method string
		path   string
		status int
		body   string
	}{
		{http.MethodGet, "/health", http.StatusOK, `"status":"ok"`},
		{http.MethodGet, "/wechat/work/notice-message", http.StatusOK, "success"},
		{http.MethodPost, "/wechat/work/search-word", http.StatusOK, "success"},
		{http.MethodGet, "/wechat/subscription/server", http.StatusOK, "success"},
		{http.MethodGet, "/oauth/wechat/mini-program", http.StatusOK, `"code":40000`},
		{http.MethodGet, "/oauth/wechat/mini-program?code=0", http.StatusOK, `"code":40000`},
		{http.MethodGet, "/oauth/wechat/work/notice-application", http.StatusOK, `"code":40000`},
		{http.MethodPut, "/wechat/work/notice-message", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/oauth/wechat/mini-program", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/api/weather/area-cascade", http.StatusOK, `"code":401000`},
		{http.MethodGet, "/api/user-subscription/detail", http.StatusOK, `"code":401000`},
		{http.MethodPost, "/api/user-subscription", http.StatusOK, `"code":401000`},
		{http.MethodGet, "/admin/login", http.StatusNotFound, ""},
		{http.MethodGet, "/wechat/work/news-message", http.StatusNotFound, ""},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d, body %s", rec.Code, tt.status, rec.Body.String())
			}
			if tt.body != "" && !strings.Contains(rec.Body.String(), tt.body) {
				t.Fatalf("body %s does not contain %s", rec.Body.String(), tt.body)
			}
		})
	}
}
