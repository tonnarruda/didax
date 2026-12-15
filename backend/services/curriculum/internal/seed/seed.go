// Package seed popula o catálogo curricular com os dados embutidos (SPEC-001 §5.3,
// DO-02, BR-17..BR-22).
//
// Primeiro carrega e valida tudo, sem tocar no banco (Load); só então grava (Run).
// Um erro em qualquer arquivo aborta antes da primeira escrita. A gravação só
// insere o que falta: o que já existe, inclusive o que o backoffice alterou, fica
// como está (BR-18). Rodar N vezes dá o mesmo resultado de 1 vez (BR-19).
package seed

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strings"

	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

//go:embed data/*.json
var embedded embed.FS

// Arquivos de dados (BR-17).
const (
	FileGradeLevels = "data/grade_levels.json"
	FileSubjects    = "data/subjects.json"
	FileMatrix      = "data/matrix.json"
	FileBncc        = "data/bncc.json"
)

// GradeLevelData é uma série como está em grade_levels.json.
type GradeLevelData struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	EducationStage string `json:"educationStage"`
	SortOrder      int    `json:"sortOrder"`
}

// SubjectData é uma disciplina como está em subjects.json.
type SubjectData struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type matrixFile struct {
	Comment string        `json:"_comment"`
	Groups  []matrixGroup `json:"groups"`
}

type matrixGroup struct {
	GradeLevelCodes []string        `json:"gradeLevelCodes"`
	Subjects        []matrixSubject `json:"subjects"`
}

type matrixSubject struct {
	Code                 string `json:"code"`
	IsMandatory          bool   `json:"isMandatory"`
	WeeklyLessonsDefault int    `json:"weeklyLessonsDefault"`
}

// SkillData é uma habilidade já convertida em alvos por código.
type SkillData struct {
	Raw     domain.RawSkill
	Targets []domain.TargetCode
}

// Data é o catálogo validado, pronto para gravar.
type Data struct {
	GradeLevels []GradeLevelData
	Subjects    []SubjectData
	Matrix      []domain.MatrixInput // uma entrada por par (série, disciplina)
	Skills      []SkillData
}

// Load lê e valida os dados embutidos.
func Load() (Data, error) { return LoadFS(embedded) }

// LoadFS lê e valida os dados de fsys. Devolve todos os problemas encontrados de
// uma vez, cada um nomeando o arquivo e o item.
func LoadFS(fsys fs.FS) (Data, error) {
	var d Data
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	if err := readJSON(fsys, FileGradeLevels, &d.GradeLevels); err != nil {
		return Data{}, err
	}
	if err := readJSON(fsys, FileSubjects, &d.Subjects); err != nil {
		return Data{}, err
	}
	var mf matrixFile
	if err := readJSON(fsys, FileMatrix, &mf); err != nil {
		return Data{}, err
	}
	var raw []domain.RawSkill
	if err := readJSON(fsys, FileBncc, &raw); err != nil {
		return Data{}, err
	}

	grades := map[string]bool{}
	for _, g := range d.GradeLevels {
		if grades[g.Code] {
			add("%s: série %s repetida", FileGradeLevels, g.Code)
		}
		grades[g.Code] = true
		in := domain.GradeLevelInput{Name: g.Name, EducationStage: domain.EducationStage(g.EducationStage), SortOrder: g.SortOrder, IsActive: true}
		if _, err := domain.NormalizeGradeLevel(g.Code, in); err != nil {
			add("%s: série %s: %v", FileGradeLevels, g.Code, err)
		}
	}
	for _, code := range domain.GradeLevelCodes {
		if !grades[code] {
			add("%s: série %s ausente", FileGradeLevels, code)
		}
	}

	subjects := map[string]bool{}
	for _, s := range d.Subjects {
		if subjects[s.Code] {
			add("%s: disciplina %s repetida", FileSubjects, s.Code)
		}
		subjects[s.Code] = true
		if _, err := domain.NormalizeSubject(s.Code, domain.SubjectInput{Name: s.Name, IsActive: true}); err != nil {
			add("%s: disciplina %s: %v", FileSubjects, s.Code, err)
		}
	}
	for _, code := range domain.SubjectCodes {
		if !subjects[code] {
			add("%s: disciplina %s ausente", FileSubjects, code)
		}
	}

	pairs := map[[2]string]bool{}
	for _, grp := range mf.Groups {
		for _, g := range grp.GradeLevelCodes {
			for _, s := range grp.Subjects {
				in := domain.MatrixInput{GradeLevelCode: g, SubjectCode: s.Code, IsMandatory: s.IsMandatory, WeeklyLessonsDefault: s.WeeklyLessonsDefault, IsActive: true}
				key := [2]string{g, s.Code}
				switch {
				case pairs[key]:
					add("%s: par %s/%s repetido", FileMatrix, g, s.Code)
				case domain.ValidateMatrix(in) != nil:
					add("%s: par %s/%s: %v", FileMatrix, g, s.Code, domain.ValidateMatrix(in))
				case !grades[g] || !subjects[s.Code]:
					add("%s: par %s/%s cita série ou disciplina fora dos arquivos", FileMatrix, g, s.Code)
				}
				pairs[key] = true
				d.Matrix = append(d.Matrix, in)
			}
		}
	}

	codes := map[string]bool{}
	for _, s := range raw {
		if codes[s.Code] {
			add("%s: habilidade %s repetida", FileBncc, s.Code)
		}
		codes[s.Code] = true
		targets, err := domain.TargetCodesFor(s)
		if err != nil {
			add("%s: %v", FileBncc, err)
			continue
		}
		// BR-22: alvo que aponta para série ou disciplina ausente dos dados.
		for _, t := range targets {
			if !grades[t.GradeLevelCode] || !subjects[t.SubjectCode] {
				add("%s: habilidade %s: alvo %s/%s fora do catálogo (BR-22)", FileBncc, s.Code, t.GradeLevelCode, t.SubjectCode)
			}
		}
		check := domain.BnccSkill{Code: s.Code, Stage: s.Stage, AgeGroup: eiAgeGroup(s), Description: s.Description, Targets: placeholderTargets(targets)}
		if err := domain.ValidateBnccSkill(check); err != nil {
			add("%s: habilidade %s: %v", FileBncc, s.Code, err)
		}
		d.Skills = append(d.Skills, SkillData{Raw: s, Targets: targets})
	}

	if len(problems) > 0 {
		return Data{}, errors.New("seed: dados inválidos:\n  - " + strings.Join(problems, "\n  - "))
	}
	return d, nil
}

// placeholderTargets dá IDs provisórios distintos aos alvos para validar a
// habilidade antes de existirem IDs reais.
func placeholderTargets(codes []domain.TargetCode) []domain.Target {
	out := make([]domain.Target, len(codes))
	for i, c := range codes {
		out[i] = domain.Target{GradeLevelID: c.GradeLevelCode, SubjectID: c.SubjectCode}
	}
	return out
}

func eiAgeGroup(s domain.RawSkill) string {
	if s.Stage == "EI" {
		return s.AgeGroup
	}
	return ""
}

// readJSON lê um arquivo de dados. Os arquivos mantidos por nós são lidos em modo
// estrito (campo desconhecido é erro de digitação); o bncc.json traz campos que o
// seed não usa (source_page, years_label…) e é lido em modo tolerante.
func readJSON(fsys fs.FS, name string, dst any) error {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("seed: ler %s: %w", name, err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	if name != FileBncc {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("seed: %s: %w", name, err)
	}
	return nil
}

// Repository é o que o seed precisa do store.
type Repository interface {
	SeedGradeLevels(ctx context.Context, items []domain.GradeLevel) (int, error)
	SeedSubjects(ctx context.Context, items []domain.Subject) (int, error)
	SeedGradeSubjects(ctx context.Context, items []domain.GradeSubject) (int, error)
	SeedBnccSkills(ctx context.Context, items []domain.BnccSkill) (int, error)
	AllGradeLevels(ctx context.Context) ([]domain.GradeLevel, error)
	AllSubjects(ctx context.Context) ([]domain.Subject, error)
}

// Result conta o que cada etapa inseriu.
type Result struct {
	GradeLevels, Subjects, GradeSubjects, BnccSkills int
}

// Run carrega os dados embutidos e grava o que falta.
func Run(ctx context.Context, repo Repository, clock sys.Clock) (Result, error) {
	return RunFS(ctx, repo, clock, embedded)
}

// RunFS é Run com os dados de fsys. Dado inválido aborta antes da primeira escrita.
func RunFS(ctx context.Context, repo Repository, clock sys.Clock, fsys fs.FS) (Result, error) {
	d, err := LoadFS(fsys)
	if err != nil {
		return Result{}, err
	}
	return Apply(ctx, repo, clock, d)
}

// Apply grava os dados já validados, inserindo só o que falta.
func Apply(ctx context.Context, repo Repository, clock sys.Clock, d Data) (Result, error) {
	now := clock.Now()
	var res Result
	var err error

	grades := make([]domain.GradeLevel, len(d.GradeLevels))
	for i, g := range d.GradeLevels {
		grades[i] = domain.GradeLevel{
			Code: g.Code, Name: strings.TrimSpace(g.Name), EducationStage: domain.EducationStage(g.EducationStage),
			AgeGroup: domain.AgeGroupForGradeCode(g.Code), SortOrder: g.SortOrder, IsActive: true, CreatedAt: now, UpdatedAt: now,
		}
	}
	if res.GradeLevels, err = repo.SeedGradeLevels(ctx, grades); err != nil {
		return res, fmt.Errorf("seed: séries: %w", err)
	}

	subjects := make([]domain.Subject, len(d.Subjects))
	for i, s := range d.Subjects {
		subjects[i] = domain.Subject{Code: s.Code, Name: strings.TrimSpace(s.Name), IsActive: true, CreatedAt: now, UpdatedAt: now}
	}
	if res.Subjects, err = repo.SeedSubjects(ctx, subjects); err != nil {
		return res, fmt.Errorf("seed: disciplinas: %w", err)
	}

	// IDs reais, inclusive de registros que já existiam antes deste seed.
	gradeIDs, subjectIDs, err := idMaps(ctx, repo)
	if err != nil {
		return res, err
	}

	matrix := make([]domain.GradeSubject, 0, len(d.Matrix))
	for _, m := range d.Matrix {
		gid, ok1 := gradeIDs[m.GradeLevelCode]
		sid, ok2 := subjectIDs[m.SubjectCode]
		if !ok1 || !ok2 {
			return res, fmt.Errorf("seed: matriz %s/%s sem série ou disciplina no banco (BR-22)", m.GradeLevelCode, m.SubjectCode)
		}
		matrix = append(matrix, domain.GradeSubject{
			GradeLevelID: gid, SubjectID: sid, IsMandatory: m.IsMandatory, WeeklyLessonsDefault: m.WeeklyLessonsDefault,
			IsActive: true, CreatedAt: now, UpdatedAt: now,
		})
	}
	if res.GradeSubjects, err = repo.SeedGradeSubjects(ctx, matrix); err != nil {
		return res, fmt.Errorf("seed: matriz: %w", err)
	}

	skills := make([]domain.BnccSkill, 0, len(d.Skills))
	for _, s := range d.Skills {
		targets, err := domain.ResolveTargets(s.Raw.Code, s.Targets, gradeIDs, subjectIDs)
		if err != nil {
			return res, fmt.Errorf("seed: %w", err)
		}
		skills = append(skills, domain.BnccSkill{
			Code: s.Raw.Code, Stage: s.Raw.Stage, BnccComponent: s.Raw.BnccComponent(), AgeGroup: eiAgeGroup(s.Raw),
			Description: strings.TrimSpace(s.Raw.Description), Targets: targets, IsActive: true, CreatedAt: now, UpdatedAt: now,
		})
	}
	if res.BnccSkills, err = repo.SeedBnccSkills(ctx, skills); err != nil {
		return res, fmt.Errorf("seed: habilidades: %w", err)
	}

	slog.InfoContext(ctx, "seed do catálogo curricular",
		"series_inseridas", res.GradeLevels, "disciplinas_inseridas", res.Subjects,
		"matriz_inserida", res.GradeSubjects, "habilidades_inseridas", res.BnccSkills,
		"series_no_arquivo", len(grades), "disciplinas_no_arquivo", len(subjects),
		"matriz_no_arquivo", len(matrix), "habilidades_no_arquivo", len(skills))
	return res, nil
}

func idMaps(ctx context.Context, repo Repository) (grades, subjects map[string]string, err error) {
	gs, err := repo.AllGradeLevels(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("seed: ler séries: %w", err)
	}
	ss, err := repo.AllSubjects(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("seed: ler disciplinas: %w", err)
	}
	grades = make(map[string]string, len(gs))
	for _, g := range gs {
		grades[g.Code] = g.ID
	}
	subjects = make(map[string]string, len(ss))
	for _, s := range ss {
		subjects[s.Code] = s.ID
	}
	return grades, subjects, nil
}
