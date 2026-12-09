package crypto

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func testKey(t *testing.T) string {
	t.Helper()
	encoded := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32))
	return strings.TrimRight(encoded, "=")
}

func TestRoundTrip(t *testing.T) {
	c, err := New("ww1234567890", "token", testKey(t))
	if err != nil {
		t.Fatal(err)
	}
	plain := "<xml><MsgType><![CDATA[text]]></MsgType></xml>"
	out, err := c.EncryptXML(plain, "nonce", "1700000000")
	if err != nil {
		t.Fatal(err)
	}
	msg, err := parseEncrypt(out)
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Decrypt(msg, Sign("token", "1700000000", "nonce", msg), "nonce", "1700000000")
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("plain = %s", got)
	}
}

func TestDecryptRejectsBadSignature(t *testing.T) {
	c, err := New("ww1234567890", "token", testKey(t))
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.EncryptXML("hi", "nonce", "1700000000")
	if err != nil {
		t.Fatal(err)
	}
	msg, err := parseEncrypt(out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Decrypt(msg, "deadbeef", "nonce", "1700000000"); err == nil {
		t.Fatal("expected error")
	}
}

func parseEncrypt(xml string) (string, error) {
	const open = "<Encrypt><![CDATA["
	start := strings.Index(xml, open)
	if start < 0 {
		return "", errNoEncrypt
	}
	rest := xml[start+len(open):]
	end := strings.Index(rest, "]]>")
	if end < 0 {
		return "", errNoEncrypt
	}
	return rest[:end], nil
}

var errNoEncrypt = errString("missing encrypt")

type errString string

func (e errString) Error() string { return string(e) }
