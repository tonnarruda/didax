package backoffice

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Reserva de IA na Anthropic por escola (DIDAX-COM-002): quanto do saldo
// pré-pago a Didax deve considerar para cada contrato, pelo uso pesado do
// DIDAX-COM-001 §4.1. A escola paga por aluno, mas o planejamento é gasto
// pelo professor: a conta é correção por aluno + planejamento por professor
// estimado. Desde o DIDAX-COM-004 o plano é montado por recurso: o custo do
// professor é a soma dos recursos de IA do contrato, e a correção só entra
// com o recurso Correção. O Letramento fica fora: é pago pelo pacote. Plano
// só de Letramento tem reserva zero e nenhuma franquia: a IA de fora do
// Letramento já está bloqueada pelos recursos.

// KindAIReserve guarda os parâmetros (um registro só).
const KindAIReserve = "ai_reserve_params"

const aiReserveID = "default"

// AIReserveParams são os parâmetros editáveis no backoffice.
type AIReserveParams struct {
	// CorrectionPerStudentCents: correção em uso pesado por aluno/mês (R$ 0,25).
	CorrectionPerStudentCents int64 `json:"correction_per_student_cents"`
	// ModuleCents: planejamento de um professor de uso alto por mês, por
	// recurso de IA, já com a folga de 50% (COM-001 §4.1). Somados, dão os
	// antigos Core R$ 2,15 (planos + avaliações) e Gestão R$ 2,95.
	ModuleCents map[school.Module]int64 `json:"teacher_module_cents"`
	// StudentsPerTeacher estima os professores (professores são ilimitados e o
	// contrato não os conta): 1 a cada 20 alunos, como na simulação do §6.
	StudentsPerTeacher int       `json:"students_per_teacher"`
	UpdatedAt          time.Time `json:"updated_at"`
	UpdatedBy          string    `json:"updated_by"`
}

// DefaultAIReserveParams vem do DIDAX-COM-001 §4.1: correção pesada R$ 0,25
// por aluno; professor de uso alto (20 planos, 10 bancos, 8 avaliações, e no
// Gestão 20 materiais, 10 quizzes e 10 edições) × 1,5 de folga.
func DefaultAIReserveParams() AIReserveParams {
	return AIReserveParams{
		CorrectionPerStudentCents: 25,
		ModuleCents:               DefaultModuleCents(),
		StudentsPerTeacher:        20,
	}
}

// DefaultModuleCents é o professor de uso alto por recurso, com 50% de
// folga (COM-001 §4.1): 20 planos (R$ 0,44), 10 bancos e 8 avaliações
// (R$ 0,99), 20 materiais (R$ 0,16), 20 quizzes e edições (R$ 0,37).
func DefaultModuleCents() map[school.Module]int64 {
	return map[school.Module]int64{
		school.ModulePlanejamento: 66,
		school.ModuleAvaliacoes:   149,
		school.ModuleMateriais:    24,
		school.ModuleQuizAoVivo:   56,
	}
}

// TeacherModules são os recursos com custo de professor na reserva.
func TeacherModules() []school.Module {
	return []school.Module{school.ModulePlanejamento, school.ModuleAvaliacoes, school.ModuleMateriais, school.ModuleQuizAoVivo}
}

// Validate confere os parâmetros.
func (p AIReserveParams) Validate() error {
	var fe []lessonplan.FieldError
	if p.CorrectionPerStudentCents < 0 || p.CorrectionPerStudentCents > 100_000 {
		fe = append(fe, lessonplan.FieldError{Field: "correction_per_student_cents", Reason: "out_of_range"})
	}
	for m, v := range p.ModuleCents {
		if !slices.Contains(TeacherModules(), m) {
			fe = append(fe, lessonplan.FieldError{Field: "teacher_module_cents." + string(m), Reason: "invalid"})
		} else if v < 0 || v > 1_000_000 {
			fe = append(fe, lessonplan.FieldError{Field: "teacher_module_cents." + string(m), Reason: "out_of_range"})
		}
	}
	if p.StudentsPerTeacher < 1 || p.StudentsPerTeacher > 1_000 {
		fe = append(fe, lessonplan.FieldError{Field: "students_per_teacher", Reason: "out_of_range"})
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os parâmetros da reserva de IA", fe...)
	}
	return nil
}

// AIReserve é a reserva de um contrato.
type AIReserve struct {
	Students          int
	TeachersEstimated int
	CorrectionCents   int64
	PlanningCents     int64
	MonthlyCents      int64
	MonthlyMicroUSD   int64
	// TermMicroUSD: a vigência inteira.
	TermMicroUSD   int64
	BRLPerUSDCents int64
}

// Reserve calcula a reserva de um contrato; ok false sem alunos no contrato
// (valor fechado sem contagem): não dá para estimar.
func (p AIReserveParams) Reserve(c contract.Contract, brlPerUSDCents int64) (AIReserve, bool) {
	// Plano sem nenhum recurso de IA da franquia (só Letramento, ou só
	// família e boletim): a reserva é zero, com ou sem alunos no contrato.
	if !CoveredByBudget(c.Modules()) {
		return AIReserve{Students: c.Students, BRLPerUSDCents: brlPerUSDCents}, true
	}
	if c.Students <= 0 || brlPerUSDCents <= 0 {
		return AIReserve{}, false
	}
	r := AIReserve{Students: c.Students, BRLPerUSDCents: brlPerUSDCents}
	r.TeachersEstimated = (c.Students + p.StudentsPerTeacher - 1) / p.StudentsPerTeacher
	mods := c.Modules()
	if slices.Contains(mods, school.ModuleCorrecao) {
		r.CorrectionCents = int64(c.Students) * p.CorrectionPerStudentCents
	}
	r.PlanningCents = int64(r.TeachersEstimated) * p.TeacherCents(mods)
	r.MonthlyCents = r.CorrectionCents + r.PlanningCents
	// centavos de real ÷ centavos por dólar = dólares; × 1e6 = micro-dólares.
	r.MonthlyMicroUSD = (r.MonthlyCents*1_000_000 + brlPerUSDCents/2) / brlPerUSDCents
	r.TermMicroUSD = r.MonthlyMicroUSD * int64(max(c.Months(), 1))
	return r, true
}

// CoveredByBudget diz se algum recurso da lista gasta IA da franquia: a
// IA do professor (planos, avaliações, materiais, quiz) ou a correção. O
// Letramento tem pacote próprio.
func CoveredByBudget(mods []school.Module) bool {
	for _, m := range mods {
		if m == school.ModuleCorrecao || slices.Contains(TeacherModules(), m) {
			return true
		}
	}
	return false
}

// TeacherCents é o professor de uso alto com os recursos dados: a soma dos
// recursos de IA da lista.
func (p AIReserveParams) TeacherCents(mods []school.Module) int64 {
	var sum int64
	for _, m := range mods {
		sum += p.ModuleCents[m]
	}
	return sum
}

// AIReserveParams lê os parâmetros; os padrão se nunca gravados.
func (s *Service) AIReserveParams(ctx context.Context) (AIReserveParams, error) {
	p := DefaultAIReserveParams()
	if s.records == nil {
		return p, nil
	}
	var got AIReserveParams
	if err := s.records.GetRecord(ctx, KindAIReserve, aiReserveID, &got); err != nil {
		if isNotFound(err) {
			return p, nil
		}
		return p, err
	}
	// Registro de antes do DIDAX-COM-004 (custo por nível, sem por recurso):
	// vale o padrão por recurso, que soma os mesmos valores.
	if len(got.ModuleCents) == 0 {
		got.ModuleCents = DefaultModuleCents()
	}
	return got, nil
}

// SaveAIReserveParams grava os parâmetros, com auditoria.
func (s *Service) SaveAIReserveParams(ctx context.Context, p AIReserveParams) (AIReserveParams, error) {
	if err := s.needRecords(); err != nil {
		return p, err
	}
	if err := p.Validate(); err != nil {
		return p, err
	}
	p.UpdatedAt, p.UpdatedBy = s.clock.Now(), s.operatorName(ctx)
	if err := s.records.PutRecord(ctx, KindAIReserve, aiReserveID, p); err != nil {
		return p, err
	}
	parts := make([]string, 0, len(TeacherModules()))
	for _, m := range TeacherModules() {
		parts = append(parts, fmt.Sprintf("%s %s", m.Label(), brl(p.ModuleCents[m])))
	}
	return p, s.record(ctx, operator.ActionAIReserve, "", aiReserveID, fmt.Sprintf(
		"correção %s/aluno; professor: %s; 1 professor a cada %d alunos",
		brl(p.CorrectionPerStudentCents), strings.Join(parts, ", "), p.StudentsPerTeacher))
}

// CurrentFX é o câmbio de hoje do cadastro (centavos de real por dólar);
// sem cadastro, o padrão. Usado pela franquia de IA das escolas.
func (s *Service) CurrentFX(ctx context.Context) (int64, error) { return s.reserveFX(ctx) }

// reserveFX é a cotação de hoje do cadastro; sem cadastro, o padrão.
func (s *Service) reserveFX(ctx context.Context) (int64, error) {
	cents, ok, err := s.currentFX(ctx)
	if err != nil {
		return 0, err
	}
	if !ok {
		cents = defaultBRLPerUSDCents
	}
	return cents, nil
}

// SchoolAIReserve é a reserva do contrato vigente da escola; nil sem contrato
// ou sem alunos no contrato.
func (s *Service) SchoolAIReserve(ctx context.Context, c *contract.Contract) (*AIReserve, error) {
	if c == nil {
		return nil, nil
	}
	p, err := s.AIReserveParams(ctx)
	if err != nil {
		return nil, err
	}
	fx, err := s.reserveFX(ctx)
	if err != nil {
		return nil, err
	}
	r, ok := p.Reserve(*c, fx)
	if !ok {
		return nil, nil
	}
	return &r, nil
}

// ReserveLine é uma escola na reserva total.
type ReserveLine struct {
	SchoolID, SchoolName, Package string
	AIReserve
}

// ReserveSummary é a reserva de todos os contratos vigentes, para o próximo
// mês, contra o saldo disponível na Anthropic.
type ReserveSummary struct {
	MonthlyMicroUSD int64
	MonthlyCents    int64
	// Unestimated: contratos vigentes sem alunos (valor fechado sem contagem).
	Unestimated []string
	Schools     []ReserveLine
}

// ReserveSummary soma as reservas dos contratos vigentes e não vencidos.
func (s *Service) ReserveSummary(ctx context.Context) (*ReserveSummary, error) {
	out := &ReserveSummary{Schools: []ReserveLine{}, Unestimated: []string{}}
	if s.contracts == nil {
		return out, nil
	}
	p, err := s.AIReserveParams(ctx)
	if err != nil {
		return nil, err
	}
	fx, err := s.reserveFX(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.contracts.CurrentContracts(ctx)
	if err != nil {
		return nil, err
	}
	today := s.today()
	for _, c := range list {
		if c.Status != contract.StatusCurrent || c.Expired(today) {
			continue
		}
		name := c.SchoolID
		if sc, err := s.schools.FindSchool(ctx, c.SchoolID); err == nil {
			name = sc.Name
		}
		r, ok := p.Reserve(c, fx)
		if !ok {
			out.Unestimated = append(out.Unestimated, name)
			continue
		}
		out.MonthlyMicroUSD += r.MonthlyMicroUSD
		out.MonthlyCents += r.MonthlyCents
		out.Schools = append(out.Schools, ReserveLine{SchoolID: c.SchoolID, SchoolName: name, Package: c.LevelLabel(), AIReserve: r})
	}
	sort.Slice(out.Schools, func(i, j int) bool { return out.Schools[i].MonthlyMicroUSD > out.Schools[j].MonthlyMicroUSD })
	return out, nil
}
