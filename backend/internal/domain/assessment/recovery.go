package assessment

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
)

// Recovery é a origem de uma atividade de recuperação gerada a partir do
// diagnóstico (F2-07): a foto do diagnóstico no momento da geração.
//
// O diagnóstico não é gravado (é recalculado a cada leitura, F2-02), então
// não há um ID para apontar; a foto guarda o que motivou a atividade e é o
// "resultado original" que a reavaliação (F2-09) compara com o depois, mesmo
// que notas sejam corrigidas ou os critérios da escola mudem.
type Recovery struct {
	ClassID string `json:"class_id"`
	Subject string `json:"subject"`
	// Period é o recorte do diagnóstico ("2026-4"; vazio é o ano letivo).
	Period     string             `json:"period"`
	SkillCodes []string           `json:"skill_codes"`
	Students   []RecoveryStudent  `json:"students"`
	Criteria   diagnosis.Criteria `json:"criteria"`
	// DiagnosedAt é quando o diagnóstico foi calculado.
	DiagnosedAt time.Time `json:"diagnosed_at"`
}

// RecoveryStudent é a situação de um aluno numa habilidade, no diagnóstico
// que originou a recuperação.
type RecoveryStudent struct {
	StudentID   string               `json:"student_id"`
	SkillCode   string               `json:"skill_code"`
	Status      diagnosis.Status     `json:"status"`
	Confidence  diagnosis.Confidence `json:"confidence"`
	Percent     float64              `json:"percent"`
	Questions   int                  `json:"questions"`
	Assessments int                  `json:"assessments"`
}

// Clone copia a foto, sem dividir as listas.
func (r *Recovery) Clone() *Recovery {
	if r == nil {
		return nil
	}
	out := *r
	out.SkillCodes = append([]string(nil), r.SkillCodes...)
	out.Students = append([]RecoveryStudent(nil), r.Students...)
	return &out
}

// IsRecovery diz se a atividade foi gerada a partir do diagnóstico.
func (a *Assessment) IsRecovery() bool { return a.Recovery != nil }
