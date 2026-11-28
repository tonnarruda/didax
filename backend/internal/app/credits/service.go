// Package credits cobra a IA em créditos da escola (SPEC-018): reserva antes
// da chamada, devolve na falha e libera pacotes extras.
//
// A ordem das escritas é o que dispensa transação: primeiro o $inc atômico na
// origem (franquia ou pacote), depois a linha do extrato. Se a linha não pode
// ser gravada, o débito é desfeito e a ação não segue (nunca há chamada à IA
// sem extrato).
package credits

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// maxUnits limita as unidades de uma ação (arquivos da correção por foto).
const maxUnits = 200

// Service é o caso de uso dos créditos de IA.
type Service struct {
	schools  ports.SchoolRepository
	teachers ports.TeacherDirectory
	store    ports.CreditStore
	clock    sys.Clock
	ids      sys.IDGen
	log      *slog.Logger
}

// New monta o serviço. log pode ser nil.
func New(schools ports.SchoolRepository, teachers ports.TeacherDirectory, store ports.CreditStore, clock sys.Clock, ids sys.IDGen, log *slog.Logger) *Service {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Service{schools: schools, teachers: teachers, store: store, clock: clock, ids: ids, log: log}
}

// ReserveInput é uma ação de IA a cobrar.
type ReserveInput struct {
	TenantID string
	UserID   string
	Feature  usage.Feature
	// Units multiplica o peso (arquivos da correção por foto). Zero vale 1.
	Units int
	// Key é a chave de idempotência da ação: a mesma chave nunca debita duas vezes.
	Key string
}

// Reservation é o débito de uma ação, guardado para a devolução (CR-07).
type Reservation struct {
	Key      string
	TenantID string
	UserID   string
	Period   string
	Feature  usage.Feature
	Credits  int
	Source   string
	// Overage indica escola em modo sombra sem saldo: nada foi descontado.
	Overage bool
}

// Reserve cobra a ação antes da chamada à IA (CR-06). Ordem: franquia do mês
// (com qualquer saldo, a ação inteira sai dela); senão o pacote válido que
// vence primeiro e cobre a ação inteira. Sem saldo: AIQuotaExhausted no modo
// ativo; no modo sombra, linha "overage" e a ação segue.
func (s *Service) Reserve(ctx context.Context, in ReserveInput) (Reservation, error) {
	weight, ok := credits.Weight(in.Feature)
	if !ok {
		return Reservation{}, lessonplan.Internal("funcionalidade de IA sem peso de créditos: "+string(in.Feature), nil)
	}
	units := in.Units
	if units == 0 {
		units = 1
	}
	if units < 0 || units > maxUnits {
		return Reservation{}, lessonplan.Invalid("quantidade inválida para cobrança de créditos",
			lessonplan.FieldError{Field: "units", Reason: "out_of_range"})
	}
	if strings.TrimSpace(in.TenantID) == "" || strings.TrimSpace(in.Key) == "" {
		return Reservation{}, lessonplan.Internal("reserva de créditos sem escola ou chave", nil)
	}
	if prev, err := s.store.FindCreditEntry(ctx, in.Key); err == nil {
		return reservationFrom(*prev), nil
	} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return Reservation{}, err
	}

	sch, err := s.schools.FindSchool(ctx, in.TenantID)
	if err != nil {
		return Reservation{}, err
	}
	perTeacher, mode := sch.Credits()
	now := s.clock.Now()
	period, err := s.syncPeriod(ctx, in.TenantID, perTeacher)
	if err != nil {
		return Reservation{}, err
	}
	res := Reservation{
		Key: in.Key, TenantID: in.TenantID, UserID: in.UserID, Period: period.Period,
		Feature: in.Feature, Credits: weight * units,
	}

	res.Source, err = s.debit(ctx, res)
	if err != nil {
		return Reservation{}, err
	}
	kind := credits.KindDebit
	if res.Source == "" {
		if mode == school.CreditsActive {
			return Reservation{}, lessonplan.AIQuotaExhausted()
		}
		res.Source, res.Overage, kind = credits.SourceOverage, true, credits.KindOverage
	}

	entry := credits.Entry{
		ID: res.Key, TenantID: res.TenantID, UserID: res.UserID, Period: res.Period, Kind: kind,
		Feature: res.Feature, Credits: res.Credits, Source: res.Source,
		WeightsVersion: credits.WeightsVersion, At: now,
	}
	if err := s.store.InsertCreditEntry(ctx, entry); err != nil {
		// Sem linha no extrato, o débito não existe: desfaz e não segue.
		s.undo(ctx, res, res.Credits)
		if errors.Is(err, ports.ErrCreditEntryExists) {
			prev, ferr := s.store.FindCreditEntry(ctx, res.Key)
			if ferr != nil {
				return Reservation{}, ferr
			}
			return reservationFrom(*prev), nil
		}
		return Reservation{}, lessonplan.AIUnavailable(err)
	}
	return res, nil
}

// debit tenta a franquia e depois os pacotes. Devolve a origem, ou "" sem saldo.
func (s *Service) debit(ctx context.Context, res Reservation) (string, error) {
	ok, err := s.store.DebitAllowance(ctx, res.TenantID, res.Period, res.Credits)
	if err != nil {
		return "", err
	}
	if ok {
		return credits.SourceAllowance, nil
	}
	grants, err := s.store.ListCreditGrants(ctx, res.TenantID)
	if err != nil {
		return "", err
	}
	now := s.clock.Now()
	for _, g := range grants {
		if !g.Usable(now) || g.Remaining < res.Credits {
			continue
		}
		ok, err := s.store.DebitGrant(ctx, g.ID, res.Credits, now)
		if err != nil {
			return "", err
		}
		if ok {
			return credits.GrantSource(g.ID), nil
		}
	}
	return "", nil
}

// undo devolve amount à origem da reserva. Falha aqui fica no log: o extrato
// é a referência para conciliar.
func (s *Service) undo(ctx context.Context, res Reservation, amount int) {
	var err error
	switch id := credits.GrantID(res.Source); {
	case res.Source == credits.SourceAllowance:
		err = s.store.CreditAllowance(ctx, res.TenantID, res.Period, amount)
	case id != "":
		err = s.store.CreditGrant(ctx, id, amount)
	}
	if err != nil {
		s.log.ErrorContext(ctx, "créditos: devolução à origem falhou",
			slog.String("tenant", res.TenantID), slog.String("key", res.Key),
			slog.String("source", res.Source), slog.Int("credits", amount), slog.String("error", err.Error()))
	}
}

// Refund devolve amount créditos da reserva (CR-07). tag separa devoluções
// parciais da mesma ação (um arquivo da correção por foto); vazio devolve a
// ação inteira. Idempotente: a mesma tag não devolve duas vezes.
func (s *Service) Refund(ctx context.Context, res Reservation, amount int, tag string) error {
	if amount < 1 || amount > res.Credits {
		return lessonplan.Internal("devolução de créditos fora do valor reservado", nil)
	}
	id := res.Key + ":refund"
	if tag != "" {
		id += ":" + tag
	}
	entry := credits.Entry{
		ID: id, TenantID: res.TenantID, UserID: res.UserID, Period: res.Period, Kind: credits.KindRefund,
		Feature: res.Feature, Credits: amount, Source: res.Source,
		WeightsVersion: credits.WeightsVersion, At: s.clock.Now(),
	}
	if err := s.store.InsertCreditEntry(ctx, entry); err != nil {
		if errors.Is(err, ports.ErrCreditEntryExists) {
			return nil
		}
		return err
	}
	s.undo(ctx, res, amount)
	return nil
}

// GrantInput é uma liberação de créditos pelo operador (CR-10).
type GrantInput struct {
	TenantID   string
	Credits    int
	Reason     credits.Reason
	Note       string
	OperatorID string
}

// Grant libera um pacote de créditos para a escola, válido por 12 meses.
func (s *Service) Grant(ctx context.Context, in GrantInput) (credits.Grant, error) {
	if _, err := s.schools.FindSchool(ctx, in.TenantID); err != nil {
		return credits.Grant{}, err
	}
	now := s.clock.Now()
	g, err := credits.NewGrant(s.ids.NewID("grt"), in.TenantID, in.Credits, in.Reason, strings.TrimSpace(in.Note), in.OperatorID, now)
	if err != nil {
		return credits.Grant{}, err
	}
	if err := s.store.InsertCreditGrant(ctx, g); err != nil {
		return credits.Grant{}, err
	}
	entry := credits.Entry{
		ID: "grant:" + g.ID, TenantID: g.TenantID, Period: credits.Period(now), Kind: credits.KindGrant,
		Credits: g.Credits, Source: credits.GrantSource(g.ID), Reason: g.Reason, Note: g.Note,
		OperatorID: g.OperatorID, At: now,
	}
	if err := s.store.InsertCreditEntry(ctx, entry); err != nil && !errors.Is(err, ports.ErrCreditEntryExists) {
		return credits.Grant{}, err
	}
	return g, nil
}

// Balance é o saldo de créditos da escola no mês corrente (base de CR-11).
type Balance struct {
	Period     string
	Mode       school.CreditsMode
	PerTeacher int
	Teachers   int
	Allowance  int
	Used       int
	// Grants são os pacotes ainda utilizáveis, o que vence primeiro antes.
	Grants []credits.Grant
	// Available = o que sobra da franquia + saldo dos pacotes utilizáveis.
	Available int
	// Blocked indica que a IA está bloqueada: modo ativo sem saldo.
	Blocked bool
}

// Balance calcula o saldo do mês corrente.
func (s *Service) Balance(ctx context.Context, tenantID string) (Balance, error) {
	sch, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil {
		return Balance{}, err
	}
	perTeacher, mode := sch.Credits()
	p, err := s.syncPeriod(ctx, tenantID, perTeacher)
	if err != nil {
		return Balance{}, err
	}
	all, err := s.store.ListCreditGrants(ctx, tenantID)
	if err != nil {
		return Balance{}, err
	}
	now := s.clock.Now()
	b := Balance{
		Period: p.Period, Mode: mode, PerTeacher: p.PerTeacher, Teachers: len(p.Teachers),
		Allowance: p.Allowance, Used: p.Used, Grants: []credits.Grant{}, Available: p.Remaining(),
	}
	for _, g := range all {
		if g.Usable(now) {
			b.Grants = append(b.Grants, g)
			b.Available += g.Remaining
		}
	}
	b.Blocked = mode == school.CreditsActive && b.Available == 0
	return b, nil
}

// Entries devolve o extrato da escola, mais recente primeiro.
func (s *Service) Entries(ctx context.Context, tenantID string, limit int) ([]credits.Entry, error) {
	return s.store.ListCreditEntries(ctx, tenantID, limit)
}

// syncPeriod garante o período corrente e une os professores ativos de agora.
// Contar a cada consulta dispensa ganchos na ativação de usuário: professor
// novo entra na próxima cobrança; quem sai continua no conjunto do mês (CR-04).
func (s *Service) syncPeriod(ctx context.Context, tenantID string, perTeacher int) (credits.PeriodState, error) {
	ids, err := s.teachers.ActiveTeacherIDs(ctx, tenantID)
	if err != nil {
		return credits.PeriodState{}, err
	}
	now := s.clock.Now()
	return s.store.SyncCreditPeriod(ctx, tenantID, credits.Period(now), perTeacher, ids, now)
}

func reservationFrom(e credits.Entry) Reservation {
	return Reservation{
		Key: e.ID, TenantID: e.TenantID, UserID: e.UserID, Period: e.Period, Feature: e.Feature,
		Credits: e.Credits, Source: e.Source, Overage: e.Kind == credits.KindOverage,
	}
}
