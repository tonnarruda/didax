package app

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/services/school/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Person é quem recebe convite no cadastro da escola (FR-34).
type Person struct {
	Name  string
	Email string
}

// CreateSchoolInput é o POST /backoffice/schools (FR-34).
type CreateSchoolInput struct {
	domain.CreateSchoolInput
	Admin       Person
	Coordinator *Person
}

// InviteResult é um convite emitido no cadastro.
type InviteResult struct {
	Role      string
	Username  string
	Link      string
	ExpiresAt time.Time
}

// InviteError é um convite que falhou: a escola fica, e o convite é refeito
// pela FR-31 da SPEC-002.
// Kind vira o código do envelope de erro no HTTP (UNPROCESSABLE, CONFLICT...).
type InviteError struct {
	Role    string
	Email   string
	Kind    errs.Kind
	Message string
}

// CreateSchoolResult é a resposta 201 da FR-34.
type CreateSchoolResult struct {
	School       domain.School
	AcademicYear domain.AcademicYear
	Invites      []InviteResult
	InviteErrors []InviteError
}

func checkPerson(f *errs.Fields, prefix string, p Person) Person {
	p.Name = strings.Join(strings.Fields(p.Name), " ")
	p.Email = strings.ToLower(strings.TrimSpace(p.Email))
	f.Check(p.Name != "", prefix+".name", errs.ReasonRequired)
	switch {
	case p.Email == "":
		f.Add(prefix+".email", errs.ReasonRequired)
	case !strings.Contains(p.Email, "@"):
		f.Add(prefix+".email", errs.ReasonInvalid)
	}
	return p
}

// CreateSchool cadastra a escola pelo backoffice (FR-34, FR-35): grava a escola
// com o SchoolCreated no outbox (BR-36), cria o ano inicial ACTIVE e convida
// admin e coordenador. Convite que falha não desfaz a escola. A validação de
// tudo que dá para validar aqui vem antes de qualquer escrita; e-mail e nome
// são validados de novo, com as regras completas, pelo identity.
func (s *Service) CreateSchool(ctx context.Context, actorUserID string, in CreateSchoolInput) (CreateSchoolResult, error) {
	now := s.Clock.Now()
	school, err := domain.NormalizeCreateSchool(in.CreateSchoolInput, now)
	var f errs.Fields
	if e, ok := errs.As(err); ok {
		for _, d := range e.Details {
			f.Add(d.Field, d.Reason)
		}
	} else if err != nil {
		return CreateSchoolResult{}, err
	}
	admin := checkPerson(&f, "admin", in.Admin)
	var coord *Person
	if in.Coordinator != nil {
		c := checkPerson(&f, "coordinator", *in.Coordinator)
		f.Check(c.Email == "" || c.Email != admin.Email, "coordinator.email", "duplicate")
		coord = &c
	}
	if err := f.Err(); err != nil {
		return CreateSchoolResult{}, err
	}

	schoolID := s.IDs.NewID()
	payload, err := json.Marshal(schoolapi.SchoolCreated{
		SchoolID: schoolID, SchoolName: school.Name, CreatedByUserID: actorUserID,
		InitialAcademicYear: school.InitialAcademicYear, TeacherSeats: school.TeacherSeats, PlanCode: school.PlanCode,
		AIMonthlyCredits: school.AIMonthlyCredits,
	})
	if err != nil {
		return CreateSchoolResult{}, errs.Wrap(errs.Internal, "", err)
	}
	// O ano vai antes da escola: sem transação, uma falha aqui não deixa nada
	// gravado, e a nova tentativa do backoffice não cria uma escola duplicada.
	// Se a escola falhar (CNPJ repetido), o ano órfão é apagado.
	year, err := domain.NewAcademicYear(s.IDs.NewID(), schoolID, school.InitialAcademicYear, now)
	if err == nil {
		err = year.Activate(false, now)
	}
	if err == nil {
		year, err = s.Repo.InsertAcademicYear(ctx, year)
	}
	if err != nil {
		return CreateSchoolResult{}, err
	}
	created, err := s.Repo.CreateSchool(ctx, domain.School{
		ID: schoolID, Name: school.Name, Document: school.Document, Status: domain.SchoolActive,
		CreatedBy: actorUserID, CreatedAt: now, UpdatedAt: now,
	}, []store.OutboxEvent{{EventID: s.IDs.NewID(), Type: schoolapi.TopicSchoolCreated.Name, Payload: payload, CreatedAt: now}})
	if err != nil {
		if delErr := s.Repo.DeleteAcademicYear(ctx, schoolID, year.ID); delErr != nil {
			s.logger().ErrorContext(ctx, "ano letivo órfão não apagado", "school_id", schoolID, "year_id", year.ID, "err", delErr)
		}
		return CreateSchoolResult{}, err
	}
	res := CreateSchoolResult{School: created, AcademicYear: year}
	s.logger().InfoContext(ctx, "escola criada", "school_id", schoolID, "teacher_seats", school.TeacherSeats,
		"monthly_ai_credits", school.AIMonthlyCredits)

	// Publica já; se falhar, o despachante tenta de novo (BR-36).
	if s.Flusher != nil {
		if _, err := s.Flusher.RunOnce(ctx); err != nil {
			s.logger().WarnContext(ctx, "outbox: publicação imediata falhou", "school_id", schoolID, "err", err)
		}
	}

	people := []struct {
		role string
		p    *Person
	}{{identityapi.RoleSchoolAdmin, &admin}, {identityapi.RoleCoordinator, coord}}
	for _, x := range people {
		if x.p == nil {
			continue
		}
		inv, err := s.Identity.InviteMember(ctx, identityapi.InviteRequest{
			SchoolID: schoolID, Email: x.p.Email, Name: x.p.Name, Role: x.role, InvitedBy: actorUserID,
		})
		if err != nil {
			res.InviteErrors = append(res.InviteErrors, inviteError(x.role, x.p.Email, err))
			s.logger().WarnContext(ctx, "convite do cadastro falhou", "school_id", schoolID, "role", x.role, "err", err)
			continue
		}
		res.Invites = append(res.Invites, InviteResult{Role: x.role, Username: inv.Username, Link: inv.Link, ExpiresAt: inv.ExpiresAt})
	}
	return res, nil
}

func inviteError(role, email string, err error) InviteError {
	e, ok := errs.As(err)
	if !ok || e.Kind == errs.Internal {
		return InviteError{Role: role, Email: email, Kind: errs.Internal, Message: "Erro interno ao convidar."}
	}
	msg := e.Message
	if msg == "" && len(e.Details) > 0 {
		msg = "Dados inválidos: " + e.Details[0].Field
	}
	return InviteError{Role: role, Email: email, Kind: e.Kind, Message: msg}
}

// SchoolSummary é uma linha da listagem do backoffice (FR-36).
type SchoolSummary struct {
	School       domain.School
	Subscription *billingapi.Subscription // nil = sem assinatura (ainda não criada)
	UsedSeats    int
}

// ListSchools é o GET /backoffice/schools (FR-36): escolas por nome, com
// assinatura e vagas usadas, em uma chamada a cada serviço.
func (s *Service) ListSchools(ctx context.Context, f store.SchoolFilter) ([]SchoolSummary, error) {
	if f.Status != "" && f.Status != domain.SchoolActive && f.Status != domain.SchoolSuspended {
		return nil, errs.NewInvalid("status", errs.ReasonNotAllowed)
	}
	schools, err := s.Repo.ListSchools(ctx, f)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(schools))
	for i, sc := range schools {
		ids[i] = sc.ID
	}
	subs := map[string]billingapi.Subscription{}
	used := map[string]int{}
	if len(ids) > 0 && s.Billing != nil {
		if subs, err = s.Billing.GetSubscriptions(ctx, ids); err != nil {
			return nil, err
		}
	}
	if len(ids) > 0 && s.Seats != nil {
		if used, err = s.Seats.UsedTeacherSeats(ctx, ids); err != nil {
			return nil, err
		}
	}
	out := make([]SchoolSummary, len(schools))
	for i, sc := range schools {
		out[i] = SchoolSummary{School: sc, UsedSeats: used[sc.ID]}
		if sub, ok := subs[sc.ID]; ok {
			out[i].Subscription = &sub
		}
	}
	return out, nil
}

// CurrentSchool é o GET /schools/current (FR-37), para qualquer membro.
func (s *Service) CurrentSchool(ctx context.Context, rc reqctx.RequestContext) (domain.School, error) {
	schoolID, err := schoolScope(rc, domain.ActionViewSchool)
	if err != nil {
		return domain.School{}, err
	}
	return s.Repo.SchoolByID(ctx, schoolID)
}

// UpdateCurrentSchool é o PATCH /schools/current (FR-37), só SCHOOL_ADMIN.
func (s *Service) UpdateCurrentSchool(ctx context.Context, rc reqctx.RequestContext, ch domain.SchoolChange) (domain.School, error) {
	schoolID, err := schoolScope(rc, domain.ActionEditSchool)
	if err != nil {
		return domain.School{}, err
	}
	sc, err := s.Repo.SchoolByID(ctx, schoolID)
	if err != nil {
		return domain.School{}, err
	}
	if err := sc.Apply(ch, s.Clock.Now()); err != nil {
		return domain.School{}, err
	}
	if err := s.Repo.UpdateSchool(ctx, sc); err != nil {
		return domain.School{}, err
	}
	return sc, nil
}

// SchoolExists é o SchoolClient.SchoolExists (FR-33).
func (s *Service) SchoolExists(ctx context.Context, schoolID string) (bool, error) {
	return s.Repo.SchoolExists(ctx, schoolID)
}

// SeatsView é o GET /schools/current/seats (FR-55): vagas contratadas, usadas e
// disponíveis (nunca negativo: reduzir abaixo do ocupado é permitido, FR-53).
type SeatsView struct {
	TeacherSeats int
	Used         int
	Available    int
}

// SeatUsage devolve o uso das vagas da escola ativa (SCHOOL_ADMIN, COORDINATOR).
// Sem assinatura ainda (SchoolCreated pendente), as vagas contratadas são zero.
func (s *Service) SeatUsage(ctx context.Context, rc reqctx.RequestContext) (SeatsView, error) {
	schoolID, err := schoolScope(rc, domain.ActionViewSeats)
	if err != nil {
		return SeatsView{}, err
	}
	var u SeatsView
	if s.Billing != nil {
		subs, err := s.Billing.GetSubscriptions(ctx, []string{schoolID})
		if err != nil {
			return SeatsView{}, err
		}
		u.TeacherSeats = subs[schoolID].TeacherSeats
	}
	if s.Seats != nil {
		used, err := s.Seats.UsedTeacherSeats(ctx, []string{schoolID})
		if err != nil {
			return SeatsView{}, err
		}
		u.Used = used[schoolID]
	}
	u.Available = max(0, u.TeacherSeats-u.Used)
	return u, nil
}
