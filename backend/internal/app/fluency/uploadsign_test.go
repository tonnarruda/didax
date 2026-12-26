package fluency

import (
	"testing"
	"time"
)

func TestSignUploadURLExpires(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	sig := SignUpload("secret", "sch_a", "sess_1", now.Add(10*time.Minute))
	if !VerifyUpload("secret", "sch_a", "sess_1", sig, now.Add(10*time.Minute), now) {
		t.Fatal("assinatura válida dentro do TTL")
	}
	if VerifyUpload("secret", "sch_a", "sess_1", sig, now.Add(10*time.Minute), now.Add(11*time.Minute)) {
		t.Fatal("URL expirada deve ser recusada")
	}
	if VerifyUpload("other", "sch_a", "sess_1", sig, now.Add(10*time.Minute), now) {
		t.Fatal("segredo diferente não confere")
	}
}
