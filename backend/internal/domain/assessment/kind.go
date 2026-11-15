package assessment

import "github.com/tonnarruda/didax/backend/internal/domain/lessonplan"

// Kind diz para que serve a avaliação. Decide se a nota entra na média.
type Kind string

const (
	// KindExam é a prova; é o tipo dos registros anteriores ao campo.
	KindExam Kind = "prova"
	// KindAssignment é trabalho.
	KindAssignment Kind = "trabalho"
	// KindActivity é atividade avaliativa.
	KindActivity Kind = "atividade"
	// KindMock é simulado: treino, fora da média salvo escolha do professor.
	KindMock Kind = "simulado"
)

// Effective trata o tipo vazio (avaliações anteriores ao campo) como prova.
func (k Kind) Effective() Kind {
	if k == "" {
		return KindExam
	}
	return k
}

// Valid indica se o tipo é conhecido. Vazio é aceito (legado).
func (k Kind) Valid() bool {
	switch k.Effective() {
	case KindExam, KindAssignment, KindActivity, KindMock:
		return true
	}
	return false
}

// CountsByDefault é o padrão de "conta para a média" de cada tipo.
func (k Kind) CountsByDefault() bool {
	return k.Effective() != KindMock
}

// CountsTowardGrade diz se a nota desta avaliação entra na média do aluno:
// a escolha do professor, quando houver; senão, o padrão do tipo.
func (a *Assessment) CountsTowardGrade() bool {
	if a.CountsForGrade != nil {
		return *a.CountsForGrade
	}
	return a.Kind.CountsByDefault()
}

func invalidKind() error {
	return lessonplan.Invalid("tipo de avaliação inválido",
		lessonplan.FieldError{Field: "kind", Reason: "invalid"})
}
