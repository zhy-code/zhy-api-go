// Package subscription builds text replies for the WeChat subscription account.
// Keywords that used to crawl gold prices, lottery draws, or weather return no text.
package subscription

import (
	"fmt"

	"zhy-api/internal/wechat/protocol"
)

// Reply returns the text for one subscription-account message.
func Reply(msg protocol.Message) string {
	switch msg.MsgType {
	case "event":
		if msg.Event == "subscribe" {
			return "欢迎关注`家里有只胖白白的订阅号~`"
		}
		return "目前暂无event类型的处理方案, 待后续开发~"
	case "text":
		return keyword(msg)
	case "location":
		return fmt.Sprintf("当前选择的位置是: %s,\n                         经度: %s, 纬度: %s", msg.Label, msg.LocationY, msg.LocationX)
	default:
		return fmt.Sprintf("目前暂无%s类型的处理方案, 待后续开发~", msg.MsgType)
	}
}

func keyword(msg protocol.Message) string {
	switch msg.Content {
	case "1", "黄金价格", "2", "采集彩票", "3", "今日大乐透", "4", "今日双色球", "5", "今日上海天气":
		return ""
	case "6", "openid":
		return fmt.Sprintf("当前账户的 openid 是: %s\n", msg.FromUserName)
	default:
		return "当前关键字无匹配，我猜你要做的是:\n" +
			"【1】黄金价格 \n" +
			"【2】采集彩票 \n" +
			"【3】今日大乐透 \n" +
			"【4】今日双色球 \n" +
			"【5】今日上海天气 \n" +
			"【6】获取当前用户的 openid \n" +
			"可输入【】内数字或「文本」查询 \n"
	}
}
