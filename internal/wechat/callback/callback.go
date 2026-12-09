// Package callback is the HTTP behavior shared by the WeChat server endpoints.
// Work apps are always encrypted. The subscription account follows EasyWeChat:
// plaintext replies stay plaintext, and safe mode is used only when
// signature and encrypt_type=aes are both present.
package callback

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"zhy-api/internal/wechat/crypto"
	"zhy-api/internal/wechat/protocol"
)

const maxBody = 1 << 20

// Account is one WeChat app's callback credentials.
type Account struct {
	AppID  string
	Token  string
	AESKey string
}

// Reply builds the text for a decrypted message. An empty string becomes "success".
type Reply func(protocol.Message) (string, error)

// Result is the HTTP response a callback should write.
type Result struct {
	Status      int
	ContentType string
	Body        []byte
}

// Work handles a WeCom callback. URL verification decrypts echostr.
// Other calls read an encrypted XML body and return an encrypted text reply.
func Work(r *http.Request, account Account, now time.Time, reply Reply) Result {
	return serve(r, account, now, reply, true)
}

// Official handles the subscription account callback.
func Official(r *http.Request, account Account, now time.Time, reply Reply) Result {
	return serve(r, account, now, reply, false)
}

func serve(r *http.Request, account Account, now time.Time, reply Reply, alwaysSafe bool) Result {
	query := r.URL.Query()
	echostr := query.Get("echostr")
	safe := alwaysSafe || (query.Get("signature") != "" && query.Get("encrypt_type") == "aes")

	if echostr != "" {
		if !alwaysSafe {
			if safe {
				if err := checkPlainSignature(account, query.Get("signature"), query.Get("timestamp"), query.Get("nonce")); err != nil {
					return fail()
				}
			}
			// EasyWeChat's official-account echo handler returns echostr unchanged.
			return raw(echostr)
		}
		plain, err := decrypt(account, echostr, query.Get("msg_signature"), query.Get("nonce"), query.Get("timestamp"))
		if err != nil {
			return fail()
		}
		return raw(plain)
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	if err != nil {
		return fail()
	}
	if len(bytesTrim(body)) == 0 {
		return xmlBody("success")
	}

	msg, err := protocol.Parse(body)
	if err != nil {
		return fail()
	}
	if safe && msg.Encrypt != "" {
		if !alwaysSafe {
			if err := checkPlainSignature(account, query.Get("signature"), query.Get("timestamp"), query.Get("nonce")); err != nil {
				return fail()
			}
		}
		plain, err := decrypt(account, msg.Encrypt, query.Get("msg_signature"), query.Get("nonce"), query.Get("timestamp"))
		if err != nil {
			return fail()
		}
		msg, err = protocol.Parse([]byte(plain))
		if err != nil {
			return fail()
		}
	}

	text, err := reply(msg)
	if err != nil {
		return fail()
	}
	inner := protocol.TextReplyXML(msg.FromUserName, msg.ToUserName, text, now)
	if !safe || inner == "success" {
		return xmlBody(inner)
	}
	c, err := crypto.New(account.AppID, account.Token, account.AESKey)
	if err != nil {
		return fail()
	}
	out, err := c.EncryptXML(inner, "", timestampOf(now))
	if err != nil {
		return fail()
	}
	return xmlBody(out)
}

func checkPlainSignature(account Account, signature, timestamp, nonce string) error {
	if account.Token == "" || crypto.Sign(account.Token, timestamp, nonce) != signature {
		return errors.New("invalid signature")
	}
	return nil
}

func decrypt(account Account, encoded, msgSignature, nonce, timestamp string) (string, error) {
	c, err := crypto.New(account.AppID, account.Token, account.AESKey)
	if err != nil {
		return "", err
	}
	return c.Decrypt(encoded, msgSignature, nonce, timestamp)
}

func raw(body string) Result {
	return Result{Status: http.StatusOK, ContentType: "text/html; charset=UTF-8", Body: []byte(body)}
}

func xmlBody(body string) Result {
	return Result{Status: http.StatusOK, ContentType: "application/xml", Body: []byte(body)}
}

func fail() Result {
	return Result{Status: http.StatusInternalServerError}
}

func timestampOf(now time.Time) string {
	return strconv.FormatInt(now.Unix(), 10)
}

func bytesTrim(b []byte) []byte {
	i := 0
	j := len(b)
	for i < j && (b[i] == ' ' || b[i] == '\n' || b[i] == '\r' || b[i] == '\t') {
		i++
	}
	for j > i && (b[j-1] == ' ' || b[j-1] == '\n' || b[j-1] == '\r' || b[j-1] == '\t') {
		j--
	}
	return b[i:j]
}
