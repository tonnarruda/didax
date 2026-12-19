package settings

import (
	"bytes"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// MaxAvatarBytes limita a foto de perfil. O navegador já reduz a imagem para
// 256×256 antes de enviar (~30 KB), então o teto só barra abuso.
const MaxAvatarBytes = 512 << 10 // 512 KiB

// Avatar é a foto de perfil de um usuário. Fica fora do documento do usuário
// para não pesar nas leituras do diretório nem no token de sessão.
type Avatar struct {
	UserID      string
	TenantID    string
	ContentType string
	Data        []byte
	UpdatedAt   time.Time
}

// CanSetAvatar indica quem pode ter foto. Aluno fica de fora: é menor de idade
// e a foto não é necessária para o uso (minimização, LGPD art. 14).
func CanSetAvatar(a lessonplan.Actor) bool {
	return a.Role == lessonplan.RoleProfessor || a.Role == lessonplan.RoleCoordinator ||
		a.Role == lessonplan.RoleAdmin || a.Role == lessonplan.RoleDirector
}

// NewAvatar valida a imagem pelo conteúdo, não pelo cabeçalho que o cliente
// declarou: só JPEG, PNG ou WebP, até MaxAvatarBytes.
func NewAvatar(userID, tenantID string, data []byte, now time.Time) (*Avatar, error) {
	if len(data) == 0 {
		return nil, lessonplan.Invalid("envie uma imagem", lessonplan.FieldError{Field: "avatar", Reason: "required"})
	}
	if len(data) > MaxAvatarBytes {
		return nil, lessonplan.Invalid("a imagem passa de 512 KB", lessonplan.FieldError{Field: "avatar", Reason: "too_large"})
	}
	ct := sniffImage(data)
	if ct == "" {
		return nil, lessonplan.Invalid("use uma imagem JPEG, PNG ou WebP", lessonplan.FieldError{Field: "avatar", Reason: "invalid_type"})
	}
	cp := make([]byte, len(data))
	copy(cp, data)
	return &Avatar{UserID: userID, TenantID: tenantID, ContentType: ct, Data: cp, UpdatedAt: now}, nil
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
