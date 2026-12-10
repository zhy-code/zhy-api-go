// Package oauth exchanges a WeChat code for a newly signed token.
package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"zhy-api/internal/auth"
)

// Status is the JSON envelope outcome. Transport errors use Err and no envelope,
// matching an uncaught PHP exception.
type Status struct {
	Code int
	Msg  string
	Data map[string]string
	Err  error
}

// MiniProgram logs in with jscode2session.
type MiniProgram struct {
	AppID    string
	Secret   string
	Token    string
	HTTP     *http.Client
	Endpoint string
}

// Login implements GET /oauth/wechat/mini-program.
func (m MiniProgram) Login(ctx context.Context, code string) Status {
	if m.AppID == "" || m.Secret == "" {
		return Status{Err: fmt.Errorf("mini program config is incomplete")}
	}
	query := url.Values{}
	query.Set("appid", m.AppID)
	query.Set("secret", m.Secret)
	query.Set("js_code", code)
	query.Set("grant_type", "authorization_code")
	endpoint := m.Endpoint
	if endpoint == "" {
		endpoint = "https://api.weixin.qq.com/sns/jscode2session"
	}
	endpoint += "?" + query.Encode()
	body, err := getJSON(ctx, m.HTTP, endpoint)
	if err != nil {
		return Status{Err: err}
	}
	if len(body) == 0 {
		return Status{Code: 500000, Msg: "授权解析失败-无返回内容"}
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil || raw == nil {
		return Status{Code: 500000, Msg: "授权解析失败-json解析失败"}
	}
	if _, ok := raw["session_key"]; !ok {
		return Status{Code: 500000, Msg: "授权解析失败-session_key不存在: " + jsonString(raw["errmsg"])}
	}
	token, err := auth.Issue(m.Token, auth.Payload{
		Typ:     auth.KindMini,
		Sub:     jsonString(raw["openid"]),
		UnionID: jsonString(raw["unionid"]),
	})
	if err != nil {
		return Status{Code: 500000, Msg: "服务器错误"}
	}
	return Status{Msg: "操作成功", Data: map[string]string{"token": token}}
}

// WorkNotice logs in with the notice application's corp secret.
type WorkNotice struct {
	CorpID   string
	Secret   string
	Token    string
	HTTP     *http.Client
	TokenURL string
	UserURL  string

	mu    sync.Mutex
	cache string
	until time.Time
}

// Login implements GET /oauth/wechat/work/notice-application.
// After the code is exchanged, the current WeCom API is cgi-bin/auth/getuserinfo.
// A member id is userid. A non-member id is openid. The legacy UserId and OpenId keys are still accepted.
func (w *WorkNotice) Login(ctx context.Context, code string) Status {
	if w.CorpID == "" || w.Secret == "" {
		return Status{Err: fmt.Errorf("wecom config is incomplete")}
	}
	access, err := w.accessToken(ctx)
	if err != nil {
		return Status{Err: err}
	}
	if access == "" {
		return Status{Code: 500000, Msg: "企业微信授权失败（access_token为空）,请关闭页面后重新点击链接"}
	}
	query := url.Values{}
	query.Set("access_token", access)
	query.Set("code", code)
	endpoint := w.UserURL
	if endpoint == "" {
		endpoint = "https://qyapi.weixin.qq.com/cgi-bin/auth/getuserinfo"
	}
	endpoint += "?" + query.Encode()
	body, err := getJSON(ctx, w.HTTP, endpoint)
	if err != nil {
		return Status{Err: err}
	}
	id, err := weComUserID(body)
	if err != nil {
		return Status{Err: err}
	}
	if id == "" {
		return Status{Code: 500000, Msg: "企业微信授权失败（userId为空）,请关闭页面后重新点击链接"}
	}
	token, err := auth.Issue(w.Token, auth.Payload{Typ: auth.KindWeCom, Sub: id})
	if err != nil {
		return Status{Code: 500000, Msg: "服务器错误"}
	}
	return Status{Msg: "操作成功", Data: map[string]string{"token": token}}
}

func (w *WorkNotice) accessToken(ctx context.Context) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cache != "" && time.Now().Before(w.until) {
		return w.cache, nil
	}
	query := url.Values{}
	query.Set("corpid", w.CorpID)
	query.Set("corpsecret", w.Secret)
	endpoint := w.TokenURL
	if endpoint == "" {
		endpoint = "https://qyapi.weixin.qq.com/cgi-bin/gettoken"
	}
	endpoint += "?" + query.Encode()
	body, err := getJSON(ctx, w.HTTP, endpoint)
	if err != nil {
		return "", err
	}
	var token struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &token); err != nil {
		return "", err
	}
	if token.AccessToken == "" {
		return "", nil
	}
	ttl := time.Duration(token.ExpiresIn) * time.Second
	if ttl > 60*time.Second {
		ttl -= 60 * time.Second
	}
	w.cache = token.AccessToken
	w.until = time.Now().Add(ttl)
	return w.cache, nil
}

func getJSON(ctx context.Context, client *http.Client, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("wechat http %d", resp.StatusCode)
	}
	return body, nil
}

func weComUserID(body []byte) (string, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return "", err
	}
	for _, key := range []string{"userid", "UserId", "openid", "OpenId"} {
		if id := jsonString(raw[key]); id != "" {
			return id, nil
		}
	}
	return "", nil
}

func jsonString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return ""
	}
	return s
}
