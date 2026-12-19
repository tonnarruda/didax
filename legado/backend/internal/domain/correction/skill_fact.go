package correction

import (
	"strconv"
	"strings"
	"time"
)

// SkillFact é o desempenho de um aluno numa habilidade BNCC, numa questão de
// uma avaliação (F2-01): um registro por aluno × avaliação × questão ×
// habilidade. É a matéria-prima do diagnóstico (F2-02), que soma os fatos de
// várias avaliações.
//
// O fato guarda só o que a correção determina. O que é da avaliação (período,
// disciplina, tipo, se conta para a nota) é lido da avaliação na consulta,
// porque a avaliação e o calendário do ano letivo podem mudar depois da
// correção; copiar aqui deixaria o fato desatualizado sem que nada avisasse.
type SkillFact struct {
	ID, TenantID string
	SubmissionID string
	AssessmentID string
	ClassID      string
	StudentID    string
	// QuestionID e ItemIndex identificam a questão (cópia feita na correção).
	QuestionID string
	ItemIndex  int
	SkillCode  string
	// Points é o que o aluno fez na questão; Max é o peso da questão.
	Points, Max float64
	// GradedAt é o momento da última gravação da correção concluída.
	GradedAt time.Time
}

// SkillFactID é o ID determinístico do fato: regravar a mesma correção
// substitui o fato em vez de duplicá-lo.
func SkillFactID(submissionID string, itemIndex int, code string) string {
	return submissionID + "|" + strconv.Itoa(itemIndex) + "|" + code
}

// SkillFacts devolve os fatos de uma correção. Só entra correção concluída
// com o detalhe por questão e a cópia das habilidades (HasItemDetail, F0-08),
// e só as habilidades confirmadas (SkillCodes; a sugestão da IA fica fora,
// F1-17). Questão sem habilidade não gera fato. Correção pendente, sem
// detalhe ou nula devolve nil: os fatos dela, se havia, devem ser apagados.
func SkillFacts(s *Submission) []SkillFact {
	if s == nil || s.Status != StatusGraded || !s.HasItemDetail() {
		return nil
	}
	var out []SkillFact
	for _, it := range s.ItemScores {
		seen := make(map[string]bool, len(it.SkillCodes))
		for _, raw := range it.SkillCodes {
			code := strings.TrimSpace(raw)
			if code == "" || seen[code] {
				continue
			}
			seen[code] = true
			out = append(out, SkillFact{
				ID: SkillFactID(s.ID, it.ItemIndex, code), TenantID: s.TenantID, SubmissionID: s.ID,
				AssessmentID: s.AssessmentID, ClassID: s.ClassID, StudentID: s.StudentID,
				QuestionID: it.QuestionID, ItemIndex: it.ItemIndex, SkillCode: code,
				Points: it.Points, Max: it.Max, GradedAt: s.UpdatedAt,
			})
		}
	}
	return out
}
