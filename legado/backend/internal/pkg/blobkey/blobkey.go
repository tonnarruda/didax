package blobkey

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Safe rejeita chave absoluta, vazia ou com "..". Devolve o caminho relativo limpo.
func Safe(key string) (string, error) {
	k := strings.TrimSpace(key)
	k = strings.ReplaceAll(k, "\\", "/")
	if k == "" {
		return "", lessonplan.Invalid("chave de blob inválida", lessonplan.FieldError{Field: "key", Reason: "invalid"})
	}
	if path.IsAbs(k) || filepath.IsAbs(k) {
		return "", lessonplan.Invalid("chave de blob inválida", lessonplan.FieldError{Field: "key", Reason: "absolute"})
	}
	for _, part := range strings.Split(k, "/") {
		if part == ".." {
			return "", lessonplan.Invalid("chave de blob inválida", lessonplan.FieldError{Field: "key", Reason: "path_escape"})
		}
	}
	cleaned := path.Clean(k)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", lessonplan.Invalid("chave de blob inválida", lessonplan.FieldError{Field: "key", Reason: "path_escape"})
	}
	if path.IsAbs(cleaned) {
		return "", lessonplan.Invalid("chave de blob inválida", lessonplan.FieldError{Field: "key", Reason: "absolute"})
	}
	return cleaned, nil
}
