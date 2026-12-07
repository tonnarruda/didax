package quiz

import (
	"bytes"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// MaxImageBytes limita a imagem de uma pergunta (QZ-04). Fica no Mongo, não no
// disco: o disco do Render é apagado a cada deploy.
const MaxImageBytes = 1 << 20 // 1 MiB

// Image é a imagem de uma pergunta.
type Image struct {
	ID          string
	TenantID    string
	OwnerID     string
	ContentType string
	Data        []byte
	CreatedAt   time.Time
}

// NewImage valida a imagem pelo conteúdo, não pelo cabeçalho do cliente: só
// JPEG, PNG ou WebP, até MaxImageBytes.
func NewImage(id, tenantID, ownerID string, data []byte, now time.Time) (*Image, error) {
	if len(data) == 0 {
		return nil, lessonplan.Invalid("envie uma imagem", lessonplan.FieldError{Field: "image", Reason: "required"})
	}
	if len(data) > MaxImageBytes {
		return nil, lessonplan.Invalid("a imagem passa de 1 MB", lessonplan.FieldError{Field: "image", Reason: "too_large"})
	}
	ct := sniffImage(data)
	if ct == "" {
		return nil, lessonplan.Invalid("use uma imagem JPEG, PNG ou WebP", lessonplan.FieldError{Field: "image", Reason: "invalid_type"})
	}
	cp := make([]byte, len(data))
	copy(cp, data)
	return &Image{ID: id, TenantID: tenantID, OwnerID: ownerID, ContentType: ct, Data: cp, CreatedAt: now}, nil
}

func sniffImage(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case len(b) >= 12 && bytes.Equal(b[0:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp"
	}
	return ""
}
