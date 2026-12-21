package organization

import (
	"errors"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

func struct2() school.Address { return school.Address{CEP: "01310-100", UF: "sp"} }

func errFields(err error) string {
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
