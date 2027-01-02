// Package skilllinks mantém as ligações entre habilidades (Radar, R2) no
// backoffice: a carga inicial e a IA sugerem, e uma pessoa da Didax aprova ou
// recusa. Só ligação aprovada vale no diagnóstico e na investigação.
package skilllinks

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// seedJSON é o rascunho de Matemática do 5º e do 6º ano. Entra como sugestão:
// ninguém com formação pedagógica o aprovou ainda.
//
//go:embed seed_matematica.json
var seedJSON []byte

// Service lê e revisa ligações.
type Service struct {
	repo    ports.SkillLinkRepository
	catalog ports.BNCCCatalog
	ai      ports.SkillLinkAI
	clock   sys.Clock
}

// New monta o serviço.
func New(repo ports.SkillLinkRepository, catalog ports.BNCCCatalog, ai ports.SkillLinkAI, clock sys.Clock) *Service {
	return &Service{repo: repo, catalog: catalog, ai: ai, clock: clock}
}

// Seed grava o rascunho que ainda não existe. Uma ligação já revisada nunca
// volta a sugestão.
func (s *Service) Seed(ctx context.Context) (int, error) {
	var rows []struct{ Skill, Requires, Justification string }
	if err := json.Unmarshal(seedJSON, &rows); err != nil {
		return 0, fmt.Errorf("carga de pré-requisitos: %w", err)
	}
	list := make([]*skilllink.Link, 0, len(rows))
	for _, r := range rows {
		l, err := s.build(r.Skill, r.Requires, skilllink.TypePrerequisite, r.Justification, skilllink.OriginSeed)
		if err != nil {
			return 0, fmt.Errorf("carga de pré-requisitos %s > %s: %w", r.Skill, r.Requires, err)
		}
		list = append(list, l)
	}
	return s.repo.AddSkillLinks(ctx, list)
}

// Item é a ligação com os textos das habilidades.
type Item struct {
	*skilllink.Link
	SkillText    string
	RequiresText string
}

// List devolve as ligações; status vazio não filtra.
func (s *Service) List(ctx context.Context, status skilllink.Status) ([]Item, error) {
	switch status {
	case "", skilllink.StatusSuggested, skilllink.StatusApproved, skilllink.StatusRejected:
	default:
		return nil, lessonplan.Invalid("situação inválida", lessonplan.FieldError{Field: "status", Reason: "enum"})
	}
	list, err := s.repo.ListSkillLinks(ctx, status)
	if err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(list))
	for _, l := range list {
		out = append(out, s.item(l))
	}
	return out, nil
}

func (s *Service) item(l *skilllink.Link) Item {
	_, a, _ := s.catalog.SkillDescription(l.Skill)
	_, b, _ := s.catalog.SkillDescription(l.Requires)
	return Item{Link: l, SkillText: a, RequiresText: b}
}

// Input é uma ligação escrita por uma pessoa.
type Input struct {
	Skill, Requires string
	Type            skilllink.Type
	Justification   string
}

func (s *Service) build(skill, requires string, t skilllink.Type, why string, o skilllink.Origin) (*skilllink.Link, error) {
	for field, c := range map[string]*string{"skill": &skill, "requires": &requires} {
		code, _, ok := s.catalog.SkillDescription(*c)
		if !ok {
			return nil, lessonplan.Invalid("habilidade não encontrada na BNCC", lessonplan.FieldError{Field: field, Reason: "unknown"})
		}
		*c = code
	}
	return skilllink.New(skill, requires, t, why, o, s.clock.Now())
}

// Create registra uma ligação nova, que ainda precisa de revisão.
func (s *Service) Create(ctx context.Context, in Input) (*Item, error) {
	l, err := s.build(in.Skill, in.Requires, in.Type, in.Justification, skilllink.OriginPerson)
	if err != nil {
		return nil, err
	}
	n, err := s.repo.AddSkillLinks(ctx, []*skilllink.Link{l})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, lessonplan.Conflict("esta ligação já existe; revise a que está na lista")
	}
	it := s.item(l)
	return &it, nil
}

// ReviewInput é a decisão do revisor.
type ReviewInput struct {
	Status        skilllink.Status
	Type          skilllink.Type
	Justification string
}

// Review aprova ou recusa. Pré-requisito que fecharia uma volta é recusado: a
// habilidade acabaria dependendo dela mesma.
func (s *Service) Review(ctx context.Context, id, reviewer string, in ReviewInput) (*Item, error) {
	l, err := s.repo.FindSkillLink(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if in.Status == skilllink.StatusApproved && in.Type == skilllink.TypePrerequisite {
		approved, err := s.repo.ListSkillLinks(ctx, skilllink.StatusApproved)
		if err != nil {
			return nil, err
		}
		if skilllink.NewGraph(approved).WouldCycle(l.Skill, l.Requires) {
			return nil, lessonplan.Invalid("esta ligação fecharia uma volta: a habilidade anterior já depende desta",
				lessonplan.FieldError{Field: "requires", Reason: "cycle"})
		}
	}
	if err := l.Review(in.Status, in.Type, in.Justification, reviewer, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.SaveSkillLink(ctx, l); err != nil {
		return nil, err
	}
	it := s.item(l)
	return &it, nil
}

// Skills lista as habilidades de uma disciplina e série, para escolher.
func (s *Service) Skills(subject, grade, term string) []ports.BNCCSkill {
	return s.catalog.SearchSkills(term, "", subject, grade, 200)
}

var efCode = regexp.MustCompile(`^EF(\d\d)[A-Z]{2}\d\d$`)

// Suggest pede à IA os pré-requisitos de uma habilidade. As candidatas são as
// da mesma disciplina, no mesmo ano e nos dois anteriores; código fora delas é
// descartado. Devolve quantas ligações novas entraram.
func (s *Service) Suggest(ctx context.Context, code string) (int, error) {
	official, desc, ok := s.catalog.SkillDescription(code)
	if !ok {
		return 0, lessonplan.Invalid("habilidade não encontrada na BNCC", lessonplan.FieldError{Field: "skill", Reason: "unknown"})
	}
	m := efCode.FindStringSubmatch(official)
	year := 0
	if m != nil {
		year, _ = strconv.Atoi(m[1])
	}
	if year < 1 || year > 9 {
		return 0, lessonplan.Invalid("a sugestão vale para habilidades de um ano só do Ensino Fundamental",
			lessonplan.FieldError{Field: "skill", Reason: "grade"})
	}
	if s.ai == nil {
		return 0, lessonplan.AIUnavailable(nil)
	}
	component := ""
	if hits := s.catalog.SearchSkills(official, "", "", "", 1); len(hits) == 1 {
		component = hits[0].Component
	}
	in := ports.SkillLinkBrief{Skill: ports.SkillOption{Code: official, Description: desc}, Grade: fmt.Sprintf("%dº ano", year)}
	allowed := map[string]bool{}
	for y := max(1, year-2); y <= year; y++ {
		for _, sk := range s.catalog.SearchSkills("", "", component, fmt.Sprintf("%dº ano", y), 200) {
			if sk.Code != official && !allowed[sk.Code] {
				allowed[sk.Code] = true
				in.Candidates = append(in.Candidates, ports.SkillOption{Code: sk.Code, Description: sk.Description})
			}
		}
	}
	got, err := s.ai.SuggestSkillLinks(ctx, in)
	if err != nil {
		return 0, lessonplan.PreserveAIError(err)
	}
	list := []*skilllink.Link{}
	for _, g := range got {
		if !allowed[skilllink.Code(g.Requires)] {
			continue
		}
		l, err := s.build(official, g.Requires, skilllink.TypePrerequisite, g.Justification, skilllink.OriginAI)
		if err != nil {
			continue
		}
		list = append(list, l)
	}
	if len(list) == 0 {
		return 0, nil
	}
	return s.repo.AddSkillLinks(ctx, list)
}
