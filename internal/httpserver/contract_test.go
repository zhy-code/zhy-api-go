package httpserver

import (
	"bytes"
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"zhy-api/internal/config"
	"zhy-api/internal/repository/poetry"
	"zhy-api/internal/wechat/crypto"
	"zhy-api/internal/wechat/protocol"

	"context"
)

func TestWorkEchoStrAndTextReply(t *testing.T) {
	aesKey := testAESKey()
	cfg := config.Config{}
	cfg.Wechat.Work.CorpID = "ww1234567890"
	cfg.Wechat.Work.Notice.Token = "tok"
	cfg.Wechat.Work.Notice.AESKey = aesKey
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(log, Deps{Config: cfg})
	c, err := crypto.New(cfg.Wechat.Work.CorpID, "tok", aesKey)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("echostr", func(t *testing.T) {
		enc, err := c.EncryptXML("ping", "n1", "1700000000")
		if err != nil {
			t.Fatal(err)
		}
		cipherText := extractCDATA(t, enc, "Encrypt")
		q := url.Values{}
		q.Set("echostr", cipherText)
		q.Set("msg_signature", crypto.Sign("tok", "1700000000", "n1", cipherText))
		q.Set("timestamp", "1700000000")
		q.Set("nonce", "n1")
		req := httptest.NewRequest(http.MethodGet, "/wechat/work/notice-message?"+q.Encode(), nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Body.String() != "ping" {
			t.Fatalf("status %d body %q type %s", rec.Code, rec.Body.String(), rec.Header().Get("Content-Type"))
		}
		if rec.Header().Get("Content-Type") != "text/html; charset=UTF-8" {
			t.Fatalf("content type %s", rec.Header().Get("Content-Type"))
		}
	})

	t.Run("text echo", func(t *testing.T) {
		inner := `<xml><ToUserName><![CDATA[ww1234567890]]></ToUserName><FromUserName><![CDATA[user]]></FromUserName><MsgType><![CDATA[text]]></MsgType><Content><![CDATA[hi]]></Content></xml>`
		body, err := c.EncryptXML(inner, "n2", "1700000001")
		if err != nil {
			t.Fatal(err)
		}
		cipherText := extractCDATA(t, body, "Encrypt")
		q := "/wechat/work/notice-message?msg_signature=" + crypto.Sign("tok", "1700000001", "n2", cipherText) + "&timestamp=1700000001&nonce=n2"
		req := httptest.NewRequest(http.MethodPost, q, strings.NewReader(body))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/xml" {
			t.Fatalf("status %d type %s body %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
		}
		replyCipher := extractCDATA(t, rec.Body.String(), "Encrypt")
		sig := extractCDATA(t, rec.Body.String(), "MsgSignature")
		nonce := extractCDATA(t, rec.Body.String(), "Nonce")
		stamp := between(t, rec.Body.String(), "<TimeStamp>", "</TimeStamp>")
		plain, err := c.Decrypt(replyCipher, sig, nonce, stamp)
		if err != nil {
			t.Fatal(err)
		}
		msg, err := protocol.Parse([]byte(plain))
		if err != nil {
			t.Fatal(err)
		}
		if msg.Content != "hi" || msg.ToUserName != "user" || msg.FromUserName != "ww1234567890" {
			t.Fatalf("%+v", msg)
		}
	})

	t.Run("bad signature", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/wechat/work/notice-message?echostr=aaaa&msg_signature=bad&timestamp=1&nonce=n", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status %d", rec.Code)
		}
	})
}

func TestSearchWordReply(t *testing.T) {
	aesKey := testAESKey()
	cfg := config.Config{}
	cfg.Wechat.Work.CorpID = "ww1234567890"
	cfg.Wechat.Work.SearchWord.Token = "tok"
	cfg.Wechat.Work.SearchWord.AESKey = aesKey
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(log, Deps{Config: cfg, Words: fakeWords{poetry.Word{Name: "明", FengShiNumber: 3, HongEnNumber: 4, Found: true}}})
	c, err := crypto.New(cfg.Wechat.Work.CorpID, "tok", aesKey)
	if err != nil {
		t.Fatal(err)
	}
	inner := `<xml><ToUserName><![CDATA[corp]]></ToUserName><FromUserName><![CDATA[user]]></FromUserName><MsgType><![CDATA[text]]></MsgType><Content><![CDATA[明]]></Content></xml>`
	body, err := c.EncryptXML(inner, "n", "1700000000")
	if err != nil {
		t.Fatal(err)
	}
	cipherText := extractCDATA(t, body, "Encrypt")
	q := "/wechat/work/search-word?msg_signature=" + crypto.Sign("tok", "1700000000", "n", cipherText) + "&timestamp=1700000000&nonce=n"
	req := httptest.NewRequest(http.MethodPost, q, strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	replyCipher := extractCDATA(t, rec.Body.String(), "Encrypt")
	plain, err := c.Decrypt(replyCipher, extractCDATA(t, rec.Body.String(), "MsgSignature"), extractCDATA(t, rec.Body.String(), "Nonce"), between(t, rec.Body.String(), "<TimeStamp>", "</TimeStamp>"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plain, "无图识字卡中序号：【3】") || !strings.Contains(plain, "洪恩识字的顺序：【4】") {
		t.Fatalf("plain %s", plain)
	}
}

func TestSubscriptionPlaintext(t *testing.T) {
	cfg := config.Config{}
	cfg.Wechat.Subscription.AppID = "wx123"
	cfg.Wechat.Subscription.Token = "tok"
	cfg.Wechat.Subscription.AESKey = testAESKey()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(log, Deps{Config: cfg})

	t.Run("echostr raw", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/wechat/subscription/server?echostr=ping", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Body.String() != "ping" || rec.Code != http.StatusOK {
			t.Fatalf("status %d body %q", rec.Code, rec.Body.String())
		}
	})

	t.Run("help text", func(t *testing.T) {
		body := `<xml><ToUserName><![CDATA[gh]]></ToUserName><FromUserName><![CDATA[openid]]></FromUserName><MsgType><![CDATA[text]]></MsgType><Content><![CDATA[你好]]></Content></xml>`
		req := httptest.NewRequest(http.MethodPost, "/wechat/subscription/server", strings.NewReader(body))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "当前关键字无匹配") {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "<Encrypt>") {
			t.Fatal("plaintext mode was encrypted")
		}
	})

	t.Run("keyword 1 is silent", func(t *testing.T) {
		body := `<xml><ToUserName><![CDATA[gh]]></ToUserName><FromUserName><![CDATA[openid]]></FromUserName><MsgType><![CDATA[text]]></MsgType><Content><![CDATA[1]]></Content></xml>`
		req := httptest.NewRequest(http.MethodPost, "/wechat/subscription/server", strings.NewReader(body))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Body.String() != "success" {
			t.Fatalf("body %q", rec.Body.String())
		}
	})
}

type fakeWords struct {
	word poetry.Word
}

func (f fakeWords) GetByName(context.Context, string) (poetry.Word, error) {
	return f.word, nil
}

func testAESKey() string {
	return strings.TrimRight(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)), "=")
}

func extractCDATA(t *testing.T, xml, key string) string {
	t.Helper()
	return between(t, xml, "<"+key+"><![CDATA[", "]]></"+key+">")
}

func between(t *testing.T, s, start, end string) string {
	t.Helper()
	i := strings.Index(s, start)
	if i < 0 {
		t.Fatalf("missing %s in %s", start, s)
	}
	rest := s[i+len(start):]
	j := strings.Index(rest, end)
	if j < 0 {
		t.Fatalf("missing %s in %s", end, s)
	}
	return rest[:j]
}
