package httpapi

import (
	"net/http"
	"regexp"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// planUUIDRE aceita UUID RFC 4122 (qualquer versão), o formato exigido em
// /lesson-plans/{id} e documentado no OpenAPI (format: uuid).
var planUUIDRE = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// planID extrai e valida o {id} do path. Fora do formato UUID ⇒ validation_failed.
func planID(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if !planUUIDRE.MatchString(id) {
		return "", lessonplan.Invalid("id do plano deve ser um UUID",
			lessonplan.FieldError{Field: "id", Reason: "invalid_uuid"})
	}
	return id, nil
}
