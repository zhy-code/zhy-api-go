package searchword

import (
	"context"
	"testing"

	"zhy-api/internal/repository/poetry"
	"zhy-api/internal/wechat/protocol"
)

type fakeDict struct {
	word poetry.Word
	err  error
}

func (f fakeDict) GetByName(context.Context, string) (poetry.Word, error) {
	return f.word, f.err
}

func TestReplyFoundWordOmitsZero(t *testing.T) {
	got, err := Reply(context.Background(), fakeDict{word: poetry.Word{
		Name: "明", FengShiNumber: 12, HongEnNumber: 0, Found: true,
	}}, protocol.Message{MsgType: "text", Content: "明"})
	if err != nil {
		t.Fatal(err)
	}
	want := "【明】查询结果：\n无图识字卡中序号：【12】\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestReplyMissingWord(t *testing.T) {
	got, err := Reply(context.Background(), fakeDict{}, protocol.Message{MsgType: "text", Content: "zzz"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "无法查询到你所输入的汉字, 请换个字试试吧" {
		t.Fatalf("got %q", got)
	}
}

func TestReplyOtherType(t *testing.T) {
	got, err := Reply(context.Background(), nil, protocol.Message{MsgType: "image"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "当前应用为查询汉字的服务, 不提供image类型的处理方案" {
		t.Fatalf("got %q", got)
	}
}
