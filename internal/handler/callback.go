package handler

import (
	"net/http"

	"zhy-api/internal/service/notice"
	"zhy-api/internal/service/searchword"
	"zhy-api/internal/service/subscription"
	"zhy-api/internal/wechat/callback"
	"zhy-api/internal/wechat/protocol"
)

// NoticeMessage is GET/POST /wechat/work/notice-message.
func (h Handler) NoticeMessage(w http.ResponseWriter, r *http.Request) {
	result := callback.Work(r, h.Notice, h.now(), func(msg protocol.Message) (string, error) {
		return notice.Reply(msg), nil
	})
	writeCallback(w, result)
}

// SearchWord is GET/POST /wechat/work/search-word.
func (h Handler) SearchWord(w http.ResponseWriter, r *http.Request) {
	result := callback.Work(r, h.Search, h.now(), func(msg protocol.Message) (string, error) {
		return searchword.Reply(r.Context(), h.Words, msg)
	})
	writeCallback(w, result)
}

// SubscriptionServer is GET/POST /wechat/subscription/server.
func (h Handler) SubscriptionServer(w http.ResponseWriter, r *http.Request) {
	result := callback.Official(r, h.Subscription, h.now(), func(msg protocol.Message) (string, error) {
		return subscription.Reply(msg), nil
	})
	writeCallback(w, result)
}
