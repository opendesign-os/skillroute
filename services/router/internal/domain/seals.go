package domain

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Seal struct {
	key []byte
}

func NewSeal(secret string) Seal {
	return Seal{key: []byte(secret)}
}

func (s Seal) Sign(id, principal string) string {
	return id + "." + s.mac(id, principal)
}

func (s Seal) Open(handle, principal string) (string, time.Time, bool) {
	id, mac, ok := strings.Cut(handle, ".")
	if !ok || !hmac.Equal([]byte(mac), []byte(s.mac(id, principal))) {
		return "", time.Time{}, false
	}
	parsed, err := uuid.Parse(id)
	if err != nil || parsed.Version() != 7 {
		return "", time.Time{}, false
	}
	seconds, nanoseconds := parsed.Time().UnixTime()
	return id, time.Unix(seconds, nanoseconds), true
}

func (s Seal) mac(id, principal string) string {
	hash := hmac.New(sha256.New, s.key)
	hash.Write([]byte(id + "\n" + principal))
	return base64.RawURLEncoding.EncodeToString(hash.Sum(nil))
}
