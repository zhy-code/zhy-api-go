package oauth

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"zhy-api/internal/auth"
)

func TestWorkNoticeUsesAuthGetUserInfo(t *testing.T) {
	var paths []string
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		body := `{"errcode":40029,"errmsg":"invalid code"}`
		if strings.Contains(r.URL.Path, "gettoken") {
			body = `{"access_token":"at","expires_in":7200}`
		}
		if strings.Contains(r.URL.Path, "getuserinfo") {
			body = `{"errcode":0,"errmsg":"ok","userid":"zhangsan","user_ticket":"t"}`
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
		}, nil
	})}
	work := &WorkNotice{CorpID: "ww1", Secret: "sec", Token: "token-secret", HTTP: client}
	status := work.Login(context.Background(), "code-1")
	if status.Err != nil || status.Data["token"] == "" {
		t.Fatalf("%+v", status)
	}
	payload, err := auth.Parse("token-secret", status.Data["token"])
	if err != nil {
		t.Fatal(err)
	}
	if payload.Sub != "zhangsan" {
		t.Fatalf("sub %q", payload.Sub)
	}
	if len(paths) != 2 || paths[0] != "/cgi-bin/gettoken" || paths[1] != "/cgi-bin/auth/getuserinfo" {
		t.Fatalf("paths %v", paths)
	}
}

func TestWeComUserID(t *testing.T) {
	id, err := weComUserID([]byte(`{"errcode":0,"errmsg":"ok","openid":"o1"}`))
	if err != nil || id != "o1" {
		t.Fatalf("id %q err %v", id, err)
	}
	id, err = weComUserID([]byte(`{"UserId":"legacy","OpenId":"legacy-open"}`))
	if err != nil || id != "" {
		t.Fatalf("id %q err %v", id, err)
	}
	id, err = weComUserID([]byte(`{"errcode":40029,"errmsg":"invalid code"}`))
	if err != nil || id != "" {
		t.Fatalf("id %q err %v", id, err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
