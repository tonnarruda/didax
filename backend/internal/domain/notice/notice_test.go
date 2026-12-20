package notice

import (
	"testing"
	"time"
)

func TestNewRejectsEmptyTitle(t *testing.T) {
	_, err := New("n1", "t1", "u1", "welcome", KindInfo, "  ", "corpo", "conta nova", "/", time.Now())
	if err == nil {
		t.Fatal("aviso sem título deveria falhar")
	}
}

func TestNewAndMarkRead(t *testing.T) {
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	item, err := New("n1", "t1", "u1", "welcome", KindInfo, "Bem-vindo", "A escola já está no Didax.", "primeiro acesso", "/", now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Read {
		t.Fatal("aviso novo nasce não lido")
	}
	item.MarkRead(now.Add(time.Minute))
	if !item.Read {
		t.Fatal("marcar como lida")
	}
}

func TestSameKeyIsStable(t *testing.T) {
	if Key("u1", "welcome") != Key("u1", "welcome") {
		t.Fatal("a chave do aviso precisa ser estável")
	}
	if Key("u1", "welcome") == Key("u2", "welcome") {
		t.Fatal("a chave muda com a pessoa")
	}
}
