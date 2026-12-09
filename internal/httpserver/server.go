// Package httpserver registers routes and shared HTTP middleware.
package httpserver

import (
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

	return logRequests(log, mux)
}

func logRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		// Path only. Query strings on these routes carry WeChat signatures and OAuth codes.
		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration", time.Since(start).String(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
