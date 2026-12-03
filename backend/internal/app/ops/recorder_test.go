package ops

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/ops"
)

type slowStore struct {
	mu      sync.Mutex
	saved   int
	block   chan struct{}
	failing bool
}

func (s *slowStore) InsertErrorEvents(_ context.Context, ev []ops.ErrorEvent) error {
	if s.block != nil {
		<-s.block
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failing {
		return errors.New("banco fora")
	}
	s.saved += len(ev)
	return nil
}
func (*slowStore) ErrorGroups(context.Context, time.Time, int) ([]ops.ErrorGroup, error) {
	return nil, nil
}
func (*slowStore) ErrorEvents(context.Context, string, time.Time, int) ([]ops.ErrorEvent, error) {
	return nil, nil
}

func TestRecorderNeverBlocksAndFlushesOnClose(t *testing.T) {
	store := &slowStore{block: make(chan struct{})}
	r := NewRecorder(store, nil)
	r.batch = 1 // cada evento tenta gravar na hora e trava no banco lento
	done := make(chan struct{})
	go func() {
		for i := 0; i < 1000; i++ {
			r.Record(ops.ErrorEvent{Code: "internal"})
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Record bloqueou com o banco lento")
	}
	if r.Dropped() == 0 {
		t.Fatal("com a fila cheia, os excedentes têm que ser descartados e contados")
	}
	close(store.block)
	r.Close()
	if store.saved+int(r.Dropped()) != 1000 {
		t.Fatalf("gravados %d + descartados %d != 1000", store.saved, r.Dropped())
	}
}

func TestRecorderCountsFailedWrites(t *testing.T) {
	store := &slowStore{failing: true}
	r := NewRecorder(store, nil)
	r.Record(ops.ErrorEvent{Code: "internal"})
	r.Close()
	if r.Dropped() != 1 {
		t.Fatalf("falha ao gravar tem que contar como descartado: %d", r.Dropped())
	}
	var nilRec *Recorder
	nilRec.Record(ops.ErrorEvent{}) // sem gravador configurado, não quebra
	nilRec.Close()
}

func TestSummaryWithDatabaseDown(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	svc := NewService(&slowStore{}, nil, func(context.Context) error { return errors.New("x") }, now.Add(-time.Hour), func() time.Time { return now })
	sum, err := svc.Summary(context.Background(), 24)
	if err != nil || sum.DatabaseOK || sum.DatabaseErr == "" {
		t.Fatalf("banco fora tem que aparecer no resumo: %+v, %v", sum, err)
	}
	if _, err := svc.Summary(context.Background(), 5); err == nil {
		t.Fatal("janela fora da lista tem que ser recusada")
	}
}

// countStore guarda os baldes de 4xx gravados.
type countStore struct {
	slowStore
	mu      sync.Mutex
	buckets []ops.ClientErrorBucket
}

func (c *countStore) AddClientErrors(_ context.Context, b []ops.ClientErrorBucket) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.buckets = append(c.buckets, b...)
	return nil
}
func (*countStore) ClientErrorGroups(context.Context, time.Time, int) ([]ops.ClientErrorGroup, int, error) {
	return nil, 0, nil
}

// F0-07: os 4xx viram uma linha por minuto, rota, status e código, e não uma
// gravação por resposta.
func TestRecorderSumsClientErrorsPerMinute(t *testing.T) {
	store := &countStore{}
	r := NewRecorder(store, nil)
	t0 := time.Date(2026, 12, 3, 10, 0, 5, 0, time.UTC)
	for i := range 100 {
		school := "sch_a"
		if i%2 == 1 {
			school = "sch_b"
		}
		r.CountClientError(ops.ClientError{At: t0.Add(time.Duration(i) * 100 * time.Millisecond), Method: "GET", Route: "GET /v1/home", Status: 401, Code: "unauthenticated", TenantID: school})
	}
	r.CountClientError(ops.ClientError{At: t0.Add(time.Minute), Method: "GET", Route: "GET /v1/home", Status: 401, Code: "unauthenticated"})
	r.CountClientError(ops.ClientError{At: t0, Method: "GET", Route: "GET /v1/home", Status: 403, Code: "forbidden", TenantID: "sch_a"})
	r.Close()

	if len(store.buckets) != 3 {
		t.Fatalf("quer 3 baldes (2 minutos de 401 + 1 de 403), veio %d: %+v", len(store.buckets), store.buckets)
	}
	for _, b := range store.buckets {
		if b.Status == 401 && b.Minute.Equal(t0.Truncate(time.Minute)) {
			if b.Count != 100 || len(b.Schools) != 2 || !b.LastAt.Equal(t0.Add(9900*time.Millisecond)) {
				t.Fatalf("balde do primeiro minuto: %+v", b)
			}
			return
		}
	}
	t.Fatalf("balde do primeiro minuto não gravado: %+v", store.buckets)
}

// Repositório sem contagem de 4xx: CountClientError não faz nada.
func TestRecorderIgnoresClientErrorsWithoutStore(t *testing.T) {
	r := NewRecorder(&slowStore{}, nil)
	r.CountClientError(ops.ClientError{At: time.Now(), Status: 404})
	r.Close()
	if r.Dropped() != 0 {
		t.Fatalf("sem store de 4xx não descarta nem conta: %d", r.Dropped())
	}
}
