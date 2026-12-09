package subscription

import (
	"testing"

	"zhy-api/internal/wechat/protocol"
)

func TestSubscribeWelcome(t *testing.T) {
	got := Reply(protocol.Message{MsgType: "event", Event: "subscribe"})
	if got != "欢迎关注`家里有只胖白白的订阅号~`" {
		t.Fatalf("got %q", got)
	}
}

func TestDataKeywordsAreSilent(t *testing.T) {
	for _, content := range []string{"1", "黄金价格", "2", "采集彩票", "3", "今日大乐透", "4", "今日双色球", "5", "今日上海天气"} {
		if got := Reply(protocol.Message{MsgType: "text", Content: content}); got != "" {
			t.Fatalf("%s got %q", content, got)
		}
	}
}

func TestOpenID(t *testing.T) {
	got := Reply(protocol.Message{MsgType: "text", Content: "6", FromUserName: "abc"})
	if got != "当前账户的 openid 是: abc\n" {
		t.Fatalf("got %q", got)
	}
}

func TestUnknownKeywordHelp(t *testing.T) {
	got := Reply(protocol.Message{MsgType: "text", Content: "你好"})
	if got == "" || got[:len("当前关键字无匹配")] != "当前关键字无匹配" {
		t.Fatalf("got %q", got)
	}
}
