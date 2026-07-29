package httpapi_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
)

// Auxiliares para montar tokens HS256 nos testes de autenticação.

func b64url(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

func hmacSHA256(msg, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(msg)
	return mac.Sum(nil)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
