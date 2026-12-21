package commercialplan

import (
	"errors"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func fieldsOf(err error) string {
	var e *lessonplan.Error
	if !errors.As(err, &e) {
		return ""
	}
	var out []string
	for _, f := range e.Fields {
		out = append(out, f.Field)
	}
	return strings.Join(out, ",")
}
