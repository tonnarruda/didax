package ops

import (
	"strings"
	"testing"
)

func TestScrubDetail(t *testing.T) {
	in := `E11000 duplicate key error collection: didax.users index: email_1 dup key: { email: "maria.souza@escola.com.br" }`
	if got := ScrubDetail(in); strings.Contains(got, "maria") || !strings.Contains(got, "[e-mail]") || !strings.Contains(got, "E11000 duplicate key") {
		t.Fatalf("e-mail não mascarado: %q", got)
	}
	if got := ScrubDetail("cpf 123.456.789-09 e tel (11) 99999-8888 e porta 127.0.0.1:9"); strings.Contains(got, "123.456") || strings.Contains(got, "99999") || !strings.Contains(got, "127.0.0.1:9") {
		t.Fatalf("CPF tem que sair e o endereço curto ficar: %q", got)
	}
	if got := ScrubDetail(strings.Repeat("a", 700)); len([]rune(got)) != 601 {
		t.Fatalf("corte em 600 + reticências: %d", len([]rune(got)))
	}
	ok := `Post "http://127.0.0.1:9/v1/messages": dial tcp 127.0.0.1:9: connect: connection refused`
	if got := ScrubDetail(ok); got != ok {
		t.Fatalf("mensagem sem dado pessoal tem que ficar igual: %q", got)
	}
}
