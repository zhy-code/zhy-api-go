// Package crypto implements the WeChat message encryption used by EasyWeChat.
// AES-CBC, PKCS#7 to 32-byte blocks, and SHA1 signatures match Kernel\Encryptor.
package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Crypt verifies and decrypts one WeChat app or corp.
type Crypt struct {
	appID  string
	token  string
	aesKey []byte
}

// New decodes the 43-character EncodingAESKey the same way EasyWeChat does:
// base64_decode(aesKey + "=").
func New(appID, token, aesKey string) (*Crypt, error) {
	if appID == "" || token == "" || aesKey == "" {
		return nil, errors.New("wechat crypto config is incomplete")
	}
	key, err := base64.StdEncoding.DecodeString(aesKey + "=")
	if err != nil {
		return nil, fmt.Errorf("aes key: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("aes key length %d", len(key))
	}
	return &Crypt{appID: appID, token: token, aesKey: key}, nil
}

// Sign is SHA1 of the arguments sorted as strings. The result is lowercase hex.
func Sign(parts ...string) string {
	sorted := append([]string(nil), parts...)
	sort.Strings(sorted)
	sum := sha1.Sum([]byte(strings.Join(sorted, "")))
	return hex.EncodeToString(sum[:])
}

// Decrypt checks msg_signature and returns the inner plaintext.
// The trailing app id is compared after trim, matching the PHP encryptor.
func (c *Crypt) Decrypt(encoded, msgSignature, nonce, timestamp string) (string, error) {
	if Sign(c.token, timestamp, nonce, encoded) != msgSignature {
		return "", errors.New("invalid signature")
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("cipher: %w", err)
	}
	plain, err := c.cbc(raw, false)
	if err != nil {
		return "", err
	}
	plain = pkcs7Unpad(plain, 32)
	if len(plain) < 20 {
		return "", errors.New("plain text is too short")
	}
	msgLen := int(binary.BigEndian.Uint32(plain[16:20]))
	if msgLen < 0 || 20+msgLen > len(plain) {
		return "", errors.New("illegal message length")
	}
	msg := plain[20 : 20+msgLen]
	gotID := strings.TrimSpace(string(plain[20+msgLen:]))
	if gotID != c.appID {
		return "", errors.New("invalid app id")
	}
	return string(msg), nil
}

// EncryptXML encrypts plaintext and returns the outer reply XML.
// An empty nonce uses the first 10 bytes of the app id, matching EasyWeChat.
func (c *Crypt) EncryptXML(plain, nonce, timestamp string) (string, error) {
	if nonce == "" {
		nonce = c.appID
		if len(nonce) > 10 {
			nonce = nonce[:10]
		}
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	buf := make([]byte, 0, 20+len(plain)+len(c.appID))
	buf = append(buf, random...)
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(plain)))
	buf = append(buf, plain...)
	buf = append(buf, c.appID...)
	encrypted, err := c.cbc(pkcs7Pad(buf, 32), true)
	if err != nil {
		return "", err
	}
	encoded := base64.StdEncoding.EncodeToString(encrypted)
	return buildEncryptXML(encoded, Sign(c.token, timestamp, nonce, encoded), timestamp, nonce), nil
}

func (c *Crypt) cbc(in []byte, encrypt bool) ([]byte, error) {
	block, err := aes.NewCipher(c.aesKey)
	if err != nil {
		return nil, err
	}
	if len(in) == 0 || len(in)%aes.BlockSize != 0 {
		return nil, errors.New("cipher length is not a block multiple")
	}
	iv := c.aesKey[:aes.BlockSize]
	out := make([]byte, len(in))
	if encrypt {
		cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, in)
	} else {
		cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, in)
	}
	return out, nil
}

func pkcs7Pad(text []byte, blockSize int) []byte {
	padding := blockSize - (len(text) % blockSize)
	return append(text, bytes.Repeat([]byte{byte(padding)}, padding)...)
}

func pkcs7Unpad(text []byte, blockSize int) []byte {
	if len(text) == 0 {
		return text
	}
	pad := int(text[len(text)-1])
	if pad < 1 || pad > blockSize || pad > len(text) {
		pad = 0
	}
	return text[:len(text)-pad]
}

func buildEncryptXML(encrypt, signature, timestamp, nonce string) string {
	var b strings.Builder
	b.WriteString("<xml>")
	writeCDATA(&b, "Encrypt", encrypt)
	writeCDATA(&b, "MsgSignature", signature)
	b.WriteString("<TimeStamp>")
	b.WriteString(timestamp)
	b.WriteString("</TimeStamp>")
	writeCDATA(&b, "Nonce", nonce)
	b.WriteString("</xml>")
	return b.String()
}

func writeCDATA(b *strings.Builder, key, value string) {
	b.WriteByte('<')
	b.WriteString(key)
	b.WriteString("><![CDATA[")
	b.WriteString(value)
	b.WriteString("]]></")
	b.WriteString(key)
	b.WriteByte('>')
}
