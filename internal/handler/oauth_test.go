package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"zhy-api/internal/auth"
	"zhy-api/internal/service/oauth"
)

func TestMiniProgramContract(t *testing.T) {
	var gotCode string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCode = r.URL.Query().Get("js_code")
		if r.URL.Query().Get("js_code") == "bad" {
			_, _ = w.Write([]byte(`{"errcode":40029,"errmsg":"invalid code"}`))
			return
		}
		_, _ = w.Write([]byte(`{"openid":"o1","session_key":"sk","unionid":"u1"}`))
	}))
	defer upstream.Close()

	h := Handler{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Mini: oauth.MiniProgram{
			AppID: "wx1", Secret: "sec", Token: "token-secret",
			HTTP: upstream.Client(), Endpoint: upstream.URL,
		},
	}

	t.Run("missing code", func(t *testing.T) {
		rec := call(h.MiniProgram, "/oauth/wechat/mini-program")
		assertMessage(t, rec, 40000, "请传入Code")
	})

	t.Run("success", func(t *testing.T) {
		rec := call(h.MiniProgram, "/oauth/wechat/mini-program?code=abc")
		if gotCode != "abc" {
			t.Fatalf("js_code %q", gotCode)
		}
		var body struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
			Data struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Code != 0 || body.Msg != "操作成功" {
			t.Fatalf("body %s", rec.Body.String())
		}
		payload, err := auth.Parse("token-secret", body.Data.Token)
		if err != nil {
			t.Fatal(err)
		}
		if payload.Typ != auth.KindMini || payload.Sub != "o1" || payload.UnionID != "u1" {
			t.Fatalf("%+v", payload)
		}
	})

	t.Run("wechat error", func(t *testing.T) {
		rec := call(h.MiniProgram, "/oauth/wechat/mini-program?code=bad")
		assertMessage(t, rec, 500000, "授权解析失败-session_key不存在: invalid code")
	})
}

func TestWorkNoticeContract(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "gettoken"):
			_, _ = w.Write([]byte(`{"access_token":"at","expires_in":7200}`))
		default:
			switch r.URL.Query().Get("code") {
			case "none":
				_, _ = w.Write([]byte(`{"errcode":40029,"errmsg":"invalid code"}`))
			case "member":
				_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok","userid":"zhangsan","user_ticket":"t"}`))
			default:
				_, _ = w.Write([]byte(`{"userid":"zhangsan","user_ticket":"t"}`))
			}
		}
	}))
	defer upstream.Close()

	h := Handler{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Work: &oauth.WorkNotice{
			CorpID: "ww1", Secret: "sec", Token: "token-secret",
			HTTP: upstream.Client(), TokenURL: upstream.URL + "/gettoken", UserURL: upstream.URL + "/user",
		},
	}
	rec := call(h.WorkNotice, "/oauth/wechat/work/notice-application?code=c1")
	var body struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(rec.Body.String())
	}
	payload, err := auth.Parse("token-secret", body.Data.Token)
	if err != nil {
		t.Fatal(err)
	}
	if payload.Typ != auth.KindWeCom || payload.Sub != "zhangsan" {
		t.Fatalf("%+v", payload)
	}

	rec = call(h.WorkNotice, "/oauth/wechat/work/notice-application?code=member")
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(rec.Body.String())
	}
	payload, err = auth.Parse("token-secret", body.Data.Token)
	if err != nil {
		t.Fatal(err)
	}
	if payload.Typ != auth.KindWeCom || payload.Sub != "zhangsan" {
		t.Fatalf("%+v", payload)
	}

	rec = call(h.WorkNotice, "/oauth/wechat/work/notice-application?code=none")
	assertMessage(t, rec, 500000, "企业微信授权失败（userId为空）,请关闭页面后重新点击链接")
}

func assertMessage(t *testing.T, rec *httptest.ResponseRecorder, code int, msg string) {
	t.Helper()
	var body struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data any    `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || body.Code != code || body.Msg != msg || body.Data != nil {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func call(fn http.HandlerFunc, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	fn(rec, req)
	return rec
}
