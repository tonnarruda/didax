package domain

import (
	"strings"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Limites de FR-01..FR-04.
const (
	MaxNameLength        = 80
	MaxWeeklyLessons     = 20
	MaxDescriptionLength = 2000
)

// GradeLevelInput são os dados editáveis de uma série. O código vem da URL e
// nunca é alterado (FR-06).
type GradeLevelInput struct {
	Name           string
	EducationStage EducationStage
	SortOrder      int
	IsActive       bool
}

// NormalizeGradeLevel valida uma série (FR-01) e devolve o nome sem espaços nas pontas.
func NormalizeGradeLevel(code string, in GradeLevelInput) (GradeLevelInput, error) {
	var f errs.Fields
	stage, okCode := StageForGradeCode(code)
	f.Check(okCode, "code", errs.ReasonNotAllowed)
	in.Name = checkName(&f, in.Name)
	switch {
	case in.EducationStage == "":
		f.Add("educationStage", errs.ReasonRequired)
	case !isStage(in.EducationStage):
		f.Add("educationStage", errs.ReasonNotAllowed)
	case okCode && in.EducationStage != stage:
		// A etapa precisa bater com o prefixo do código (EF1_ → EF1 etc.).
		f.Add("educationStage", errs.ReasonInvalid)
	}
	f.Check(in.SortOrder >= 0, "sortOrder", errs.ReasonOutOfRange)
	if !f.Empty() {
		return GradeLevelInput{}, f.Err()
	}
	return in, nil
}

// SubjectInput são os dados editáveis de uma disciplina. O código vem da URL (FR-06).
type SubjectInput struct {
	Name     string
	IsActive bool
}

// NormalizeSubject valida uma disciplina (FR-02) e devolve o nome sem espaços nas pontas.
func NormalizeSubject(code string, in SubjectInput) (SubjectInput, error) {
	var f errs.Fields
	f.Check(IsSubjectCode(code), "code", errs.ReasonNotAllowed)
	in.Name = checkName(&f, in.Name)
	if !f.Empty() {
		return SubjectInput{}, f.Err()
	}
	return in, nil
}

// MatrixInput é uma entrada da matriz identificada por códigos (FR-03).
type MatrixInput struct {
	GradeLevelCode       string
	SubjectCode          string
	IsMandatory          bool
	WeeklyLessonsDefault int
	IsActive             bool
}

// ValidateMatrix valida uma entrada da matriz (FR-03). Se a série e a disciplina
// existem no banco é checado no caso de uso.
func ValidateMatrix(in MatrixInput) error {
	var f errs.Fields
	checkCode(&f, "gradeLevelCode", in.GradeLevelCode, IsGradeLevelCode)
	checkCode(&f, "subjectCode", in.SubjectCode, IsSubjectCode)
	f.Check(in.WeeklyLessonsDefault >= 0 && in.WeeklyLessonsDefault <= MaxWeeklyLessons,
		"weeklyLessonsDefault", errs.ReasonOutOfRange)
	return f.Err()
}

// ValidateBnccSkill valida uma habilidade antes de gravar (FR-04).
func ValidateBnccSkill(s BnccSkill) error {
	var f errs.Fields
	f.Check(bnccCode.MatchString(s.Code), "code", errs.ReasonInvalid)
	f.Check(s.Stage == "EI" || s.Stage == "EF" || s.Stage == "EM", "stage", errs.ReasonNotAllowed)
	if s.Stage == "EI" {
		f.Check(s.AgeGroup == "01" || s.AgeGroup == "02" || s.AgeGroup == "03", "ageGroup", errs.ReasonInvalid)
	} else {
		f.Check(s.AgeGroup == "", "ageGroup", errs.ReasonNotAllowed)
	}
	switch desc := strings.TrimSpace(s.Description); {
	case desc == "":
		f.Add("description", errs.ReasonRequired)
	case utf8.RuneCountInString(desc) > MaxDescriptionLength:
		f.Add("description", errs.ReasonTooLong)
	}
	if len(s.Targets) == 0 {
		f.Add("targets", errs.ReasonRequired)
	}
	seen := map[Target]bool{}
	for _, t := range s.Targets {
		if t.GradeLevelID == "" || t.SubjectID == "" || seen[t] {
			f.Add("targets", errs.ReasonInvalid)
			break
		}
		seen[t] = true
	}
	return f.Err()
}

func checkName(f *errs.Fields, name string) string {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		f.Add("name", errs.ReasonRequired)
	case utf8.RuneCountInString(name) > MaxNameLength:
		f.Add("name", errs.ReasonTooLong)
	}
	return name
}

func checkCode(f *errs.Fields, field, code string, valid func(string) bool) {
	switch {
	case code == "":
		f.Add(field, errs.ReasonRequired)
	case !valid(code):
		f.Add(field, errs.ReasonNotAllowed)
	}
}

func isStage(s EducationStage) bool {
	return s == StageEI || s == StageEF1 || s == StageEF2 || s == StageEM
}
