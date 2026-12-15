package api

// Limites da assinatura (SPEC-003 FR-35, FR-48). Ficam no api porque o school-service
// valida o cadastro da escola com eles antes de publicar o SchoolCreated.
const (
	// MaxTeacherSeats é o máximo de vagas de professor de uma assinatura.
	MaxTeacherSeats = 5000
	// DefaultPlanCode é o plano quando o cadastro não informa um.
	DefaultPlanCode = "PADRAO"
)
