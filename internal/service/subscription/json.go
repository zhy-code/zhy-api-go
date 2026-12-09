package subscription

import "encoding/json"

type detailJSON struct {
	ID                 int64  `json:"id"`
	IsShowWeather      int    `json:"isShowWeather"`
	IsShowLotterySuper int    `json:"isShowLotterySuper"`
	IsShowLotteryUnion int    `json:"isShowLotteryUnion"`
	IsShowGoldPrice    int    `json:"isShowGoldPrice"`
	IsShowNews         int    `json:"isShowNews"`
	CreatedAt          string `json:"createdAt"`
	Weather            module `json:"weather"`
	GoldPrice          module `json:"goldPrice"`
	LotterySuper       module `json:"lotterySuper"`
	LotteryUnion       module `json:"lotteryUnion"`
	News               module `json:"news"`
}

// module is a JSON array when the PHP code returned an empty list,
// and a JSON object when a subscription row or its defaults are shown.
type module struct {
	empty bool
	value any
}

func emptyModule() module { return module{empty: true} }

func objectModule(v any) module { return module{value: v} }

func (m module) MarshalJSON() ([]byte, error) {
	if m.empty {
		return []byte("[]"), nil
	}
	return json.Marshal(m.value)
}

type weatherJSON struct {
	AreaName string `json:"areaName"`
	AreaCode string `json:"areaCode"`
	NoticeAt string `json:"noticeAt"`
	IsOpen   int    `json:"isOpen"`
}

type goldJSON struct {
	Below    nullableString `json:"belowPrice"`
	Above    nullableString `json:"abovePrice"`
	NoticeAt string         `json:"noticeAt"`
	IsOpen   int            `json:"isOpen"`
}

type lotteryJSON struct {
	NoticeAt  string `json:"noticeAt"`
	IsOpen    int    `json:"isOpen"`
	CreatedAt string `json:"createdAt"`
}

type newsJSON struct {
	IsOpen int `json:"isOpen"`
}

// nullableString encodes SQL NULL as JSON null and a decimal as a JSON string.
// PHP's MySQL driver returns DECIMAL as a string, and json_encode keeps the quotes.
type nullableString struct {
	Valid bool
	Value string
}

func (n nullableString) MarshalJSON() ([]byte, error) {
	if !n.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(n.Value)
}
