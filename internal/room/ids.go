package room

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Crockford base32 без I, L, O, U — код комнаты не содержит неоднозначных символов.
const codeAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

const (
	codeLen          = 8
	maxNameRunes     = 24
	pidBytes         = 32
	launchBytes      = 6
	maxParticipants  = 8
	maxEvents        = 256
	commandCacheSize = 64
)

// NewCode возвращает 8-символьный код комнаты.
func NewCode() (string, error) {
	buf := make([]byte, codeLen)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate room code: %w", err)
	}
	out := make([]byte, codeLen)
	for i, b := range buf {
		out[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}
	return string(out), nil
}

// NewPID возвращает непредсказуемый идентификатор участника.
func NewPID() (string, error) {
	buf := make([]byte, pidBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate pid: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func newLaunchID() (string, error) {
	buf := make([]byte, launchBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate launch id: %w", err)
	}
	return "l-" + base64.RawURLEncoding.EncodeToString(buf), nil
}

// SanitizeName обрезает пробелы и управляющие символы, проверяет длину.
func SanitizeName(raw string) (string, error) {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, raw)
	clean = strings.TrimSpace(clean)
	if n := utf8.RuneCountInString(clean); n < 1 || n > maxNameRunes {
		return "", ErrInvalidName
	}
	return clean, nil
}
