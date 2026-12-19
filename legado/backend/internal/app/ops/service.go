package ops

import (
	"context"
	"runtime/debug"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/ops"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Pinger confere se o banco responde.
type Pinger func(ctx context.Context) error

// SchoolLookup acha o cadastro da escola (o backoffice mostra o nome, não o ID).
type SchoolLookup interface {
	FindSchool(ctx context.Context, id string) (*school.School, error)
}

// Service monta a visão de saúde do backoffice.
type Service struct {
	schools   SchoolLookup
	store     ports.OpsStore
	recorder  *Recorder
	ping      Pinger
	startedAt time.Time
	now       func() time.Time
}

// NewService cria o serviço; recorder e ping podem ser nil.
func NewService(store ports.OpsStore, recorder *Recorder, ping Pinger, startedAt time.Time, now func() time.Time) *Service {
	return &Service{store: store, recorder: recorder, ping: ping, startedAt: startedAt, now: now}
}

// WithSchools liga o nome das escolas nas ocorrências.
func (s *Service) WithSchools(l SchoolLookup) *Service {
	s.schools = l
	return s
}

// Summary é o estado da API e os erros agrupados na janela.
type Summary struct {
	Now          time.Time
	StartedAt    time.Time
	Version      string
	DatabaseOK   bool
	DatabaseMs   int64
	DatabaseErr  string
	WindowHours  int
	ErrorsTotal  int
	Groups       []ops.ErrorGroup
	DroppedSince int64
	// ClientErrors são os 4xx somados por rota, status e código; nil quando o
	// repositório não conta 4xx.
	ClientErrors      []ops.ClientErrorGroup
	ClientErrorsTotal int
}

// Window aceita só as janelas da tela, para a consulta não varrer o banco.
func Window(hours int) (time.Duration, error) {
	switch hours {
	case 1, 24, 168:
		return time.Duration(hours) * time.Hour, nil
	}
	return 0, lessonplan.Invalid("janela inválida", lessonplan.FieldError{Field: "hours", Reason: "use_1_24_or_168"})
}

// Summary consulta o banco, mede a latência dele e agrupa os erros.
func (s *Service) Summary(ctx context.Context, hours int) (*Summary, error) {
	window, err := Window(hours)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := &Summary{Now: now, StartedAt: s.startedAt, Version: version(), WindowHours: hours, DroppedSince: s.recorder.Dropped()}
	if s.ping != nil {
		pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		start := time.Now()
		perr := s.ping(pctx)
		cancel()
		out.DatabaseMs = time.Since(start).Milliseconds()
		out.DatabaseOK = perr == nil
		if perr != nil {
			out.DatabaseErr = "o banco não respondeu ao ping"
			return out, nil
		}
	}
	groups, err := s.store.ErrorGroups(ctx, now.Add(-window), 50)
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		out.ErrorsTotal += g.Count
	}
	out.Groups = groups
	if cs, ok := s.store.(ports.ClientErrorStore); ok {
		out.ClientErrors, out.ClientErrorsTotal, err = cs.ClientErrorGroups(ctx, now.Add(-window), 50)
		if err != nil {
			return nil, err
		}
		if out.ClientErrors == nil {
			out.ClientErrors = []ops.ClientErrorGroup{}
		}
	}
	return out, nil
}

// Events lista as ocorrências de uma causa na janela.
func (s *Service) Events(ctx context.Context, fingerprint string, hours int) ([]ops.ErrorEvent, error) {
	window, err := Window(hours)
	if err != nil {
		return nil, err
	}
	if fingerprint == "" {
		return nil, lessonplan.Invalid("informe a causa", lessonplan.FieldError{Field: "fingerprint", Reason: "required"})
	}
	events, err := s.store.ErrorEvents(ctx, fingerprint, s.now().Add(-window), 100)
	if err != nil || s.schools == nil {
		return events, err
	}
	names := map[string]string{}
	for i, e := range events {
		if e.TenantID == "" {
			continue
		}
		name, seen := names[e.TenantID]
		if !seen {
			if sc, ferr := s.schools.FindSchool(ctx, e.TenantID); ferr == nil && sc != nil {
				name = sc.Name
			}
			names[e.TenantID] = name
		}
		events[i].SchoolName = name
	}
	return events, nil
}

// version é o commit do build (Go grava quando compila dentro do git).
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	rev, dirty := "", false
	for _, st := range info.Settings {
		switch st.Key {
		case "vcs.revision":
			rev = st.Value
		case "vcs.modified":
			dirty = st.Value == "true"
		}
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if rev != "" && dirty {
		rev += "+alterado"
	}
	return rev
}
