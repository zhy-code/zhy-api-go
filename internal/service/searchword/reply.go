// Package searchword builds the character-lookup reply.
package searchword

import (
	"context"
	"fmt"

	"zhy-api/internal/repository/poetry"
	"zhy-api/internal/wechat/protocol"
)

// Dictionary is the poetry.words lookup.
type Dictionary interface {
	GetByName(ctx context.Context, name string) (poetry.Word, error)
}

// Reply answers a search-word callback. Text messages look up the exact Content.
// A missing row uses the PHP fallback sentence. Other message types keep the static refusal.
func Reply(ctx context.Context, dict Dictionary, msg protocol.Message) (string, error) {
	if msg.MsgType != "text" {
		return fmt.Sprintf("当前应用为查询汉字的服务, 不提供%s类型的处理方案", msg.MsgType), nil
	}
	if dict == nil {
		return "", fmt.Errorf("poetry dictionary is not configured")
	}
	word, err := dict.GetByName(ctx, msg.Content)
	if err != nil {
		return "", err
	}
	if !word.Found {
		return "无法查询到你所输入的汉字, 请换个字试试吧", nil
	}
	return formatWord(word), nil
}

// formatWord matches WechatMessageTrait::messageSearchWord.
// A zero number omits that line, because PHP treats 0 as false.
func formatWord(word poetry.Word) string {
	text := fmt.Sprintf("【%s】查询结果：\n", word.Name)
	if word.FengShiNumber != 0 {
		text += fmt.Sprintf("无图识字卡中序号：【%d】\n", word.FengShiNumber)
	}
	if word.HongEnNumber != 0 {
		text += fmt.Sprintf("洪恩识字的顺序：【%d】\n", word.HongEnNumber)
	}
	return text
}
