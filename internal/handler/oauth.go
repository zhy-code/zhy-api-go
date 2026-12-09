package handler

import (
	"net/http"

	"zhy-api/internal/service/oauth"
)

// MiniProgram is GET /oauth/wechat/mini-program.
func (h Handler) MiniProgram(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	// PHP empty("0") is true, so the string zero is rejected before calling WeChat.
	if phpEmpty(code) {
		writeMessage(w, 40000, "请传入Code")
		return
	}
	status := h.Mini.Login(r.Context(), code)
	writeOAuth(h, w, status)
}

// WorkNotice is GET /oauth/wechat/work/notice-application.
func (h Handler) WorkNotice(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if phpEmpty(code) {
		writeMessage(w, 40000, "请传入Code")
		return
	}
	if h.Work == nil {
		writeMessage(w, 500000, "服务器错误")
		return
	}
	status := h.Work.Login(r.Context(), code)
	writeOAuth(h, w, status)
}

func writeOAuth(h Handler, w http.ResponseWriter, status oauth.Status) {
	if status.Err != nil {
		h.Log.Error("oauth", "err", status.Err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if status.Data == nil {
		writeMessage(w, status.Code, status.Msg)
		return
	}
	writeSuccess(w, status.Data)
}
