// Package notice builds text replies for the WeCom notice application.
// Menu clicks that used to crawl gold prices or lottery draws return no text.
package notice

import (
	"fmt"

	"zhy-api/internal/wechat/protocol"
)

const (
	msgText     = "text"
	msgEvent    = "event"
	msgLocation = "location"
)

// Reply returns the text EasyWeChat would send for this message.
// An empty result is delivered as the literal body "success".
func Reply(msg protocol.Message) string {
	switch msg.MsgType {
	case msgText:
		return msg.Content
	case msgLocation:
		return fmt.Sprintf("当前选择的位置是: %s,\n                         经度: %s, 纬度: %s", msg.Label, msg.LocationY, msg.LocationX)
	case msgEvent:
		// Click keys GOLD_PRICE, LOTTERY_UNION, LOTTERY_SUPER, and UPDATE_LOTTERY_DATA
		// used to fetch or crawl. This slice does not. Other events also had an empty reply.
		return ""
	default:
		return fmt.Sprintf("目前暂无%s类型的处理方案, 待后续开发~", msg.MsgType)
	}
}
