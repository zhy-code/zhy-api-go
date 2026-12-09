// Package auth issues the replacement for Laravel Crypt tokens.
// The ciphertext is not compatible with APP_KEY. Clients sign in again.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

const tokenVersion = "v1"

// KindMini is a mini program login. KindWeCom is a WeCom userid.
const (
	KindMini  = "mini"
	KindWeCom = "wecom"
)

// Payload is the signed token body.
// Mini program tokens carry openid and unionid. session_key stays on WeChat's side
// and is not placed in the token the client stores.
type Payload struct {
	V       int    `json:"v"`
	Typ     string `json:"typ"`
	Sub     string `json:"sub"`
	UnionID string `json:"unionid,omitempty"`
}

// Issue returns v1.<payload>.<mac>. There is no expiry, same as the old Crypt token,
// which stayed valid until the key changed.
func Issue(secret string, payload Payload) (string, error) {
	if secret == "" {
		return "", errors.New("TOKEN_SECRET is empty")
	}
	payload.V = 1
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	body := base64.RawURLEncoding.EncodeToString(raw)
	mac := sign(secret, body)
	return tokenVersion + "." + body + "." + mac, nil
}

// Parse verifies a token issued by Issue.
func Parse(secret, token string) (Payload, error) {
	if secret == "" {
		return Payload{}, errors.New("TOKEN_SECRET is empty")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != tokenVersion {
		return Payload{}, errors.New("invalid token")
	}
	if !hmac.Equal([]byte(sign(secret, parts[1])), []byte(parts[2])) {
		return Payload{}, errors.New("invalid token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Payload{}, errors.New("invalid token")
	}
	var payload Payload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return Payload{}, errors.New("invalid token")
	}
	return payload, nil
}

func sign(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
