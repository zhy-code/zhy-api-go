// Package protocol parses WeChat callback XML and builds text replies
// in the field order EasyWeChat's XML builder emits.
package protocol

import (
	"encoding/xml"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Message is the decrypted or plaintext callback body.
type Message struct {
	ToUserName   string `xml:"ToUserName"`
	FromUserName string `xml:"FromUserName"`
	MsgType      string `xml:"MsgType"`
	Content      string `xml:"Content"`
	Event        string `xml:"Event"`
	EventKey     string `xml:"EventKey"`
	Label        string `xml:"Label"`
	LocationX    string `xml:"Location_X"`
	LocationY    string `xml:"Location_Y"`
	Encrypt      string `xml:"Encrypt"`
}

// Parse reads a WeChat XML document. CDATA and plain text nodes both work.
func Parse(body []byte) (Message, error) {
	var msg Message
	if err := xml.Unmarshal(body, &msg); err != nil {
		return Message{}, err
	}
	return msg, nil
}

// TextReplyXML is the inner reply document. Empty text becomes the literal
// "success" EasyWeChat returns when a handler has nothing to say.
func TextReplyXML(to, from, content string, now time.Time) string {
	if content == "" {
		return "success"
	}
	var b strings.Builder
	b.WriteString("<xml>")
	writeValue(&b, "MsgType", "text")
	writeValue(&b, "Content", content)
	writeValue(&b, "ToUserName", to)
	writeValue(&b, "FromUserName", from)
	b.WriteString("<CreateTime>")
	b.WriteString(strconv.FormatInt(now.Unix(), 10))
	b.WriteString("</CreateTime></xml>")
	return b.String()
}

func writeValue(b *strings.Builder, key, value string) {
	b.WriteByte('<')
	b.WriteString(key)
	b.WriteByte('>')
	if phpIsNumeric(value) {
		b.WriteString(value)
	} else {
		b.WriteString("<![CDATA[")
		b.WriteString(value)
		b.WriteString("]]>")
	}
	b.WriteString("</")
	b.WriteString(key)
	b.WriteByte('>')
}

// phpIsNumeric matches PHP is_numeric closely enough for reply XML.
// Numeric values are written without CDATA.
func phpIsNumeric(s string) bool {
	if s == "" {
		return false
	}
	t := strings.TrimSpace(s)
	if t == "" || strings.ContainsAny(t, "xX") {
		return false
	}
	for _, r := range t {
		if unicode.IsSpace(r) {
			return false
		}
	}
	_, err := strconv.ParseFloat(t, 64)
	return err == nil
}
