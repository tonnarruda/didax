package fluency

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

// SignUpload assina a URL de upload com tenant, sessão e expiração.
func SignUpload(secret, tenantID, sessionID string, exp time.Time) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = fmt.Fprintf(mac, "%s|%s|%d", tenantID, sessionID, exp.Unix())
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyUpload confere a assinatura e o TTL da URL de upload.
func VerifyUpload(secret, tenantID, sessionID, sig string, exp, now time.Time) bool {
	if secret == "" || sig == "" || now.After(exp) {
		return false
	}
	want := SignUpload(secret, tenantID, sessionID, exp)
	return hmac.Equal([]byte(want), []byte(sig))
}

// ParseUploadExp lê o unix da query da URL assinada.
func ParseUploadExp(raw string) (time.Time, error) {
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(n, 0).UTC(), nil
}
