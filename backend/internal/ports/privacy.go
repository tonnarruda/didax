package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
)

// StudentFootprint é tudo o que o Didax guarda de um aluno numa escola
// (F4-03): a base da exportação e da decisão entre anonimizar e excluir.
type StudentFootprint struct {
	StudentID string
	// Name e Email vêm da lista da turma (ou da conta, se não houver turma).
	Name, Email string
	Classes     []*classroom.Class
	Account     *identity.User
	Submissions []*correction.Submission
	Attendance  []AttendanceMark
	// LegacyReadings são leituras da Fluência antiga (removida), lidas só para a
	// LGPD enquanto a coleção existir: exportar e anonimizar.
	LegacyReadings []LegacyReading
	Results        []PeriodResultRow
	// Observations são as observações pedagógicas (F2-05): dado pessoal,
	// mas não registro da vida escolar (não contam em HasHistory).
	Observations []*observation.Observation
	// Interventions são as intervenções de que o aluno participa (F2-08):
	// registro da vida escolar sob o código, não apagado na anonimização.
	Interventions []*intervention.Intervention
	// LiteracyWorks conta redações, leituras e intervenções do Letramento.
	LiteracyWorks int
}

// HasHistory diz se o aluno tem registro da vida escolar: correção, chamada,
// leitura gravada, boletim, intervenção ou trabalho no Letramento. Com histórico, a exclusão vira
// anonimização.
func (f *StudentFootprint) HasHistory() bool {
	return len(f.Submissions) > 0 || len(f.Attendance) > 0 || len(f.LegacyReadings) > 0 || len(f.Results) > 0 || len(f.Interventions) > 0 || f.LiteracyWorks > 0
}

// LegacyReading é uma leitura gravada na Fluência antiga (coleção
// fluency_attempts), só o que a exportação LGPD precisa.
type LegacyReading struct {
	TaskID, ClassID, Transcript, LevelLabel, Feedback, AudioKey string
	Score                                                       *float64
	CreatedAt                                                   time.Time
}

// AttendanceMark é a presença do aluno numa chamada.
type AttendanceMark struct {
	ClassID, Subject, Date string
	Present                bool
}

// PeriodResultRow é uma foto do boletim do aluno (uma disciplina num período).
type PeriodResultRow struct {
	ClassID, Subject, PeriodID string
	Average, Attendance        *float64
	Present, Sessions, Version int
}

// ErasureReport conta o que a anonimização ou a exclusão alterou, e traz os
// arquivos (digitalizações e áudios) que o serviço ainda precisa apagar.
type ErasureReport struct {
	Classes        int `json:"classes"`
	Account        int `json:"account"`
	Sessions       int `json:"sessions"`
	Submissions    int `json:"submissions"`
	LegacyReadings int `json:"fluency"` // leituras da Fluência antiga anonimizadas
	Results        int `json:"results"`
	Writings       int `json:"writings"` // redações do Letramento
	Readings       int `json:"readings"` // leituras do Letramento
	AuditEntries   int `json:"audit_entries"`
	Observations   int `json:"observations"`
	// GuardianLinks são os vínculos com responsáveis (F4-02), apagados nas duas operações.
	GuardianLinks int `json:"guardian_links"`
	// SheetPages são folhas de resposta e páginas lidas do aluno (SPEC-021),
	// apagadas nas duas operações; as imagens entram em ScanFiles.
	SheetPages int `json:"sheet_pages"`
	// ScanFiles e AudioFiles são as chaves dos arquivos a apagar (estão em
	// armazenamentos diferentes); FilesDeleted, quantos o serviço apagou.
	ScanFiles         []string `json:"-"`
	AudioFiles        []string `json:"-"`
	HandwritingFiles  []string `json:"-"` // fotos das redações do Letramento
	ReadingAudioFiles []string `json:"-"` // áudios da Fluência Leitora, com os das versões
	FilesDeleted      int      `json:"files_deleted"`
	// FilesFailed são os que não puderam ser apagados agora: ficam para a purga.
	FilesFailed int `json:"files_failed"`
}

// PrivacyStore lê e apaga os dados de um aluno numa operação (F4-03).
type PrivacyStore interface {
	StudentFootprint(ctx context.Context, tenantID, studentID string) (*StudentFootprint, error)
	// AnonymizeStudent troca o nome pelo código anônimo onde ele aparece
	// (turma, correções, fluência, boletim, histórico), apaga e-mail,
	// respostas, devolutivas, transcrições, textos do Letramento e a conta, e mantém notas,
	// frequência e boletim. É idempotente.
	AnonymizeStudent(ctx context.Context, tenantID, studentID, name, alias string) (ErasureReport, error)
	// DeleteStudent tira o aluno das turmas e apaga a conta. Só para aluno
	// sem histórico: o serviço confere antes.
	DeleteStudent(ctx context.Context, tenantID, studentID string) (ErasureReport, error)
}
