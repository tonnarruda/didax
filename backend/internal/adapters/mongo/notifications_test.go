package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
)

func TestMarkNotificationReadRejectsMissingOwner(t *testing.T) {
	repo := setup(t)
	if err := repo.MarkNotificationRead(context.Background(), tenant, "", "n1"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("owner vazio = %v", err)
	}
}

// F4-01: a chave não se repete por pessoa; a lista vem do mais novo para o
// mais antigo; tirar a marca de lido devolve o aviso como não lido.
func TestNotificationStore(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	t0 := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	n := func(user, key string, at time.Time) *notification.Notification {
		return &notification.Notification{TenantID: tenant, UserID: user, Key: key, Kind: notification.KindClassBelow,
			Title: "Turma abaixo", Body: key, Reason: "motivo", Link: "/x", Count: 2, CreatedAt: at, UpdatedAt: at}
	}
	if ok, err := repo.AddNotification(ctx, n("usr_a", "k1", t0)); err != nil || !ok {
		t.Fatalf("primeira = %v %v", ok, err)
	}
	if ok, err := repo.AddNotification(ctx, n("usr_a", "k1", t0.Add(time.Hour))); err != nil || ok {
		t.Fatalf("repetida = %v %v", ok, err)
	}
	if ok, _ := repo.AddNotification(ctx, n("usr_b", "k1", t0)); !ok {
		t.Fatal("a mesma chave para outra pessoa é outro aviso")
	}
	_, _ = repo.AddNotification(ctx, n("usr_a", "k2", t0.Add(2*time.Hour)))
	list, err := repo.ListNotifications(ctx, tenant, "usr_a", 10)
	if err != nil || len(list) != 2 || list[0].Key != "k2" || list[1].Key != "k1" || list[1].Reason != "motivo" || list[1].Count != 2 {
		t.Fatalf("lista = %+v %v", list, err)
	}
	got, _ := repo.FindNotification(ctx, tenant, "usr_a", "k1")
	got.Count, got.Body = 3, "novo"
	if err := repo.UpdateNotification(ctx, got); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.FindNotification(ctx, tenant, "usr_a", "k1"); got.Count != 3 || got.Body != "novo" {
		t.Fatalf("atualizada = %+v", got)
	}
	_ = repo.MarkNotificationRead(ctx, tenant, "usr_a", "k1")
	if err := repo.ClearNotificationRead(ctx, tenant, "usr_a", "k1"); err != nil {
		t.Fatal(err)
	}
	if read, _ := repo.NotificationReadIDs(ctx, tenant, "usr_a"); read["k1"] {
		t.Fatal("continua lida")
	}
}
