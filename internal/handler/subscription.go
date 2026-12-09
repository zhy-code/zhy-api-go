package handler

import (
	"errors"
	"io"
	"net/http"

	"zhy-api/internal/auth"
	"zhy-api/internal/repository/amap"
	usersub "zhy-api/internal/service/subscription"
)

// AreaCascade is GET /api/weather/area-cascade.
func (h Handler) AreaCascade(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.qyUserID(w, r); !ok {
		return
	}
	if h.Areas == nil {
		h.Log.Error("amap database is not configured")
		writeMessage(w, 700001, "服务器异常，请联系网站管理员")
		return
	}
	rows, err := h.Areas.List(r.Context())
	if err != nil {
		h.Log.Error("area cascade", "err", err)
		writeMessage(w, 700001, "服务器异常，请联系网站管理员")
		return
	}
	writeSuccess(w, amap.Cascade(rows))
}

// SubscriptionDetail is GET /api/user-subscription/detail.
func (h Handler) SubscriptionDetail(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.qyUserID(w, r)
	if !ok {
		return
	}
	if h.Subs == nil {
		h.Log.Error("subscription database is not configured")
		writeMessage(w, 700001, "服务器异常，请联系网站管理员")
		return
	}
	detail, err := h.Subs.Detail(r.Context(), userID)
	if err != nil {
		h.writeSubError(w, err)
		return
	}
	if detail.Empty {
		writeSuccess(w, []any{})
		return
	}
	writeSuccess(w, detail.Body)
}

// SubscriptionSave is POST /api/user-subscription.
func (h Handler) SubscriptionSave(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.qyUserID(w, r)
	if !ok {
		return
	}
	if h.Subs == nil {
		h.Log.Error("subscription database is not configured")
		writeMessage(w, 700001, "服务器异常，请联系网站管理员")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeMessage(w, 700001, "服务器异常，请联系网站管理员")
		return
	}
	if err := h.Subs.Save(r.Context(), userID, body); err != nil {
		h.writeSubError(w, err)
		return
	}
	writeMessage(w, 0, "保存成功")
}

func (h Handler) qyUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	token := r.Header.Get("WechatToken")
	if phpEmpty(token) {
		writeMessage(w, 401000, "请求异常，请重新登录")
		return "", false
	}
	payload, err := auth.Parse(h.TokenSecret, token)
	if err != nil || payload.Typ != auth.KindWeCom || payload.Sub == "" {
		writeMessage(w, 401000, "请求异常，请重新登录")
		return "", false
	}
	return payload.Sub, true
}

func (h Handler) writeSubError(w http.ResponseWriter, err error) {
	var failure *usersub.Failure
	if errors.As(err, &failure) {
		writeMessage(w, failure.Code, failure.Msg)
		return
	}
	h.Log.Error("subscription", "err", err)
	writeMessage(w, 700001, "服务器异常，请联系网站管理员")
}
