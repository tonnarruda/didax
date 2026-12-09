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
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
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
	users    ports.UserDirectory        // opcional: nomes no consumo por usuário
	caps     ports.TeacherCapStore      // opcional: teto mensal por professor (CR-18)
	display  ports.DisplayNameDirectory // opcional: nome de exibição das configurações
	weights  ports.CreditWeightsStore   // opcional: tabela de pesos editável (CR-21)

	wmu     sync.Mutex
	wcache  *credits.WeightTable
	wloaded time.Time
}

// WithTeacherCaps liga o teto mensal por professor definido pela coordenação.
// Precisa de WithUsers para saber quem é professor.
func (s *Service) WithTeacherCaps(caps ports.TeacherCapStore) *Service {
	s.caps = caps
	return s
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
	// UnitWeight é o peso de uma unidade na tabela que cobrou a ação: a
	// devolução por arquivo usa ele, não a tabela de agora (CR-21). Zero numa
	// reserva remontada do extrato (repetição da mesma chave).
	UnitWeight int
	// WeightsVersion é a versão da tabela que cobrou a ação.
	WeightsVersion string
	Key            string
	TenantID       string
	UserID         string
	Period         string
	Feature        usage.Feature
	Credits        int
	Source         string
	// Overage indica escola em modo sombra sem saldo: nada foi descontado.
	Overage bool
	// UserCounted indica que o uso do usuário no mês também foi somado (CR-18).
	UserCounted bool
	// BlockUses e BlockSize: ação cobrada por bloco (correções). BlockUses são
	// os usos desta ação somados ao contador do professor no mês; Credits pode
	// ser 0 quando o bloco já estava aberto.
	BlockUses int
	BlockSize int
}

// Reserve cobra a ação antes da chamada à IA (CR-06). A ação só passa se uma
// origem cobrir o custo inteiro: a franquia do mês; senão o pacote válido que
// vence primeiro e cobre a ação. No modo ativo, sem saldo nenhum dá
// AIQuotaExhausted e saldo menor que o custo dá AICreditsInsufficient; no modo
// sombra, linha "overage" e a ação segue.
func (s *Service) Reserve(ctx context.Context, in ReserveInput) (Reservation, error) {
	table, err := s.CurrentWeights(ctx)
	if err != nil {
		return Reservation{}, err
	}
	weight, ok := table.Weight(in.Feature)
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
	if prev, err := s.store.FindCreditEntry(ctx, in.TenantID, in.Key); err == nil {
		// Repetição da mesma ação: devolve a reserva original, com o peso
		// por unidade da tabela que cobrou (não o de agora).
		res := s.reservationFrom(*prev)
		res.UnitWeight = prev.Credits / units
		return res, nil
	} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return Reservation{}, err
	}

	sch, err := s.schools.FindSchool(ctx, in.TenantID)
	if err != nil {
		return Reservation{}, err
	}
	monthly, mode := sch.Credits()
	now := s.clock.Now()
	period, err := s.syncPeriod(ctx, in.TenantID, monthly)
	if err != nil {
		return Reservation{}, err
	}
	res := Reservation{
		Key: in.Key, TenantID: in.TenantID, UserID: in.UserID, Period: period.Period,
		Feature: in.Feature, Credits: weight * units,
		UnitWeight: weight, WeightsVersion: table.Version,
	}

	// Cobrança por bloco (correções): o uso entra no contador do professor no
	// mês e só paga quando abre um bloco novo.
	if size := credits.BlockSize(in.Feature); size > 1 && in.UserID != "" {
		after, err := s.store.AddBlockUses(ctx, in.TenantID, res.Period, in.UserID, in.Feature, units)
		if err != nil {
			return Reservation{}, err
		}
		res.BlockUses, res.BlockSize = units, size
		blocks := credits.BlocksOpened(after-units, after, size)
		if blocks <= 0 {
			res.Credits = 0
			return res, nil
		}
		res.Credits = weight * blocks
	}
	charged, err := s.charge(ctx, res, monthly, mode, period, now)
	if err != nil && res.BlockUses > 0 {
		// Sem cobrança, o uso não conta para o bloco.
		_, _ = s.store.AddBlockUses(context.WithoutCancel(ctx), res.TenantID, res.Period, res.UserID, res.Feature, -res.BlockUses)
	}
	return charged, err
}

// charge debita a reserva: teto do professor, franquia ou pacote, e a linha do
// extrato (CR-06, CR-18).
func (s *Service) charge(ctx context.Context, res Reservation, monthly int, mode school.CreditsMode, period credits.PeriodState, now time.Time) (Reservation, error) {
	var err error
	// Teto do professor antes da franquia (CR-18): cota automática (ou limite
	// menor) mais o extra do mês. O que passa da base sai só dos pacotes, para
	// o extra de um professor não comer a cota dos outros.
	packagesOnly := false
	if s.caps != nil && res.UserID != "" {
		tc, err := s.teacherCap(ctx, res.TenantID, res.UserID, monthly, res.Period)
		if err != nil {
			return Reservation{}, err
		}
		if tc != nil {
			limit := enforcedLimit(*tc, mode)
			ok, used, err := s.caps.DebitUserPeriod(ctx, res.TenantID, res.Period, res.UserID, res.Credits, limit)
			if err != nil {
				return Reservation{}, err
			}
			if !ok {
				return Reservation{}, s.teacherRefusal(ctx, res.TenantID, res.Period, res.UserID, *limit, res.Credits)
			}
			res.UserCounted = true
			// A parte da ação que passa da base sai dos pacotes; como a ação
			// sai inteira de uma origem, basta passar da base para ir aos pacotes.
			packagesOnly = limit != nil && used > tc.Franchise()
		}
	}

	res.Source, err = s.debit(ctx, res, packagesOnly)
	if err != nil {
		s.undo(ctx, res, res.Credits)
		return Reservation{}, err
	}
	kind := credits.KindDebit
	if res.Source == "" {
		if mode == school.CreditsActive {
			s.undo(ctx, res, res.Credits)
			return Reservation{}, s.schoolRefusal(ctx, res, period.Remaining(), packagesOnly)
		}
		res.Source, res.Overage, kind = credits.SourceOverage, true, credits.KindOverage
	}

	entry := credits.Entry{
		ID: res.Key, TenantID: res.TenantID, UserID: res.UserID, Period: res.Period, Kind: kind,
		Feature: res.Feature, Credits: res.Credits, Source: res.Source,
		WeightsVersion: res.WeightsVersion, At: now,
	}
	if err := s.store.InsertCreditEntry(ctx, entry); err != nil {
		// Sem linha no extrato, o débito não existe: desfaz e não segue.
		s.undo(ctx, res, res.Credits)
		if errors.Is(err, ports.ErrCreditEntryExists) {
			prev, ferr := s.store.FindCreditEntry(ctx, res.TenantID, res.Key)
			if ferr != nil {
				return Reservation{}, ferr
			}
			return s.reservationFrom(*prev), nil
		}
		return Reservation{}, lessonplan.AIUnavailable(err)
	}
	return res, nil
}

// debit tenta a franquia e depois os pacotes; packagesOnly pula a franquia
// (gasto do extra do professor). Devolve a origem, ou "" sem saldo.
func (s *Service) debit(ctx context.Context, res Reservation, packagesOnly bool) (string, error) {
	if !packagesOnly {
		ok, err := s.store.DebitAllowance(ctx, res.TenantID, res.Period, res.Credits)
		if err != nil {
			return "", err
		}
		if ok {
			return credits.SourceAllowance, nil
		}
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
		ok, err := s.store.DebitGrant(ctx, res.TenantID, g.ID, res.Credits, now)
		if err != nil {
			return "", err
		}
		if ok {
			return credits.GrantSource(g.ID), nil
		}
	}
	return "", nil
}

// teacherRefusal explica por que o teto do professor recusou a ação: teto
// atingido ou sobra menor que o custo.
func (s *Service) teacherRefusal(ctx context.Context, tenantID, period, userID string, limit, cost int) error {
	used, err := s.caps.UserPeriodUsed(ctx, tenantID, period, userID)
	if err != nil {
		return lessonplan.AITeacherLimitReached()
	}
	if left := limit - used; left > 0 {
		return lessonplan.AICreditsInsufficient(left, cost)
	}
	return lessonplan.AITeacherLimitReached()
}

// schoolRefusal explica por que a escola recusou a ação. O disponível é o
// maior valor que uma origem sozinha cobre (franquia ou um pacote), porque a
// ação sai inteira de uma origem só.
// allowanceLeft é a sobra da franquia lida antes do débito.
func (s *Service) schoolRefusal(ctx context.Context, res Reservation, allowanceLeft int, packagesOnly bool) error {
	best := 0
	if !packagesOnly {
		best = max(allowanceLeft, 0)
	}
	if grants, err := s.store.ListCreditGrants(ctx, res.TenantID); err == nil {
		now := s.clock.Now()
		for _, g := range grants {
			if g.Usable(now) {
				best = max(best, g.Remaining)
			}
		}
	}
	if best > 0 {
		return lessonplan.AICreditsInsufficient(best, res.Credits)
	}
	return lessonplan.AIQuotaExhausted()
}

// undo devolve amount à origem da reserva e ao uso do professor. Falha aqui
// fica no log: o extrato é a referência para conciliar.
func (s *Service) undo(ctx context.Context, res Reservation, amount int) {
	if res.UserCounted && s.caps != nil {
		if err := s.caps.CreditUserPeriod(ctx, res.TenantID, res.Period, res.UserID, amount); err != nil {
			s.log.ErrorContext(ctx, "créditos: devolução ao uso do professor falhou",
				slog.String("tenant", res.TenantID), slog.String("key", res.Key), slog.String("error", err.Error()))
		}
	}
	var err error
	switch id := credits.GrantID(res.Source); {
	case res.Source == credits.SourceAllowance:
		err = s.store.CreditAllowance(ctx, res.TenantID, res.Period, amount)
	case id != "":
		err = s.store.CreditGrant(ctx, res.TenantID, id, amount)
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
	version := res.WeightsVersion
	if version == "" {
		version = credits.WeightsVersion // reserva anterior à versão no extrato
	}
	entry := credits.Entry{
		ID: id, TenantID: res.TenantID, UserID: res.UserID, Period: res.Period, Kind: credits.KindRefund,
		Feature: res.Feature, Credits: amount, Source: res.Source,
		WeightsVersion: version, At: s.clock.Now(),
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

// ReleaseBlockUses tira do contador do professor units usos de uma ação
// cobrada por bloco que falhou e devolve quantos créditos isso libera: o peso
// de cada bloco que deixou de existir. Bloco ainda usado por outra ação fica.
func (s *Service) ReleaseBlockUses(ctx context.Context, res Reservation, units int) (int, error) {
	if res.BlockSize <= 1 || units < 1 {
		return 0, nil
	}
	after, err := s.store.AddBlockUses(ctx, res.TenantID, res.Period, res.UserID, res.Feature, -units)
	if err != nil {
		return 0, err
	}
	return credits.BlocksOpened(after, after+units, res.BlockSize) * res.UnitWeight, nil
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
	Period    string
	Mode      school.CreditsMode
	Allowance int // franquia mensal da escola
	Used      int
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
	monthly, mode := sch.Credits()
	p, err := s.syncPeriod(ctx, tenantID, monthly)
	if err != nil {
		return Balance{}, err
	}
	all, err := s.store.ListCreditGrants(ctx, tenantID)
	if err != nil {
		return Balance{}, err
	}
	now := s.clock.Now()
	b := Balance{
		Period: p.Period, Mode: mode,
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

// syncPeriod garante o período corrente com a franquia atual da escola. A
// escola é a única fonte da franquia: salvar a configuração é uma escrita só
// e vale no mês corrente, a partir da próxima consulta ou débito (CR-04).
func (s *Service) syncPeriod(ctx context.Context, tenantID string, monthly int) (credits.PeriodState, error) {
	now := s.clock.Now()
	return s.store.SyncCreditPeriod(ctx, tenantID, credits.Period(now), monthly, now)
}

func (s *Service) reservationFrom(e credits.Entry) Reservation {
	return Reservation{
		Key: e.ID, TenantID: e.TenantID, UserID: e.UserID, Period: e.Period, Feature: e.Feature,
		Credits: e.Credits, Source: e.Source, Overage: e.Kind == credits.KindOverage,
		WeightsVersion: e.WeightsVersion,
		// Com teto ligado, toda reserva com usuário soma o uso dele (CR-18).
		UserCounted: s.caps != nil && e.UserID != "",
	}
}

// teacherCaps lê os tetos da escola. Na primeira leitura depois da regra de
// divisão, grava os professores ativos de hoje como a turma que divide a
// franquia: ninguém que já estava perde crédito, e quem entrar depois fica
// fora até a coordenação liberar.
func (s *Service) teacherCaps(ctx context.Context, tenantID string) (credits.TeacherCaps, []string, error) {
	ids, err := s.teachers.ActiveTeacherIDs(ctx, tenantID)
	if err != nil {
		return credits.TeacherCaps{}, nil, err
	}
	if s.caps == nil {
		return credits.TeacherCaps{}, ids, nil
	}
	caps, err := s.caps.TeacherCaps(ctx, tenantID)
	if err != nil || caps.MembersSet {
		return caps, ids, err
	}
	if err := s.caps.InitTeacherMembers(ctx, tenantID, ids); err != nil {
		return credits.TeacherCaps{}, nil, err
	}
	caps, err = s.caps.TeacherCaps(ctx, tenantID)
	return caps, ids, err
}

// quota calcula a cota automática da escola: franquia ÷ professores ativos
// que dividem a franquia.
func (s *Service) quota(ctx context.Context, tenantID string, monthly int) (quota, teachers int, caps credits.TeacherCaps, err error) {
	caps, ids, err := s.teacherCaps(ctx, tenantID)
	if err != nil {
		return 0, 0, caps, err
	}
	n := caps.SplitCount(ids)
	return credits.Quota(monthly, n), n, caps, nil
}

// teacherCap devolve o teto do professor no período, ou nil se o usuário não
// é professor da escola (coordenação e administração não têm teto).
func (s *Service) teacherCap(ctx context.Context, tenantID, userID string, monthly int, period string) (*credits.TeacherCap, error) {
	if s.users == nil {
		return nil, nil
	}
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil || u.TenantID != tenantID || u.Role != lessonplan.RoleProfessor {
		return nil, nil
	}
	q, _, caps, err := s.quota(ctx, tenantID, monthly)
	if err != nil {
		return nil, err
	}
	tc := caps.For(userID, q, period)
	return &tc, nil
}

// enforcedLimit é o teto que bloqueia. No modo ativo, sempre base + extra. No
// modo sombra a cota automática só registra (ela vem da cobrança, que não
// bloqueia); o limite menor da coordenação bloqueia nos dois modos.
func enforcedLimit(tc credits.TeacherCap, mode school.CreditsMode) *int {
	// Fora da divisão, a base zero também é cobrança: no piloto só registra.
	if mode != school.CreditsActive && tc.Source != credits.CapSourceIndividual {
		return nil
	}
	t := tc.Total()
	return &t
}

// TeacherStatus é a situação do professor contra o próprio teto (CR-18).
type TeacherStatus struct {
	Cap     *int // teto que bloqueia (base + extra); nil = não bloqueia (sombra)
	Source  string
	Base    int // cota automática ou limite menor
	Moved   int // saldo das transferências do mês (+ recebeu, − enviou)
	Extra   int // crédito extra do mês, gasto dos pacotes
	Used    int
	Blocked bool
}

// TeacherStatus devolve o teto e o uso do mês do usuário.
func (s *Service) TeacherStatus(ctx context.Context, tenantID, userID string) (TeacherStatus, error) {
	if s.caps == nil {
		return TeacherStatus{}, nil
	}
	period := credits.Period(s.clock.Now())
	used, err := s.caps.UserPeriodUsed(ctx, tenantID, period, userID)
	if err != nil {
		return TeacherStatus{}, err
	}
	sch, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil {
		return TeacherStatus{}, err
	}
	monthly, mode := sch.Credits()
	tc, err := s.teacherCap(ctx, tenantID, userID, monthly, period)
	if err != nil || tc == nil {
		return TeacherStatus{Used: used}, err
	}
	limit := enforcedLimit(*tc, mode)
	return TeacherStatus{Cap: limit, Source: tc.Source, Base: tc.Base, Moved: tc.Moved, Extra: tc.Extra, Used: used,
		Blocked: limit != nil && used >= *limit}, nil
}

// Modos do teto de um professor.
const (
	CapModeAuto    = "automatico" // entra (ou volta) na divisão, com a cota automática
	CapModeValue   = "valor"      // entra na divisão com um limite menor que a cota
	CapModePending = "aguardando" // fora da divisão: cota zero, só crédito extra
)

// teacherOf confere que userID é professor da escola.
func (s *Service) teacherOf(ctx context.Context, tenantID, userID string) error {
	if s.caps == nil || s.users == nil {
		return lessonplan.Internal("teto por professor não configurado", nil)
	}
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil || u.TenantID != tenantID {
		return lessonplan.NotFound("professor não encontrado")
	}
	if u.Role != lessonplan.RoleProfessor {
		return lessonplan.Invalid("só professores têm teto de IA",
			lessonplan.FieldError{Field: "user_id", Reason: "not_a_teacher"})
	}
	return nil
}

// SetTeacherCap define o teto de um professor (CR-18). automatico e valor
// põem o professor na divisão da franquia: é assim que a coordenação libera a
// cota de quem entrou depois, sabendo que a cota de todos é redividida.
// aguardando tira o professor da divisão.
func (s *Service) SetTeacherCap(ctx context.Context, tenantID, by, userID, mode string, value int) error {
	if err := s.teacherOf(ctx, tenantID, userID); err != nil {
		return err
	}
	sch, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil {
		return err
	}
	monthly, _ := sch.Credits()
	// Também inicializa a lista de quem divide a franquia antes de mexer nela.
	q, n, caps, err := s.quota(ctx, tenantID, monthly)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	var override *credits.CapOverride
	switch mode {
	case CapModePending:
		if err := s.caps.SetTeacherCap(ctx, tenantID, userID, nil, by, now); err != nil {
			return err
		}
		return s.caps.SetTeacherMember(ctx, tenantID, userID, false, by, now)
	case CapModeAuto:
	case CapModeValue:
		if err := credits.ValidCap(value); err != nil {
			return err
		}
		// Quem ainda não divide a franquia entra nela: a cota dele é a que
		// fica depois de redividir.
		if !caps.InSplit(userID) {
			q = credits.Quota(monthly, n+1)
		}
		if value > q {
			return lessonplan.Invalid(fmt.Sprintf("o limite não pode passar da cota automática de %d créditos; para dar mais, libere crédito extra", q),
				lessonplan.FieldError{Field: "cap", Reason: "above_quota"})
		}
		override = &credits.CapOverride{Value: value}
	default:
		return lessonplan.Invalid("modo do teto inválido: use automatico, valor ou aguardando",
			lessonplan.FieldError{Field: "mode", Reason: "invalid"})
	}
	if err := s.caps.SetTeacherCap(ctx, tenantID, userID, override, by, now); err != nil {
		return err
	}
	return s.caps.SetTeacherMember(ctx, tenantID, userID, true, by, now)
}

// SetTeacherExtra libera crédito extra para o professor no mês corrente, gasto
// só dos pacotes da escola (CR-18). Zero remove. Não reserva o pacote: o
// extra é teto, e o pacote pode acabar antes se outros também o usarem.
func (s *Service) SetTeacherExtra(ctx context.Context, tenantID, by, userID string, amount int) error {
	if err := s.teacherOf(ctx, tenantID, userID); err != nil {
		return err
	}
	if err := credits.ValidCap(amount); err != nil {
		return err
	}
	now := s.clock.Now()
	if amount == 0 {
		return s.caps.SetTeacherExtra(ctx, tenantID, userID, nil, by, now)
	}
	grants, err := s.store.ListCreditGrants(ctx, tenantID)
	if err != nil {
		return err
	}
	if avail := packagesAvailable(grants, now); amount > avail {
		return lessonplan.Invalid(fmt.Sprintf("a escola tem %d créditos em pacotes extras; peça ao Didax um pacote para liberar mais", avail),
			lessonplan.FieldError{Field: "credits", Reason: "above_packages"})
	}
	return s.caps.SetTeacherExtra(ctx, tenantID, userID, &credits.Extra{Period: credits.Period(now), Credits: amount}, by, now)
}

// TransferTeacherCredits passa amount créditos da cota de from para to, só
// no mês corrente (CR-19). Sai da parte de franquia que from ainda não gastou:
// o extra dos pacotes não se transfere. A franquia da escola não muda.
func (s *Service) TransferTeacherCredits(ctx context.Context, tenantID, by, from, to string, amount int) error {
	if from == to {
		return lessonplan.Invalid("escolha professores diferentes para a transferência",
			lessonplan.FieldError{Field: "to", Reason: "same_teacher"})
	}
	for _, id := range []string{from, to} {
		if err := s.teacherOf(ctx, tenantID, id); err != nil {
			return err
		}
	}
	if amount < 1 || amount > credits.MaxTeacherCap {
		return lessonplan.Invalid("a quantidade deve ficar entre 1 e 100.000 créditos",
			lessonplan.FieldError{Field: "credits", Reason: "out_of_range"})
	}
	sch, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil {
		return err
	}
	monthly, _ := sch.Credits()
	caps, ids, err := s.teacherCaps(ctx, tenantID)
	if err != nil {
		return err
	}
	q := credits.Quota(monthly, caps.SplitCount(ids))
	if !slices.Contains(ids, from) || !slices.Contains(ids, to) {
		return lessonplan.Invalid("só professores ativos participam de transferência",
			lessonplan.FieldError{Field: "user_id", Reason: "inactive"})
	}
	now := s.clock.Now()
	period := credits.Period(now)
	used, err := s.caps.UserPeriodUsed(ctx, tenantID, period, from)
	if err != nil {
		return err
	}
	tc := caps.For(from, q, period)
	if free := max(tc.Franchise()-used, 0); amount > free {
		return lessonplan.Invalid(fmt.Sprintf("o professor tem só %d créditos da cota sem uso neste mês", free),
			lessonplan.FieldError{Field: "credits", Reason: "above_unused"})
	}
	ok, err := s.caps.TransferTeacherCredits(ctx, tenantID, credits.Transfer{
		Period: period, From: from, To: to, Credits: amount, By: by, At: now,
	}, tc.Moved)
	if err != nil {
		return err
	}
	if !ok {
		return lessonplan.Conflict("os créditos desse professor mudaram enquanto você transferia; confira e tente de novo")
	}
	return nil
}

// TransferRecord é uma transferência no histórico, com os nomes de quem
// enviou, de quem recebeu e de quem fez.
type TransferRecord struct {
	credits.Transfer
	FromName, ToName, ByName string
}

// maxTransferHistory é quantas transferências o histórico mostra.
const maxTransferHistory = 200

// TransferHistory devolve as últimas transferências da escola, a mais
// recente primeiro, com os nomes de exibição (CR-19).
func (s *Service) TransferHistory(ctx context.Context, tenantID string) ([]TransferRecord, error) {
	if s.caps == nil {
		return nil, lessonplan.Internal("teto por professor não configurado", nil)
	}
	list, err := s.caps.TeacherTransfers(ctx, tenantID, maxTransferHistory)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	if s.users != nil {
		if users, err := s.users.ListUsersByTenant(ctx, tenantID); err == nil {
			for _, u := range users {
				names[u.ID] = u.Name
			}
		}
		if s.display != nil {
			// Sem os nomes de exibição, vale o do cadastro: não derruba o histórico.
			if m, err := s.display.DisplayNames(ctx, tenantID); err == nil {
				for id, n := range m {
					if n != "" {
						names[id] = n
					}
				}
			}
		}
	}
	out := make([]TransferRecord, 0, len(list))
	for _, t := range list {
		out = append(out, TransferRecord{Transfer: t, FromName: names[t.From], ToName: names[t.To], ByName: names[t.By]})
	}
	return out, nil
}

// packagesAvailable soma o saldo dos pacotes utilizáveis em now.
func packagesAvailable(grants []credits.Grant, now time.Time) int {
	n := 0
	for _, g := range grants {
		if g.Usable(now) {
			n += g.Remaining
		}
	}
	return n
}

// UserUsage é o consumo líquido de um usuário no mês, em créditos.
type UserUsage struct {
	UserID  string
	Name    string
	Credits int
}

// FeatureUsage é o consumo líquido de uma funcionalidade no mês, em créditos.
type FeatureUsage struct {
	Feature usage.Feature
	Credits int
}

// TeacherUsage é o consumo de um professor: mês corrente, mês anterior e o
// detalhe por funcionalidade do mês corrente (CR-11).
type TeacherUsage struct {
	UserID      string
	Name        string
	Active      bool // professor ativo hoje; desativado aparece se usou no mês ou no anterior
	Credits     int
	PrevCredits int
	ByFeature   []FeatureUsage
	Cap         int    // base: cota automática ou limite menor (CR-18)
	CapSource   string // automatico, individual ou aguardando
	Moved       int    // saldo das transferências do mês (+ recebeu, − enviou)
	Extra       int    // crédito extra do mês, gasto dos pacotes
	CapReached  bool   // atingiu base + extra num teto que bloqueia
}

// StaffUsage é o consumo de quem não é professor (coordenação, administração)
// ou de usuário que não existe mais. Fica separado dos professores.
type StaffUsage struct {
	UserID  string
	Name    string
	Role    lessonplan.Role // vazio: usuário removido
	Credits int
}

// MonthUsage é o saldo do mês mais o consumo por usuário e por funcionalidade (CR-11).
type MonthUsage struct {
	Balance
	PrevPeriod string
	ByUser     []UserUsage // todos os usuários com consumo, maior primeiro (backoffice)
	ByFeature  []FeatureUsage
	// ByTeacher traz todos os professores ativos, inclusive os que não usaram
	// a IA, e os desativados que usaram no mês ou no anterior.
	ByTeacher []TeacherUsage
	// Staff traz coordenação, administração e usuários removidos com consumo no mês.
	Staff []StaffUsage
	// Quota é a cota automática por professor: franquia ÷ ActiveTeachers (CR-18).
	// ActiveTeachers conta só os ativos que dividem a franquia.
	Quota          int
	ActiveTeachers int
	// PackagesAvailable é o saldo dos pacotes válidos, de onde sai o extra.
	PackagesAvailable int
}

// WithDisplayNames faz o consumo por usuário mostrar o nome de exibição que
// cada um escolheu nas configurações, em vez do nome do cadastro.
func (s *Service) WithDisplayNames(d ports.DisplayNameDirectory) *Service {
	s.display = d
	return s
}

// WithUsers liga a busca de nomes e papéis para o consumo por usuário.
func (s *Service) WithUsers(users ports.UserDirectory) *Service {
	s.users = users
	return s
}

// netCredits é o efeito de uma linha no consumo: débitos e excedentes somam,
// devoluções subtraem; liberação e ajuste de pacote não são consumo.
func netCredits(e credits.Entry) (int, bool) {
	switch e.Kind {
	case credits.KindDebit, credits.KindOverage:
		return e.Credits, true
	case credits.KindRefund:
		return -e.Credits, true
	}
	return 0, false
}

func sortFeatures(m map[usage.Feature]int) []FeatureUsage {
	out := make([]FeatureUsage, 0, len(m))
	for f, n := range m {
		if n != 0 {
			out = append(out, FeatureUsage{Feature: f, Credits: n})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Credits != out[j].Credits {
			return out[i].Credits > out[j].Credits
		}
		return out[i].Feature < out[j].Feature
	})
	return out
}

// Usage devolve o saldo e o consumo líquido do mês corrente, com o mês
// anterior para comparação.
// A escola vê o nome de exibição que cada um escolheu nas configurações.
func (s *Service) Usage(ctx context.Context, tenantID string) (MonthUsage, error) {
	return s.usage(ctx, tenantID, true)
}

// UsageRegisteredNames é o mesmo consumo com o nome do cadastro, para o
// backoffice do Didax identificar a pessoa.
func (s *Service) UsageRegisteredNames(ctx context.Context, tenantID string) (MonthUsage, error) {
	return s.usage(ctx, tenantID, false)
}

func (s *Service) usage(ctx context.Context, tenantID string, shownNames bool) (MonthUsage, error) {
	b, err := s.Balance(ctx, tenantID)
	if err != nil {
		return MonthUsage{}, err
	}
	prevPeriod := credits.PreviousPeriod(b.Period)
	entries, err := s.store.ListCreditEntriesInPeriod(ctx, tenantID, b.Period)
	if err != nil {
		return MonthUsage{}, err
	}
	prevEntries, err := s.store.ListCreditEntriesInPeriod(ctx, tenantID, prevPeriod)
	if err != nil {
		return MonthUsage{}, err
	}

	byUser := map[string]int{}
	prevByUser := map[string]int{}
	byFeature := map[usage.Feature]int{}
	userFeatures := map[string]map[usage.Feature]int{}
	for _, e := range entries {
		n, ok := netCredits(e)
		if !ok {
			continue
		}
		byUser[e.UserID] += n
		byFeature[e.Feature] += n
		if userFeatures[e.UserID] == nil {
			userFeatures[e.UserID] = map[usage.Feature]int{}
		}
		userFeatures[e.UserID][e.Feature] += n
	}
	for _, e := range prevEntries {
		if n, ok := netCredits(e); ok {
			prevByUser[e.UserID] += n
		}
	}

	type person struct {
		name   string
		role   lessonplan.Role
		active bool
	}
	people := map[string]person{}
	if s.users != nil {
		if list, err := s.users.ListUsersByTenant(ctx, tenantID); err == nil {
			shown := map[string]string{}
			if s.display != nil && shownNames {
				// Sem os nomes de exibição, vale o do cadastro: não derruba o extrato.
				if m, err := s.display.DisplayNames(ctx, tenantID); err == nil {
					shown = m
				}
			}
			for _, u := range list {
				name := u.Name
				if n := shown[u.ID]; n != "" {
					name = n
				}
				people[u.ID] = person{name: name, role: u.Role, active: u.Status.Effective() == identity.StatusActive}
			}
		}
	}

	out := MonthUsage{Balance: b, PrevPeriod: prevPeriod, ByUser: []UserUsage{}, ByFeature: sortFeatures(byFeature),
		ByTeacher: []TeacherUsage{}, Staff: []StaffUsage{}}
	for id, n := range byUser {
		if n != 0 {
			out.ByUser = append(out.ByUser, UserUsage{UserID: id, Name: people[id].name, Credits: n})
		}
	}
	sort.Slice(out.ByUser, func(i, j int) bool {
		if out.ByUser[i].Credits != out.ByUser[j].Credits {
			return out.ByUser[i].Credits > out.ByUser[j].Credits
		}
		return out.ByUser[i].UserID < out.ByUser[j].UserID
	})

	var caps credits.TeacherCaps
	if out.Quota, out.ActiveTeachers, caps, err = s.quota(ctx, tenantID, b.Allowance); err != nil {
		return MonthUsage{}, err
	}
	out.PackagesAvailable = packagesAvailable(b.Grants, s.clock.Now())
	for id, p := range people {
		if p.role != lessonplan.RoleProfessor {
			continue
		}
		if !p.active && byUser[id] == 0 && prevByUser[id] == 0 {
			continue
		}
		tu := TeacherUsage{
			UserID: id, Name: p.name, Active: p.active, Credits: byUser[id], PrevCredits: prevByUser[id],
			ByFeature: sortFeatures(userFeatures[id]),
		}
		if s.caps != nil {
			tc := caps.For(id, out.Quota, b.Period)
			tu.Cap, tu.CapSource, tu.Moved, tu.Extra = tc.Base, tc.Source, tc.Moved, tc.Extra
			limit := enforcedLimit(tc, b.Mode)
			tu.CapReached = limit != nil && tu.Credits >= *limit
		}
		out.ByTeacher = append(out.ByTeacher, tu)
	}
	sort.Slice(out.ByTeacher, func(i, j int) bool {
		a, b := out.ByTeacher[i], out.ByTeacher[j]
		if a.Credits != b.Credits {
			return a.Credits > b.Credits
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.UserID < b.UserID
	})

	for id, n := range byUser {
		p, known := people[id]
		if n == 0 || (known && p.role == lessonplan.RoleProfessor) {
			continue
		}
		out.Staff = append(out.Staff, StaffUsage{UserID: id, Name: p.name, Role: p.role, Credits: n})
	}
	sort.Slice(out.Staff, func(i, j int) bool {
		if out.Staff[i].Credits != out.Staff[j].Credits {
			return out.Staff[i].Credits > out.Staff[j].Credits
		}
		return out.Staff[i].UserID < out.Staff[j].UserID
	})
	return out, nil
}

// Threshold é o aviso de consumo da franquia do mês (CR-09).
type Threshold int

const (
	ThresholdNone Threshold = 0
	Threshold80   Threshold = 80
	Threshold100  Threshold = 100
)

// Threshold indica se a franquia do mês passou de 80% ou chegou a 100%.
// Franquia zero não avisa (não há o que esgotar).
func (b Balance) Threshold() Threshold {
	switch {
	case b.Allowance <= 0:
		return ThresholdNone
	case b.Used >= b.Allowance:
		return Threshold100
	case b.Used*100 >= b.Allowance*80:
		return Threshold80
	}
	return ThresholdNone
}

// AdjustInput tira créditos de um pacote liberado por engano (CR-10).
type AdjustInput struct {
	TenantID   string
	GrantID    string
	Credits    int
	Note       string
	OperatorID string
}

// Adjust tira créditos de um pacote da escola. A liberação não se desfaz: o
// ajuste é outra linha do extrato, e o pacote nunca fica negativo.
func (s *Service) Adjust(ctx context.Context, in AdjustInput) (credits.Grant, error) {
	if in.Credits < 1 || in.Credits > credits.MaxGrant {
		return credits.Grant{}, lessonplan.Invalid("quantidade de créditos deve ficar entre 1 e 100.000",
			lessonplan.FieldError{Field: "credits", Reason: "out_of_range"})
	}
	note := strings.TrimSpace(in.Note)
	if note == "" {
		return credits.Grant{}, lessonplan.Invalid("informe o motivo do ajuste",
			lessonplan.FieldError{Field: "note", Reason: "required"})
	}
	g, err := s.findGrant(ctx, in.TenantID, in.GrantID)
	if err != nil {
		return credits.Grant{}, err
	}
	ok, err := s.store.AdjustCreditGrant(ctx, g.TenantID, g.ID, in.Credits)
	if err != nil {
		return credits.Grant{}, err
	}
	if !ok {
		return credits.Grant{}, lessonplan.Invalid("o pacote não tem esse saldo para ajustar",
			lessonplan.FieldError{Field: "credits", Reason: "exceeds_remaining"})
	}
	now := s.clock.Now()
	entry := credits.Entry{
		ID: s.ids.NewID("adj"), TenantID: g.TenantID, Period: credits.Period(now), Kind: credits.KindAdjust,
		Credits: in.Credits, Source: credits.GrantSource(g.ID), Note: note, OperatorID: in.OperatorID, At: now,
	}
	if err := s.store.InsertCreditEntry(ctx, entry); err != nil {
		if cerr := s.store.CreditGrant(ctx, g.TenantID, g.ID, in.Credits); cerr != nil {
			s.log.ErrorContext(ctx, "créditos: desfazer ajuste falhou", slog.String("grant", g.ID), slog.String("error", cerr.Error()))
		}
		return credits.Grant{}, err
	}
	g.Remaining -= in.Credits
	return g, nil
}

func (s *Service) findGrant(ctx context.Context, tenantID, grantID string) (credits.Grant, error) {
	list, err := s.store.ListCreditGrants(ctx, tenantID)
	if err != nil {
		return credits.Grant{}, err
	}
	for _, g := range list {
		if g.ID == grantID {
			return g, nil
		}
	}
	return credits.Grant{}, lessonplan.NotFound("pacote não encontrado")
}

// Grants devolve todos os pacotes da escola, inclusive vencidos e zerados.
func (s *Service) Grants(ctx context.Context, tenantID string) ([]credits.Grant, error) {
	return s.store.ListCreditGrants(ctx, tenantID)
}

// EntriesSince devolve as linhas de todas as escolas a partir do período (CR-15).
func (s *Service) EntriesSince(ctx context.Context, fromPeriod string) ([]credits.Entry, error) {
	return s.store.ListCreditEntriesSince(ctx, fromPeriod)
}

// Periods devolve a franquia e o uso de todas as escolas num mês.
func (s *Service) Periods(ctx context.Context, period string) ([]credits.PeriodState, error) {
	return s.store.ListCreditPeriods(ctx, period)
}

// Now expõe o relógio do serviço (período corrente do backoffice).
func (s *Service) Now() time.Time { return s.clock.Now() }
