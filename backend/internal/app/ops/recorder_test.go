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
