// Package httpserver registers routes and shared HTTP middleware.
package httpserver

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"zhy-api/internal/config"
	"zhy-api/internal/handler"
	"zhy-api/internal/repository/amap"
	"zhy-api/internal/service/oauth"
	"zhy-api/internal/service/searchword"
	usersub "zhy-api/internal/service/subscription"
	"zhy-api/internal/wechat/callback"
)

// Deps are the collaborators the first slice needs.
type Deps struct {
	Config config.Config
	Words  searchword.Dictionary
	Subs   *usersub.Service
	Areas  amap.Lister
	HTTP   *http.Client
}

// New returns the application handler.
// Routes match the PHP paths for the first slice. Other PHP routes, including admin, are not registered.
func New(log *slog.Logger, deps Deps) http.Handler {
	client := deps.HTTP
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	cfg := deps.Config
	h := handler.Handler{
		Log: log,
		Notice: callback.Account{
			AppID:  cfg.Wechat.Work.CorpID,
			Token:  cfg.Wechat.Work.Notice.Token,
			AESKey: cfg.Wechat.Work.Notice.AESKey,
		},
		Search: callback.Account{
			AppID:  cfg.Wechat.Work.CorpID,
			Token:  cfg.Wechat.Work.SearchWord.Token,
			AESKey: cfg.Wechat.Work.SearchWord.AESKey,
		},
		Subscription: callback.Account{
			AppID:  cfg.Wechat.Subscription.AppID,
			Token:  cfg.Wechat.Subscription.Token,
			AESKey: cfg.Wechat.Subscription.AESKey,
		},
		Words:       deps.Words,
		Subs:        deps.Subs,
		Areas:       deps.Areas,
		TokenSecret: cfg.TokenSecret,
		Mini: oauth.MiniProgram{
			AppID:  cfg.Wechat.MiniProgram.AppID,
			Secret: cfg.Wechat.MiniProgram.Secret,
			Token:  cfg.TokenSecret,
			HTTP:   client,
		},
		Work: &oauth.WorkNotice{
			CorpID: cfg.Wechat.Work.CorpID,
			Secret: cfg.Wechat.Work.Notice.Secret,
			Token:  cfg.TokenSecret,
			HTTP:   client,
		},
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", h.Health)

	mux.HandleFunc("GET /wechat/work/notice-message", h.NoticeMessage)
	mux.HandleFunc("POST /wechat/work/notice-message", h.NoticeMessage)
	mux.HandleFunc("GET /wechat/work/search-word", h.SearchWord)
	mux.HandleFunc("POST /wechat/work/search-word", h.SearchWord)
	mux.HandleFunc("GET /wechat/subscription/server", h.SubscriptionServer)
	mux.HandleFunc("POST /wechat/subscription/server", h.SubscriptionServer)

	mux.HandleFunc("GET /oauth/wechat/mini-program", h.MiniProgram)
	mux.HandleFunc("GET /oauth/wechat/work/notice-application", h.WorkNotice)

	mux.HandleFunc("GET /api/weather/area-cascade", h.AreaCascade)
	mux.HandleFunc("GET /api/user-subscription/detail", h.SubscriptionDetail)
	mux.HandleFunc("POST /api/user-subscription", h.SubscriptionSave)

	return allowCORS(logRequests(log, mux))
}

func allowCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if originAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, WechatToken")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions && originAllowed(origin) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func originAllowed(origin string) bool {
	switch origin {
	case "http://m.zhyan.vip", "https://m.zhyan.vip":
		return true
	default:
		return false
	}
}

func logRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqBody, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		r.Body = io.NopCloser(bytes.NewReader(reqBody))
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		if sw.status != http.StatusOK {
			log.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.status,
				"duration", time.Since(start).String(),
			)
			return
		}
		code, ok := responseCode(sw.body)
		if !ok || code == 0 {
			return
		}
		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"query", r.URL.RawQuery,
			"body", string(reqBody),
			"response", string(sw.body),
		)
	})
}

func responseCode(body []byte) (int, bool) {
	var payload struct {
		Code *int `json:"code"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.Code == nil {
		return 0, false
	}
	return *payload.Code, true
}

type statusWriter struct {
	http.ResponseWriter
	status int
	body   []byte
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(p []byte) (int, error) {
	w.body = append(w.body, p...)
	return w.ResponseWriter.Write(p)
}
