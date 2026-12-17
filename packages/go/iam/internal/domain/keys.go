package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"hash/crc32"
	"strings"
)

const (
	SystemKey = "ak_sys_"
	TenantKey = "ak_tnt_"
	UserKey   = "ak_usr_"
	alphabet  = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	entropy   = 32
	checksum  = 6
)

func NewKey(prefix string) string {
	body := make([]byte, 0, entropy)
	buffer := make([]byte, entropy)
	for len(body) < entropy {
		_, _ = rand.Read(buffer)
		for _, value := range buffer {
			if value < 248 && len(body) < entropy {
				body = append(body, alphabet[value%62])
			}
		}
	}
	return prefix + string(body) + sum(prefix+string(body))
}

func KeyPrefix(text string) (string, bool) {
	for _, prefix := range []string{SystemKey, TenantKey, UserKey} {
		if rest, ok := strings.CutPrefix(text, prefix); ok && len(rest) == entropy+checksum && strings.Trim(rest, alphabet) == "" {
			return prefix, sum(text[:len(text)-checksum]) == text[len(text)-checksum:]
		}
	}
	return "", false
}

func Hash(text string) []byte {
	digest := sha256.Sum256([]byte(text))
	return digest[:]
}

func sum(text string) string {
	value := crc32.ChecksumIEEE([]byte(text))
	digits := make([]byte, checksum)
	for index := checksum - 1; index >= 0; index-- {
		digits[index] = alphabet[value%62]
		value /= 62
	}
	return string(digits)
}
