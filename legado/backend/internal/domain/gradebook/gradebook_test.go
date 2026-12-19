package gradebook

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestFecharEReabrir(t *testing.T) {
	now := time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)
	c := &Closure{Status: StatusOpen}
	if err := c.Close("usr_prof", "Luciana", now); err != nil || !c.IsClosed() || c.Version != 1 {
		t.Fatalf("Close = %v, %+v", err, c)
	}
	if err := c.Close("usr_prof", "Luciana", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("fechar de novo = %v", err)
	}
	if err := c.ReopenPeriod("usr_coord", "Cláudia", "curto", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("motivo curto = %v", err)
	}
	if err := c.ReopenPeriod("usr_coord", "Cláudia", "Nota da prova lançada errada", now); err != nil || c.IsClosed() || len(c.Reopens) != 1 {
		t.Fatalf("reabrir = %v, %+v", err, c)
	}
	if err := c.ReopenPeriod("usr_coord", "Cláudia", "Nota da prova lançada errada", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("reabrir aberto = %v", err)
	}
	if err := c.Close("usr_prof", "Luciana", now); err != nil || c.Version != 2 {
		t.Fatalf("segundo fechamento = %v, versão %d", err, c.Version)
	}
}
