package live_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/live"
)

// SPEC-022 MD-14: desligar Engajamento encerra as partidas abertas da
// escola, só dela; quem joga vê a partida encerrada; a escola da partida e a
// do código servem para a API conferir o módulo.
func TestEndSchoolSessions(t *testing.T) {
	f := setup(t)
	s := f.open(t, live.Options{Mode: live.ModeClassic})
	if tenant, err := f.svc.SessionSchool(f.ctx, s.ID); err != nil || tenant != "sch_a" {
		t.Fatalf("SessionSchool = %q %v", tenant, err)
	}
	if tenant, err := f.svc.CodeSchool(f.ctx, s.Code); err != nil || tenant != "sch_a" {
		t.Fatalf("CodeSchool = %q %v", tenant, err)
	}
	other := &live.Session{ID: "lsn_outra", TenantID: "sch_b", Code: "654321", State: live.StateLobby, Current: -1, CreatedAt: f.clock.Now(), LastCommandAt: f.clock.Now()}
	if err := f.repo.InsertSession(f.ctx, other); err != nil {
		t.Fatal(err)
	}

	n, err := f.svc.EndSchoolSessions(f.ctx, "sch_a")
	if err != nil || n != 1 {
		t.Fatalf("encerradas = %d %v", n, err)
	}
	got, _ := f.repo.FindSessionByID(f.ctx, s.ID)
	if got.Open() {
		t.Fatalf("partida segue aberta: %s", got.State)
	}
	if kept, _ := f.repo.FindSessionByID(f.ctx, "lsn_outra"); !kept.Open() {
		t.Fatal("encerrou partida de outra escola")
	}
	if _, err := f.svc.CodeSchool(f.ctx, s.Code); err == nil {
		t.Fatal("código de partida encerrada ainda acha a escola")
	}
	if n, _ := f.svc.EndSchoolSessions(f.ctx, "sch_a"); n != 0 {
		t.Fatalf("segunda vez = %d", n)
	}
}
