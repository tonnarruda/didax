// Package api é a interface pública do curriculum-service (SPEC-001 §5.5, RF-CU-06).
//
// É o único pacote do serviço que outros serviços podem importar (AR-01). Só usa a
// biblioteca padrão e shared/ (AR-04): os tipos daqui são próprios, nunca os do
// domínio interno. Hoje a implementação roda no mesmo processo; trocar por HTTP
// ou gRPC não muda este contrato.
package api

import "context"

// MaxBatchIDs é o maior lote aceito por GetSubjectsByIDs e GetGradeLevelsByIDs.
const MaxBatchIDs = 500

// GradeLevel é uma série do catálogo.
type GradeLevel struct {
	ID             string
	Code           string
	Name           string
	EducationStage string // EI, EF1, EF2 ou EM
	AgeGroup       string // só EI: 01, 02 ou 03
	SortOrder      int
	IsActive       bool
}

// Subject é uma disciplina padrão.
type Subject struct {
	ID       string
	Code     string
	Name     string
	IsActive bool
}

// GradeSubject é uma disciplina ativa da matriz de uma série.
type GradeSubject struct {
	Subject
	IsMandatory          bool
	WeeklyLessonsDefault int
}

// BnccSkill é uma habilidade da BNCC.
type BnccSkill struct {
	ID            string
	Code          string
	Stage         string // EI, EF ou EM
	BnccComponent string
	AgeGroup      string // só EI
	Description   string
}

// InvalidReason explica por que uma disciplina não pode ser usada na série.
type InvalidReason string

// Motivos, do mais grave para o menos grave: cada ID recebe só o primeiro que se aplica.
const (
	ReasonNotFound    InvalidReason = "NOT_FOUND"
	ReasonInactive    InvalidReason = "INACTIVE"
	ReasonNotInMatrix InvalidReason = "NOT_IN_MATRIX"
)

// InvalidSubject é uma disciplina recusada.
type InvalidSubject struct {
	SubjectID string
	Reason    InvalidReason
}

// Validation é o resultado de ValidateGradeAndSubjects.
type Validation struct {
	Valid   bool
	Invalid []InvalidSubject // na ordem em que os IDs vieram, sem repetição
}

// CurriculumClient é o que outros serviços podem pedir ao catálogo.
//
// Erros seguem shared/errs: série inexistente ou inativa é errs.NotFound nas
// consultas e errs.Invalid na validação; ID mal formado é errs.Invalid.
type CurriculumClient interface {
	// GetActiveGradeLevelByID devolve a série se existir e estiver ativa.
	GetActiveGradeLevelByID(ctx context.Context, gradeLevelID string) (GradeLevel, error)
	// ListSubjectsByGradeLevel devolve as disciplinas ativas da matriz ativa da série, por nome.
	ListSubjectsByGradeLevel(ctx context.Context, gradeLevelID string) ([]GradeSubject, error)
	// ValidateGradeAndSubjects diz se todas as disciplinas podem ser usadas na série.
	// Série inexistente ou inativa é errs.Invalid (o consumidor responde 422, DO-03).
	ValidateGradeAndSubjects(ctx context.Context, gradeLevelID string, subjectIDs []string) (Validation, error)
	// GetSubjectsByIDs devolve as disciplinas encontradas, ativas ou não. Até MaxBatchIDs.
	GetSubjectsByIDs(ctx context.Context, subjectIDs []string) (map[string]Subject, error)
	// GetGradeLevelsByIDs devolve as séries encontradas, ativas ou não. Até MaxBatchIDs.
	GetGradeLevelsByIDs(ctx context.Context, gradeLevelIDs []string) (map[string]GradeLevel, error)
	// ListBnccSkills devolve as habilidades ativas da série (e da disciplina, se informada).
	// Em série de EI, as do grupo etário da série vêm primeiro.
	ListBnccSkills(ctx context.Context, gradeLevelID, subjectID string) ([]BnccSkill, error)
}
