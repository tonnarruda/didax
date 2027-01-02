package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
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
	Results     []PeriodResultRow
	// Observations são as observações pedagógicas (F2-05): dado pessoal,
	// mas não registro da vida escolar (não contam em HasHistory).
	Observations []*observation.Observation
	// Interventions são as intervenções de que o aluno participa (F2-08):
	// registro da vida escolar sob o código, não apagado na anonimização.
	Interventions []*intervention.Intervention
	// Writings conta as produções do Letramento; Readings são as leituras da
	// Fluência Leitora.
	Writings int
	Readings []*fluency.Session
	// Investigations são as investigações do Radar: registro escolar, sob o código.
	Investigations []*investigation.Investigation
}

// HasHistory diz se o aluno tem registro da vida escolar: correção, chamada,
// boletim, intervenção, investigação, produção de texto ou leitura. Com histórico, a exclusão vira
// anonimização.
func (f *StudentFootprint) HasHistory() bool {
	return len(f.Submissions) > 0 || len(f.Attendance) > 0 || len(f.Results) > 0 || len(f.Interventions) > 0 ||
		f.Writings > 0 || len(f.Readings) > 0 || len(f.Investigations) > 0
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
// arquivos (digitalizações) que o serviço ainda precisa apagar.
type ErasureReport struct {
	Classes      int `json:"classes"`
	Account      int `json:"account"`
	Sessions     int `json:"sessions"`
	Submissions  int `json:"submissions"`
	Results      int `json:"results"`
	AuditEntries int `json:"audit_entries"`
	Observations int `json:"observations"`
	// GuardianLinks são os vínculos com responsáveis (F4-02), apagados nas duas operações.
	GuardianLinks int `json:"guardian_links"`
	// SheetPages são folhas de resposta e páginas lidas do aluno (SPEC-021),
	// apagadas nas duas operações; as imagens entram em ScanFiles.
	SheetPages int `json:"sheet_pages"`
	// Writings e Readings são as produções do Letramento e as leituras da
	// Fluência anonimizadas.
	Writings int `json:"writings"`
	Readings int `json:"readings"`
	// Investigations são as investigações do aluno; as abertas são encerradas.
	Investigations int `json:"investigations"`
	// WritingFiles (fotos de manuscrito) e ReadingFiles (áudio) ficam em
	// armazenamentos próprios.
	WritingFiles []string `json:"-"`
	ReadingFiles []string `json:"-"`
	// ScanFiles são as chaves dos arquivos a apagar; FilesDeleted, quantos o serviço apagou.
	ScanFiles    []string `json:"-"`
	FilesDeleted int      `json:"files_deleted"`
}

// PrivacyStore lê e apaga os dados de um aluno numa operação (F4-03).
type PrivacyStore interface {
	StudentFootprint(ctx context.Context, tenantID, studentID string) (*StudentFootprint, error)
	// AnonymizeStudent troca o nome pelo código anônimo onde ele aparece
	// (turma, correções, boletim, histórico), apaga e-mail,
	// respostas, devolutivas e a conta, e mantém notas,
	// frequência e boletim. É idempotente.
	AnonymizeStudent(ctx context.Context, tenantID, studentID, name, alias string) (ErasureReport, error)
	// DeleteStudent tira o aluno das turmas e apaga a conta. Só para aluno
	// sem histórico: o serviço confere antes.
	DeleteStudent(ctx context.Context, tenantID, studentID string) (ErasureReport, error)
}
