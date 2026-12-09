package protocol

import (
	"strings"
	"testing"
	"time"
)

func TestTextReplyFieldOrder(t *testing.T) {
	now := time.Unix(1700000000, 0)
	got := TextReplyXML("user", "corp", "你好", now)
	want := "<xml><MsgType><![CDATA[text]]></MsgType><Content><![CDATA[你好]]></Content><ToUserName><![CDATA[user]]></ToUserName><FromUserName><![CDATA[corp]]></FromUserName><CreateTime>1700000000</CreateTime></xml>"
	if got != want {
		t.Fatalf("got %s", got)
	}
}

func TestNumericContentSkipsCDATA(t *testing.T) {
	got := TextReplyXML("user", "corp", "123", time.Unix(1, 0))
	if !strings.Contains(got, "<Content>123</Content>") {
		t.Fatalf("got %s", got)
	}
}

func TestEmptyReplyIsSuccess(t *testing.T) {
	if got := TextReplyXML("a", "b", "", time.Unix(1, 0)); got != "success" {
		t.Fatalf("got %q", got)
	}
}

func TestParseCDATA(t *testing.T) {
	body := `<xml><ToUserName><![CDATA[corp]]></ToUserName><FromUserName><![CDATA[user]]></FromUserName><MsgType><![CDATA[text]]></MsgType><Content><![CDATA[明]]></Content></xml>`
	msg, err := Parse([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if msg.Content != "明" || msg.FromUserName != "user" || msg.ToUserName != "corp" {
		t.Fatalf("%+v", msg)
	}
}
