// Package domain contém as entidades e regras do catálogo curricular
// (SPEC-001 §5, RF-CU-01..RF-CU-05). Não conhece banco nem HTTP.
package domain

import "time"

// EducationStage é a etapa de ensino de uma série.
type EducationStage string

// Etapas (FR-01).
const (
	StageEI  EducationStage = "EI"
	StageEF1 EducationStage = "EF1"
	StageEF2 EducationStage = "EF2"
	StageEM  EducationStage = "EM"
)

// GradeLevelCodes são os únicos códigos de série aceitos (FR-01), em ordem.
var GradeLevelCodes = []string{
	"EI_BER", "EI_MAT1", "EI_MAT2", "EI_INF4", "EI_INF5",
	"EF1_01", "EF1_02", "EF1_03", "EF1_04", "EF1_05",
	"EF2_06", "EF2_07", "EF2_08", "EF2_09",
	"EM_01", "EM_02", "EM_03",
}

// SubjectCodes são os únicos códigos de disciplina aceitos (FR-02). ER é Ensino
// Religioso; EI é a disciplina única da Educação Infantil (D-07).
var SubjectCodes = []string{
	"MAT", "POR", "CIE", "HIS", "GEO", "ING", "ART", "EDF", "BIO", "FIS", "QUI", "FIL", "SOC", "ER", "EI",
}

// SubjectEI é a disciplina única da Educação Infantil.
const SubjectEI = "EI"

// eiAgeGroups liga cada série de EI ao grupo etário da BNCC (FR-01): 01 bebês,
// 02 crianças bem pequenas, 03 crianças pequenas.
var eiAgeGroups = map[string]string{
	"EI_BER": "01", "EI_MAT1": "02", "EI_MAT2": "02", "EI_INF4": "03", "EI_INF5": "03",
}

// AgeGroupForGradeCode devolve o grupo etário de uma série de EI; vazio nas demais.
func AgeGroupForGradeCode(code string) string { return eiAgeGroups[code] }

// EIGradeCodes devolve as séries de EI, na ordem do catálogo.
func EIGradeCodes() []string { return append([]string(nil), GradeLevelCodes[:5]...) }

// StageForGradeCode devolve a etapa coerente com o código da série.
func StageForGradeCode(code string) (EducationStage, bool) {
	if !contains(GradeLevelCodes, code) {
		return "", false
	}
	switch code[:3] {
	case "EI_":
		return StageEI, true
	case "EF1":
		return StageEF1, true
	case "EF2":
		return StageEF2, true
	default:
		return StageEM, true
	}
}

// IsGradeLevelCode diz se code está em GradeLevelCodes.
func IsGradeLevelCode(code string) bool { return contains(GradeLevelCodes, code) }

// IsSubjectCode diz se code está em SubjectCodes.
func IsSubjectCode(code string) bool { return contains(SubjectCodes, code) }

// GradeLevel é uma série/ano (curr_grade_levels).
type GradeLevel struct {
	ID             string
	Code           string
	Name           string
	EducationStage EducationStage
	AgeGroup       string // só EI; sai do código (FR-01)
	SortOrder      int
	IsActive       bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Subject é uma disciplina padrão (curr_subjects).
type Subject struct {
	ID        string
	Code      string
	Name      string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// GradeSubject é uma entrada da matriz curricular (curr_grade_subjects).
type GradeSubject struct {
	ID                   string
	GradeLevelID         string
	SubjectID            string
	IsMandatory          bool
	WeeklyLessonsDefault int
	IsActive             bool
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// SubjectInGrade é uma disciplina ativa da matriz de uma série, com os dados da matriz.
type SubjectInGrade struct {
	Subject
	IsMandatory          bool
	WeeklyLessonsDefault int
}

// Target é um par (série, disciplina) a que uma habilidade BNCC se aplica (D-01).
type Target struct {
	GradeLevelID string
	SubjectID    string
}

// BnccSkill é uma habilidade da BNCC (curr_bncc_skills).
type BnccSkill struct {
	ID            string
	Code          string
	Stage         string // EI, EF ou EM
	BnccComponent string // componente (EF), área (EM) ou campo de experiência (EI): LP, CNT, CG, …
	AgeGroup      string // só EI: 01, 02 ou 03
	Description   string
	Targets       []Target
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
