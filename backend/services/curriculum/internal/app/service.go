// Package app contém os casos de uso do catálogo curricular (SPEC-001 §5.4, §5.5, T-12):
// consultas da API, upserts do backoffice e a validação usada por outros serviços.
package app

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Repository é o que os casos de uso precisam do store.
type Repository interface {
	ListActiveGradeLevels(ctx context.Context) ([]domain.GradeLevel, error)
	GradeLevelByID(ctx context.Context, id string) (domain.GradeLevel, error)
	GradeLevelByCode(ctx context.Context, code string) (domain.GradeLevel, error)
	SubjectByCode(ctx context.Context, code string) (domain.Subject, error)
	GradeLevelsByIDs(ctx context.Context, ids []string) (map[string]domain.GradeLevel, error)
	SubjectsByIDs(ctx context.Context, ids []string) (map[string]domain.Subject, error)
	MatrixForGrade(ctx context.Context, gradeLevelID string) ([]domain.GradeSubject, error)
	ActiveSubjectsForGrade(ctx context.Context, gradeLevelID string) ([]domain.SubjectInGrade, error)
	ListBnccSkills(ctx context.Context, gradeLevelID, subjectID string) ([]domain.BnccSkill, error)
	UpsertGradeLevel(ctx context.Context, code string, in domain.GradeLevelInput, now time.Time) (domain.GradeLevel, bool, error)
	UpsertSubject(ctx context.Context, code string, in domain.SubjectInput, now time.Time) (domain.Subject, bool, error)
	UpsertGradeSubject(ctx context.Context, e store.MatrixEntry, now time.Time) (domain.GradeSubject, bool, error)
}

// Service reúne os casos de uso.
type Service struct {
	repo  Repository
	clock sys.Clock
}

// New cria o serviço.
func New(repo Repository, clock sys.Clock) *Service {
	return &Service{repo: repo, clock: clock}
}

// --- consultas ---------------------------------------------------------------------

// ListGradeLevels devolve as séries ativas por sortOrder (§5.4).
func (s *Service) ListGradeLevels(ctx context.Context) ([]domain.GradeLevel, error) {
	return s.repo.ListActiveGradeLevels(ctx)
}

// ActiveGradeLevel devolve a série ativa. ID ausente ou mal formado → Invalid (422);
// inexistente ou inativa → NotFound (404).
func (s *Service) ActiveGradeLevel(ctx context.Context, id string) (domain.GradeLevel, error) {
	if err := checkID("gradeLevelId", id); err != nil {
		return domain.GradeLevel{}, err
	}
	g, err := s.repo.GradeLevelByID(ctx, id)
	if err != nil {
		return domain.GradeLevel{}, err
	}
	if !g.IsActive {
		return domain.GradeLevel{}, errs.NewNotFound("série não encontrada")
	}
	return g, nil
}

// SubjectsForGrade devolve as disciplinas ativas da matriz ativa da série (§5.4).
func (s *Service) SubjectsForGrade(ctx context.Context, gradeLevelID string) ([]domain.SubjectInGrade, error) {
	if _, err := s.ActiveGradeLevel(ctx, gradeLevelID); err != nil {
		return nil, err
	}
	return s.repo.ActiveSubjectsForGrade(ctx, gradeLevelID)
}

// BnccSkills devolve as habilidades ativas da série e, se informada, da disciplina,
// por código; em série de EI, as do grupo etário da série vêm primeiro (§5.4).
func (s *Service) BnccSkills(ctx context.Context, gradeLevelID, subjectID string) ([]domain.BnccSkill, error) {
	if subjectID != "" {
		if err := checkID("subjectId", subjectID); err != nil {
			return nil, err
		}
	}
	g, err := s.ActiveGradeLevel(ctx, gradeLevelID)
	if err != nil {
		return nil, err
	}
	skills, err := s.repo.ListBnccSkills(ctx, gradeLevelID, subjectID)
	if err != nil {
		return nil, err
	}
	return OrderForGrade(skills, g.AgeGroup), nil
}

// OrderForGrade põe primeiro as habilidades do grupo etário da série, mantendo a
// ordem recebida dentro de cada parte (comportamento do sistema anterior na EI).
// Sem grupo etário (séries de EF e EM), devolve a lista como veio.
func OrderForGrade(skills []domain.BnccSkill, ageGroup string) []domain.BnccSkill {
	if ageGroup == "" {
		return skills
	}
	sort.SliceStable(skills, func(i, j int) bool {
		return skills[i].AgeGroup == ageGroup && skills[j].AgeGroup != ageGroup
	})
	return skills
}

// GradeLevelsByIDs e SubjectsByIDs: lotes de até store.MaxBatchIDs, ativos ou não (§5.5).
func (s *Service) GradeLevelsByIDs(ctx context.Context, ids []string) (map[string]domain.GradeLevel, error) {
	return s.repo.GradeLevelsByIDs(ctx, dedupe(ids))
}

// SubjectsByIDs: ver GradeLevelsByIDs.
func (s *Service) SubjectsByIDs(ctx context.Context, ids []string) (map[string]domain.Subject, error) {
	return s.repo.SubjectsByIDs(ctx, dedupe(ids))
}

// --- validação (RF-CU-06, DO-03) --------------------------------------------------------

// Reason explica por que uma disciplina não serve para a série.
type Reason string

// Motivos, do mais grave para o menos grave.
const (
	ReasonNotFound    Reason = "NOT_FOUND"
	ReasonInactive    Reason = "INACTIVE"
	ReasonNotInMatrix Reason = "NOT_IN_MATRIX"
)

// InvalidSubject é uma disciplina recusada.
type InvalidSubject struct {
	SubjectID string
	Reason    Reason
}

// Validate diz se as disciplinas podem ser usadas na série. Série ausente, mal
// formada, inexistente ou inativa → Invalid no campo gradeLevelId (o consumidor
// responde 422). Lista vazia é válida; IDs repetidos são avaliados uma vez; ID de
// disciplina mal formado é NOT_FOUND. Cada ID recebe o motivo mais grave.
func (s *Service) Validate(ctx context.Context, gradeLevelID string, subjectIDs []string) ([]InvalidSubject, error) {
	if err := checkID("gradeLevelId", gradeLevelID); err != nil {
		return nil, err
	}
	g, err := s.repo.GradeLevelByID(ctx, gradeLevelID)
	switch {
	case errs.Is(err, errs.NotFound):
		return nil, errs.NewInvalid("gradeLevelId", errs.ReasonNotFound)
	case err != nil:
		return nil, err
	case !g.IsActive:
		return nil, errs.NewInvalid("gradeLevelId", "inactive")
	}

	ids := dedupe(subjectIDs)
	if len(ids) == 0 {
		return nil, nil
	}
	subjects, err := s.repo.SubjectsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	matrix, err := s.repo.MatrixForGrade(ctx, gradeLevelID)
	if err != nil {
		return nil, err
	}
	inMatrix := make(map[string]bool, len(matrix))
	for _, m := range matrix {
		if m.IsActive {
			inMatrix[m.SubjectID] = true
		}
	}

	var invalid []InvalidSubject
	for _, id := range ids {
		sub, found := subjects[id]
		switch {
		case !found:
			invalid = append(invalid, InvalidSubject{id, ReasonNotFound})
		case !sub.IsActive:
			invalid = append(invalid, InvalidSubject{id, ReasonInactive})
		case !inMatrix[id]:
			invalid = append(invalid, InvalidSubject{id, ReasonNotInMatrix})
		}
	}
	return invalid, nil
}

// --- backoffice (FR-01..FR-03, FR-06) ---------------------------------------------------

// UpsertGradeLevel cria ou atualiza a série pelo código da URL.
func (s *Service) UpsertGradeLevel(ctx context.Context, code string, in domain.GradeLevelInput) (domain.GradeLevel, bool, error) {
	norm, err := domain.NormalizeGradeLevel(code, in)
	if err != nil {
		return domain.GradeLevel{}, false, err
	}
	return s.repo.UpsertGradeLevel(ctx, code, norm, s.clock.Now())
}

// UpsertSubject cria ou atualiza a disciplina pelo código da URL.
func (s *Service) UpsertSubject(ctx context.Context, code string, in domain.SubjectInput) (domain.Subject, bool, error) {
	norm, err := domain.NormalizeSubject(code, in)
	if err != nil {
		return domain.Subject{}, false, err
	}
	return s.repo.UpsertSubject(ctx, code, norm, s.clock.Now())
}

// UpsertMatrix cria ou atualiza uma entrada da matriz. Série ou disciplina que não
// existe no catálogo → Invalid no campo correspondente (422, §5.4).
func (s *Service) UpsertMatrix(ctx context.Context, in domain.MatrixInput) (domain.GradeSubject, bool, error) {
	if err := domain.ValidateMatrix(in); err != nil {
		return domain.GradeSubject{}, false, err
	}
	var f errs.Fields
	g, err := s.repo.GradeLevelByCode(ctx, in.GradeLevelCode)
	if err := missing(&f, err, "gradeLevelCode"); err != nil {
		return domain.GradeSubject{}, false, err
	}
	sub, err := s.repo.SubjectByCode(ctx, in.SubjectCode)
	if err := missing(&f, err, "subjectCode"); err != nil {
		return domain.GradeSubject{}, false, err
	}
	if err := f.Err(); err != nil {
		return domain.GradeSubject{}, false, err
	}
	return s.repo.UpsertGradeSubject(ctx, store.MatrixEntry{
		GradeLevelID: g.ID, SubjectID: sub.ID, IsMandatory: in.IsMandatory,
		WeeklyLessonsDefault: in.WeeklyLessonsDefault, IsActive: in.IsActive,
	}, s.clock.Now())
}

// missing registra NotFound como erro de campo; outros erros sobem como estão.
func missing(f *errs.Fields, err error, field string) error {
	if errs.Is(err, errs.NotFound) {
		f.Add(field, errs.ReasonNotFound)
		return nil
	}
	return err
}

func checkID(field, id string) error {
	switch {
	case id == "":
		return errs.NewInvalid(field, errs.ReasonRequired)
	case !sys.IsObjectIDHex(id):
		return errs.NewInvalid(field, errs.ReasonInvalid)
	}
	return nil
}

func dedupe(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
