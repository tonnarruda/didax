package backoffice

import (
	"context"
	"fmt"
	"sort"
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
// estimado, com o custo do professor conforme o plano (o Core não tem
// materiais nem quiz). O Letramento fica fora: é pago pelo pacote.

// KindAIReserve guarda os parâmetros (um registro só).
const KindAIReserve = "ai_reserve_params"

const aiReserveID = "default"

// AIReserveParams são os parâmetros editáveis no backoffice.
type AIReserveParams struct {
	// CorrectionPerStudentCents: correção em uso pesado por aluno/mês (R$ 0,25).
	CorrectionPerStudentCents int64 `json:"correction_per_student_cents"`
	// TeacherCents: planejamento de um professor de uso alto por mês, por
	// nível (Core R$ 2,15; Gestão R$ 3,00, já com a folga de 50%).
	TeacherCents map[string]int64 `json:"teacher_cents"`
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
		TeacherCents:              map[string]int64{school.PackageCore: 215, school.PackageGestao: 300},
		StudentsPerTeacher:        20,
	}
}

// Validate confere os parâmetros.
func (p AIReserveParams) Validate() error {
	var fe []lessonplan.FieldError
	if p.CorrectionPerStudentCents < 0 || p.CorrectionPerStudentCents > 100_000 {
		fe = append(fe, lessonplan.FieldError{Field: "correction_per_student_cents", Reason: "out_of_range"})
	}
	for _, pkg := range school.PackageNames() {
		if v := p.TeacherCents[pkg]; v < 0 || v > 1_000_000 {
			fe = append(fe, lessonplan.FieldError{Field: "teacher_cents." + pkg, Reason: "out_of_range"})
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
	if c.Students <= 0 || brlPerUSDCents <= 0 {
		return AIReserve{}, false
	}
	r := AIReserve{Students: c.Students, BRLPerUSDCents: brlPerUSDCents}
	r.TeachersEstimated = (c.Students + p.StudentsPerTeacher - 1) / p.StudentsPerTeacher
	r.CorrectionCents = int64(c.Students) * p.CorrectionPerStudentCents
	r.PlanningCents = int64(r.TeachersEstimated) * p.TeacherCents[c.Package]
	r.MonthlyCents = r.CorrectionCents + r.PlanningCents
	// centavos de real ÷ centavos por dólar = dólares; × 1e6 = micro-dólares.
	r.MonthlyMicroUSD = (r.MonthlyCents*1_000_000 + brlPerUSDCents/2) / brlPerUSDCents
	r.TermMicroUSD = r.MonthlyMicroUSD * int64(max(c.Months(), 1))
	return r, true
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
	if got.TeacherCents == nil {
		got.TeacherCents = map[string]int64{}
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
	return p, s.record(ctx, operator.ActionAIReserve, "", aiReserveID, fmt.Sprintf(
		"correção %s/aluno; professor Core %s, Gestão %s; 1 professor a cada %d alunos",
		brl(p.CorrectionPerStudentCents), brl(p.TeacherCents[school.PackageCore]), brl(p.TeacherCents[school.PackageGestao]), p.StudentsPerTeacher))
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
		out.Schools = append(out.Schools, ReserveLine{SchoolID: c.SchoolID, SchoolName: name, Package: c.Package, AIReserve: r})
	}
	sort.Slice(out.Schools, func(i, j int) bool { return out.Schools[i].MonthlyMicroUSD > out.Schools[j].MonthlyMicroUSD })
	return out, nil
}
