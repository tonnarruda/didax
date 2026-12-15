package domain

import (
	"fmt"
	"regexp"
	"strconv"
)

// bnccCode aceita os formatos do catálogo: EI (EI03CG01), EF (EF15LP01, EF69AR31)
// e EM (EM13LP01, EM13CNT101, EM13MAT101).
var bnccCode = regexp.MustCompile(`^(EI0[1-3][A-Z]{2}\d{2}|EF\d{2}[A-Z]{2}\d{2}|EM13[A-Z]{2,3}\d{2,3})$`)

// RawSkill é uma habilidade como vem do bncc.json (campos usados pelo seed).
type RawSkill struct {
	Code        string `json:"code"`
	Stage       string `json:"stage"`     // EI, EF ou EM
	Years       string `json:"years"`     // EF: "06", "15", "69"…
	Component   string `json:"component"` // EF: LP, MA, ER…
	Area        string `json:"area"`      // EM: LGG, MAT, CNT, CHS, LP
	AgeGroup    string `json:"age_group"` // EI: 01, 02, 03
	Field       string `json:"field"`     // EI: campo de experiência (EO, CG, TS, EF, ET)
	Description string `json:"description"`
}

// BnccComponent devolve a sigla que identifica o recorte da habilidade na BNCC:
// componente (EF), área (EM) ou campo de experiência (EI).
func (s RawSkill) BnccComponent() string {
	switch s.Stage {
	case "EI":
		return s.Field
	case "EM":
		return s.Area
	default:
		return s.Component
	}
}

// TargetCode é um alvo ainda em códigos: série e disciplina.
type TargetCode struct {
	GradeLevelCode string
	SubjectCode    string
}

// Componente do EF → disciplina (BR-20).
var efComponentSubject = map[string]string{
	"LP": "POR", "MA": "MAT", "CI": "CIE", "HI": "HIS", "GE": "GEO",
	"LI": "ING", "AR": "ART", "EF": "EDF", "ER": "ER",
}

// Área do EM → disciplinas, na ordem em que viram alvos (BR-20, D-02).
var emAreaSubjects = map[string][]string{
	"LGG": {"POR", "ING", "ART", "EDF"},
	"MAT": {"MAT"},
	"CNT": {"BIO", "FIS", "QUI"},
	"CHS": {"HIS", "GEO", "FIL", "SOC"},
	"LP":  {"POR"},
}

var emGrades = []string{"EM_01", "EM_02", "EM_03"}

// TargetCodesFor converte uma habilidade em pares (série, disciplina) por código,
// em ordem de série e depois de disciplina (passo 1 da T-09). Nenhuma habilidade
// é descartada (BR-21): dado que não se encaixa no mapeamento (etapa, componente,
// área, anos ou grupo etário desconhecidos) é erro, e o seed para.
func TargetCodesFor(s RawSkill) ([]TargetCode, error) {
	switch s.Stage {
	case "EI":
		return eiTargets(s)
	case "EF":
		return efTargets(s)
	case "EM":
		return emTargets(s)
	default:
		return nil, fmt.Errorf("habilidade %s: etapa %q desconhecida", s.Code, s.Stage)
	}
}

// eiTargets: os objetivos de EI valem para todas as séries da etapa, com a
// disciplina única EI (D-07). O grupo etário fica na habilidade, para ordenar.
func eiTargets(s RawSkill) ([]TargetCode, error) {
	if s.AgeGroup != "01" && s.AgeGroup != "02" && s.AgeGroup != "03" {
		return nil, fmt.Errorf("habilidade %s: grupo etário %q inválido", s.Code, s.AgeGroup)
	}
	if len(s.Code) < 4 || s.Code[2:4] != s.AgeGroup {
		return nil, fmt.Errorf("habilidade %s: grupo etário %q não bate com o código", s.Code, s.AgeGroup)
	}
	grades := EIGradeCodes()
	out := make([]TargetCode, 0, len(grades))
	for _, g := range grades {
		out = append(out, TargetCode{GradeLevelCode: g, SubjectCode: SubjectEI})
	}
	return out, nil
}

func efTargets(s RawSkill) ([]TargetCode, error) {
	subject, ok := efComponentSubject[s.Component]
	if !ok {
		return nil, fmt.Errorf("habilidade %s: componente %q sem disciplina", s.Code, s.Component)
	}
	if len(s.Code) < 4 || s.Code[2:4] != s.Years {
		return nil, fmt.Errorf("habilidade %s: anos %q não batem com o código", s.Code, s.Years)
	}
	first, last, err := yearRange(s.Years)
	if err != nil {
		return nil, fmt.Errorf("habilidade %s: %w", s.Code, err)
	}
	out := make([]TargetCode, 0, last-first+1)
	for y := first; y <= last; y++ {
		out = append(out, TargetCode{GradeLevelCode: efGradeCode(y), SubjectCode: subject})
	}
	return out, nil
}

func emTargets(s RawSkill) ([]TargetCode, error) {
	subjects, ok := emAreaSubjects[s.Area]
	if !ok {
		return nil, fmt.Errorf("habilidade %s: área %q sem disciplinas", s.Code, s.Area)
	}
	out := make([]TargetCode, 0, len(emGrades)*len(subjects))
	for _, g := range emGrades {
		for _, sub := range subjects {
			out = append(out, TargetCode{GradeLevelCode: g, SubjectCode: sub})
		}
	}
	return out, nil
}

// yearRange interpreta o campo years do EF: "06" é o 6º ano; "15" é do 1º ao 5º;
// "69" é do 6º ao 9º. Os dois dígitos são o primeiro e o último ano da faixa.
func yearRange(years string) (first, last int, err error) {
	if len(years) != 2 {
		return 0, 0, fmt.Errorf("anos %q inválidos", years)
	}
	if years[0] == '0' {
		y, err := strconv.Atoi(years[1:])
		if err != nil || y < 1 || y > 9 {
			return 0, 0, fmt.Errorf("anos %q inválidos", years)
		}
		return y, y, nil
	}
	first, err1 := strconv.Atoi(years[:1])
	last, err2 := strconv.Atoi(years[1:])
	if err1 != nil || err2 != nil || first < 1 || last > 9 || first >= last {
		return 0, 0, fmt.Errorf("anos %q inválidos", years)
	}
	return first, last, nil
}

func efGradeCode(year int) string {
	if year <= 5 {
		return fmt.Sprintf("EF1_%02d", year)
	}
	return fmt.Sprintf("EF2_%02d", year)
}

// ResolveTargets troca os códigos por IDs (passo 2 da T-09). Série ou disciplina
// ausente dos mapas é erro que nomeia a habilidade (BR-22).
func ResolveTargets(skillCode string, codes []TargetCode, gradeIDByCode, subjectIDByCode map[string]string) ([]Target, error) {
	out := make([]Target, 0, len(codes))
	for _, c := range codes {
		g, ok := gradeIDByCode[c.GradeLevelCode]
		if !ok {
			return nil, fmt.Errorf("habilidade %s: série %s ausente do catálogo (BR-22)", skillCode, c.GradeLevelCode)
		}
		s, ok := subjectIDByCode[c.SubjectCode]
		if !ok {
			return nil, fmt.Errorf("habilidade %s: disciplina %s ausente do catálogo (BR-22)", skillCode, c.SubjectCode)
		}
		out = append(out, Target{GradeLevelID: g, SubjectID: s})
	}
	return out, nil
}
