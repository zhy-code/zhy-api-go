// Package handler contains HTTP handlers.
package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"zhy-api/internal/repository/amap"
	"zhy-api/internal/service/oauth"
	"zhy-api/internal/service/searchword"
	usersub "zhy-api/internal/service/subscription"
	"zhy-api/internal/wechat/callback"
)

// Handler serves the routes in the first migration slice.
type Handler struct {
	Log          *slog.Logger
	Notice       callback.Account
	Search       callback.Account
	Subscription callback.Account
	Words        searchword.Dictionary
	Mini         oauth.MiniProgram
	Work         *oauth.WorkNotice
	TokenSecret  string
	Subs         *usersub.Service
	Areas        areaLister
	Now          func() time.Time
}

type areaLister interface {
	List(ctx context.Context) ([]amap.Row, error)
}

func (h Handler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// Health is a new probe. The PHP app has no equivalent route.
func (h Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeCallback(w http.ResponseWriter, result callback.Result) {
	if result.ContentType != "" {
		w.Header().Set("Content-Type", result.ContentType)
	}
	w.WriteHeader(result.Status)
	if len(result.Body) > 0 {
		_, _ = w.Write(result.Body)
	}
}

type messageBody struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

type successBody struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func writeMessage(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, http.StatusOK, messageBody{Code: code, Msg: msg})
}

func writeSuccess(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, successBody{Code: 0, Msg: "操作成功", Data: data})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	payload, err := json.Marshal(body)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}

// phpEmpty matches PHP empty() for a query string: missing, "", and "0".
func phpEmpty(value string) bool {
	return value == "" || value == "0"
}
