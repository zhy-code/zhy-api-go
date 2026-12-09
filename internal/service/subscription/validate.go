package subscription

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

func decodeBody(body []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, failPresent("weather")
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return nil, failPresent("weather")
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil, failPresent("weather")
	}
	trimValue(obj)
	for _, field := range []string{"weather", "goldPrice", "lotterySuper", "lotteryUnion", "news"} {
		value, present := obj[field]
		if !present {
			return nil, failPresent(field)
		}
		if !isPHPArray(value) {
			return nil, failArray(field)
		}
	}
	return obj, nil
}

func validateShown(basic subscriptionBasic, fields map[string]any) error {
	if basic.IsShowWeather != 0 {
		if msg := validateWeather(fields["weather"]); msg != "" {
			return &Failure{Code: 429000, Msg: "天气订阅: " + msg}
		}
	}
	if basic.IsShowGoldPrice != 0 {
		if msg := validateGold(fields["goldPrice"]); msg != "" {
			return &Failure{Code: 429000, Msg: "金价订阅: " + msg}
		}
	}
	if basic.IsShowLotterySuper != 0 {
		if msg := validateLottery(fields["lotterySuper"]); msg != "" {
			return &Failure{Code: 429000, Msg: "大乐透订阅 :" + msg}
		}
	}
	if basic.IsShowLotteryUnion != 0 {
		if msg := validateLottery(fields["lotteryUnion"]); msg != "" {
			return &Failure{Code: 429000, Msg: "双色球订阅 :" + msg}
		}
	}
	if basic.IsShowNews != 0 {
		if msg := validateNews(fields["news"]); msg != "" {
			return &Failure{Code: 429000, Msg: "新闻订阅 :" + msg}
		}
	}
	return nil
}

// subscriptionBasic is the flag set validateShown needs. The repository type is used via a small local view
// to keep this file free of an import cycle with the caller's conversion.
type subscriptionBasic struct {
	IsShowWeather      int
	IsShowLotterySuper int
	IsShowLotteryUnion int
	IsShowGoldPrice    int
	IsShowNews         int
}

func validateWeather(raw any) string {
	data, ok := asMap(raw)
	if !ok {
		return "缺少是否订阅天气参数"
	}
	if _, ok := data["isOpen"]; !ok {
		return "缺少是否订阅天气参数"
	}
	if _, ok := data["noticeAt"]; !ok {
		return "缺少天气通知时间参数"
	}
	if _, ok := data["areaName"]; !ok {
		return "缺少城市参数"
	}
	if msg := validSwitch(data["isOpen"]); msg != "" {
		return "是否开启订阅天气" + msg
	}
	if isTruthy(data["isOpen"]) {
		if stringValue(data["areaName"]) == "" {
			return "请选择要订阅的省市区"
		}
		if stringValue(data["noticeAt"]) == "" {
			return "请选择天气要通知的时间"
		}
		if msg := validTime(stringValue(data["noticeAt"])); msg != "" {
			return "所选时间" + msg
		}
	}
	return ""
}

func validateGold(raw any) string {
	data, ok := asMap(raw)
	if !ok {
		return "缺少是否订阅参数"
	}
	if _, ok := data["isOpen"]; !ok {
		return "缺少是否订阅参数"
	}
	if _, ok := data["noticeAt"]; !ok {
		return "缺少通知时间参数"
	}
	if _, ok := data["belowPrice"]; !ok {
		return "缺少低于某价格参数"
	}
	if _, ok := data["abovePrice"]; !ok {
		return "缺少高于某价格参数"
	}
	if msg := validSwitch(data["isOpen"]); msg != "" {
		return "是否开启订阅" + msg
	}
	if isTruthy(data["isOpen"]) {
		if stringValue(data["noticeAt"]) == "" {
			return "请选择要通知的时间"
		}
		if msg := validTime(stringValue(data["noticeAt"])); msg != "" {
			return "所选时间" + msg
		}
		if msg := validNumeric(data["belowPrice"]); msg != "" {
			return "低于某价格" + msg
		}
		if msg := validNumeric(data["abovePrice"]); msg != "" {
			return "高于某价格" + msg
		}
	}
	return ""
}

func validateLottery(raw any) string {
	data, ok := asMap(raw)
	if !ok {
		return "缺少是否订阅参数"
	}
	if _, ok := data["isOpen"]; !ok {
		return "缺少是否订阅参数"
	}
	if _, ok := data["noticeAt"]; !ok {
		return "缺少通知时间参数"
	}
	if msg := validSwitch(data["isOpen"]); msg != "" {
		return "是否开启订阅" + msg
	}
	if isTruthy(data["isOpen"]) {
		if stringValue(data["noticeAt"]) == "" {
			return "请选择要通知的时间"
		}
		if msg := validTime(stringValue(data["noticeAt"])); msg != "" {
			return "所选时间" + msg
		}
	}
	return ""
}

func validateNews(raw any) string {
	data, ok := asMap(raw)
	if !ok {
		return "缺少是否订阅参数"
	}
	if _, ok := data["isOpen"]; !ok {
		return "缺少是否订阅参数"
	}
	if msg := validSwitch(data["isOpen"]); msg != "" {
		return "是否开启订阅" + msg
	}
	return ""
}

func failPresent(field string) error {
	return &Failure{Code: 429000, Msg: fieldLabel(field) + " 请传递参数"}
}

func failArray(field string) error {
	return &Failure{Code: 429000, Msg: fieldLabel(field) + " 参数格式错误"}
}

func fieldLabel(field string) string {
	switch field {
	case "weather":
		return "天气订阅: "
	case "goldPrice":
		return "金价订阅: "
	case "lotterySuper":
		return "大乐透订阅: "
	case "lotteryUnion":
		return "双色球订阅: "
	case "news":
		return "新闻订阅: "
	default:
		return field
	}
}

func isPHPArray(v any) bool {
	switch v.(type) {
	case map[string]any, []any:
		return true
	default:
		return false
	}
}

func asMap(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok
}

func validSwitch(v any) string {
	switch t := v.(type) {
	case bool:
		return ""
	case json.Number:
		if t.String() == "0" || t.String() == "1" {
			return ""
		}
	case string:
		if t == "0" || t == "1" || numericEqual(t, "0") || numericEqual(t, "1") {
			return ""
		}
	}
	return "不在范围内"
}

func validNumeric(v any) string {
	switch t := v.(type) {
	case json.Number:
		if _, err := t.Float64(); err == nil {
			return ""
		}
	case string:
		s := strings.TrimSpace(t)
		if s != "" {
			if _, err := strconv.ParseFloat(s, 64); err == nil {
				return ""
			}
		}
	}
	return "不是数字类型"
}

func validTime(value string) string {
	if !strings.Contains(value, ":") {
		return "格式异常"
	}
	parts := strings.Split(value, ":")
	hour, minute := "", ""
	if len(parts) > 0 {
		hour = parts[0]
	}
	if len(parts) > 1 {
		minute = parts[1]
	}
	hours := []string{"07", "08", "09", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22"}
	minutes := []string{"00", "10", "20", "30", "40", "50"}
	if !looseIn(hour, hours) || !looseIn(minute, minutes) {
		return "不在范围内"
	}
	return ""
}

func looseIn(value string, allowed []string) bool {
	for _, item := range allowed {
		if value == item || numericEqual(value, item) {
			return true
		}
	}
	return false
}

func numericEqual(a, b string) bool {
	af, aerr := strconv.ParseFloat(a, 64)
	bf, berr := strconv.ParseFloat(b, 64)
	if aerr != nil || berr != nil {
		return false
	}
	return af == bf
}

// isTruthy matches PHP truthiness for the values this API accepts.
// The string "0" is false. Any other non-empty string, including "0.0", is true.
func isTruthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case json.Number:
		f, err := t.Float64()
		return err == nil && f != 0
	case string:
		return t != "" && t != "0"
	default:
		return false
	}
}

func switchInt(v any) int {
	if isTruthy(v) {
		return 1
	}
	return 0
}

func trimValue(v any) {
	switch t := v.(type) {
	case map[string]any:
		for key, child := range t {
			if s, ok := child.(string); ok {
				t[key] = strings.TrimSpace(s)
				continue
			}
			trimValue(child)
		}
	case []any:
		for i, child := range t {
			if s, ok := child.(string); ok {
				t[i] = strings.TrimSpace(s)
				continue
			}
			trimValue(child)
		}
	}
}
