package notice

import (
	"testing"

	"zhy-api/internal/wechat/protocol"
)

func TestReplyEchoesText(t *testing.T) {
	got := Reply(protocol.Message{MsgType: "text", Content: "在吗"})
	if got != "在吗" {
		t.Fatalf("got %q", got)
	}
}

func TestReplySkipsCrawlClicks(t *testing.T) {
	got := Reply(protocol.Message{MsgType: "event", Event: "click", EventKey: "GOLD_PRICE"})
	if got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestReplyLocationKeepsPHPSpacing(t *testing.T) {
	got := Reply(protocol.Message{MsgType: "location", Label: "上海", LocationX: "31", LocationY: "121"})
	want := "当前选择的位置是: 上海,\n                         经度: 121, 纬度: 31"
	if got != want {
		t.Fatalf("got %q", got)
	}
}
