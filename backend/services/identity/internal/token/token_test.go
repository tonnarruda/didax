package token

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv
}

func newIssuer(t *testing.T, priv ed25519.PrivateKey, clock sys.Clock) *Issuer {
	t.Helper()
	return NewIssuer(priv, "didax", "didax-api", 15*time.Minute, clock, sys.NewSequenceIDGen())
}

// forge monta um token com cabeçalho e payload quaisquer, assinado por priv.
func forge(t *testing.T, priv ed25519.PrivateKey, header string, p map[string]any) string {
	t.Helper()
	body, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	signing := b64.EncodeToString([]byte(header)) + "." + b64.EncodeToString(body)
	return signing + "." + b64.EncodeToString(ed25519.Sign(priv, []byte(signing)))
}

func validPayload(now time.Time) map[string]any {
	return map[string]any{
		"sub": "u1", "adm": false, "iss": "didax", "aud": "didax-api",
		"iat": now.Unix(), "exp": now.Add(15 * time.Minute).Unix(), "jti": "j1",
	}
}

func rejected(t *testing.T, iss *Issuer, tok, why string) {
	t.Helper()
	c, err := iss.Verify(tok)
	if !errs.Is(err, errs.Unauthenticated) {
		t.Errorf("%s: aceito (%+v, %v)", why, c, err)
		return
	}
	if c != (Claims{}) {
		t.Errorf("%s: claims devolvidos junto com o erro", why)
	}
	if e, _ := errs.As(err); e.Message != "sessão inválida ou expirada" {
		t.Errorf("%s: mensagem revela o motivo: %q", why, e.Message)
	}
}

func TestSignAndVerify(t *testing.T) {
	clock := sys.NewFixedClock(t0)
	iss := newIssuer(t, newKey(t), clock)
	tok, exp, err := iss.Sign("6762a1b2c3d4e5f601234567", true)
	if err != nil {
		t.Fatal(err)
	}
	if !exp.Equal(t0.Add(15 * time.Minute)) {
		t.Fatalf("exp = %v", exp)
	}
	c, err := iss.Verify(tok)
	if err != nil {
		t.Fatal(err)
	}
	want := Claims{Subject: "6762a1b2c3d4e5f601234567", PlatformAdmin: true, Issuer: "didax", Audience: "didax-api",
		IssuedAt: t0, ExpiresAt: t0.Add(15 * time.Minute), ID: "000000000000000000000001"}
	if c != want {
		t.Fatalf("claims = %+v\nquero %+v", c, want)
	}
	tok2, _, _ := iss.Sign("6762a1b2c3d4e5f601234567", true)
	c2, _ := iss.Verify(tok2)
	if c2.ID == c.ID {
		t.Fatal("jti repetido")
	}
	if iss.TTL() != 15*time.Minute {
		t.Fatal("TTL")
	}
}

// AC-24: alg none, HS256, outra chave, expirado, aud e iss errados.
func TestAC24TamperedTokens(t *testing.T) {
	priv := newKey(t)
	iss := newIssuer(t, priv, sys.NewFixedClock(t0))
	good := `{"alg":"EdDSA","typ":"JWT"}`

	// alg none, sem assinatura.
	body, _ := json.Marshal(validPayload(t0))
	none := b64.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + b64.EncodeToString(body) + "."
	rejected(t, iss, none, "alg none sem assinatura")
	rejected(t, iss, forge(t, priv, `{"alg":"none","typ":"JWT"}`, validPayload(t0)), "alg none assinado")

	// HS256 usando a chave pública como segredo (confusão de algoritmo clássica).
	signing := b64.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + b64.EncodeToString(body)
	mac := hmac.New(sha256.New, priv.Public().(ed25519.PublicKey))
	mac.Write([]byte(signing))
	rejected(t, iss, signing+"."+b64.EncodeToString(mac.Sum(nil)), "HS256 com a chave pública")

	rejected(t, iss, forge(t, newKey(t), good, validPayload(t0)), "assinado por outra chave")

	expired := validPayload(t0.Add(-time.Hour))
	rejected(t, iss, forge(t, priv, good, expired), "expirado")

	for k, v := range map[string]any{"aud": "outro-servico", "iss": "outro-emissor"} {
		p := validPayload(t0)
		p[k] = v
		rejected(t, iss, forge(t, priv, good, p), k+" errado")
	}
	p := validPayload(t0)
	p["aud"] = []string{"didax-api"}
	rejected(t, iss, forge(t, priv, good, p), "aud em lista")
}

// AC-40 (falsificação): trocar o sub de um token válido mantendo a assinatura.
func TestAC40SubjectSwapKeepingSignature(t *testing.T) {
	iss := newIssuer(t, newKey(t), sys.NewFixedClock(t0))
	tok, _, err := iss.Sign("usuario-comum", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := iss.Verify(tok); err != nil {
		t.Fatal("o token original deveria valer")
	}
	parts := strings.Split(tok, ".")
	body, _ := b64.DecodeString(parts[1])
	var p map[string]any
	_ = json.Unmarshal(body, &p)
	for k, v := range map[string]any{"sub": "admin-da-plataforma", "adm": true} {
		q := map[string]any{}
		for kk, vv := range p {
			q[kk] = vv
		}
		q[k] = v
		nb, _ := json.Marshal(q)
		rejected(t, iss, parts[0]+"."+b64.EncodeToString(nb)+"."+parts[2], "payload trocado ("+k+")")
	}
}

func TestClockLeeway(t *testing.T) {
	priv := newKey(t)
	good := `{"alg":"EdDSA","typ":"JWT"}`
	p := validPayload(t0) // exp = t0+15m
	tok := forge(t, priv, good, p)
	for at, ok := range map[time.Duration]bool{
		15 * time.Minute:                true,  // venceu agora, dentro da tolerância
		15*time.Minute + 29*time.Second: true,  // ainda na tolerância
		15*time.Minute + Leeway:         false, // fim da tolerância
		-29 * time.Second:               true,  // relógio do servidor um pouco atrás do iat
		-31 * time.Second:               false, // iat no futuro além da tolerância
	} {
		iss := newIssuer(t, priv, sys.NewFixedClock(t0.Add(at)))
		_, err := iss.Verify(tok)
		if (err == nil) != ok {
			t.Errorf("em t0%+v: aceito=%v, quero %v", at, err == nil, ok)
		}
	}
}

func TestMalformedTokens(t *testing.T) {
	priv := newKey(t)
	iss := newIssuer(t, priv, sys.NewFixedClock(t0))
	tok, _, _ := iss.Sign("u1", false)
	parts := strings.Split(tok, ".")
	good := `{"alg":"EdDSA","typ":"JWT"}`
	missing := func(k string) string {
		p := validPayload(t0)
		delete(p, k)
		return forge(t, priv, good, p)
	}
	extra := validPayload(t0)
	extra["role"] = "SCHOOL_ADMIN"
	backwards := validPayload(t0)
	backwards["exp"] = t0.Add(-time.Second).Unix()
	cases := map[string]string{
		"vazio":          "",
		"dois pedaços":   parts[0] + "." + parts[1],
		"quatro pedaços": tok + ".x",
		"padding no fim": tok + "=",
		// Determinístico: trocar "-" por "+" falhava quando o token sorteado não tinha "-".
		"caractere fora do base64url": parts[0] + "." + parts[1] + "." + parts[2][:len(parts[2])-1] + "+",
		"assinatura curta":            parts[0] + "." + parts[1] + "." + parts[2][:20],
		"cabeçalho com crit":          forge(t, priv, `{"alg":"EdDSA","typ":"JWT","crit":["exp"]}`, validPayload(t0)),
		"cabeçalho com kid":           forge(t, priv, `{"alg":"EdDSA","kid":"1","typ":"JWT"}`, validPayload(t0)),
		"cabeçalho reordenado":        forge(t, priv, `{"typ":"JWT","alg":"EdDSA"}`, validPayload(t0)),
		"claim desconhecido":          forge(t, priv, good, extra),
		"sem sub":                     missing("sub"),
		"sem jti":                     missing("jti"),
		"sem exp":                     missing("exp"),
		"sem iat":                     missing("iat"),
		"exp antes do iat":            forge(t, priv, good, backwards),
		"payload não é JSON":          parts[0] + "." + b64.EncodeToString([]byte("x")) + "." + parts[2],
		"gigante":                     strings.Repeat("a", 5000),
	}
	for why, tok := range cases {
		rejected(t, iss, tok, why)
	}
}

func TestNewIssuerRejectsBadKey(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("chave curta deveria entrar em pânico")
		}
	}()
	NewIssuer(ed25519.PrivateKey{1, 2, 3}, "i", "a", time.Minute, sys.NewFixedClock(t0), sys.NewSequenceIDGen())
}

// --- tokens opacos (BR-32) ---------------------------------------------------------

func TestOpaque(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		raw, hash, err := NewOpaque()
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) != 43 || !ValidOpaque(raw) || seen[raw] {
			t.Fatalf("token %q: tamanho %d, válido %v, repetido %v", raw, len(raw), ValidOpaque(raw), seen[raw])
		}
		seen[raw] = true
		if hash != HashOpaque(raw) || len(hash) != 64 || strings.Contains(hash, raw) {
			t.Fatalf("hash %q", hash)
		}
	}
	for _, bad := range []string{"", "abc", strings.Repeat("a", 42), strings.Repeat("a", 44), strings.Repeat("+", 43), strings.Repeat("a", 42) + "="} {
		if ValidOpaque(bad) {
			t.Errorf("%q aceito", bad)
		}
	}
}

// --- senhas (FR-09, FR-12) -----------------------------------------------------------

func TestHasher(t *testing.T) {
	h := NewHasher(10)
	hash, err := h.Hash("Senha-forte-1")
	if err != nil {
		t.Fatal(err)
	}
	if c, err := Cost(hash); err != nil || c != 10 {
		t.Fatalf("custo %d %v", c, err)
	}
	if strings.Contains(hash, "Senha-forte-1") {
		t.Fatal("senha em claro no hash")
	}
	if !h.Matches(hash, "Senha-forte-1") || h.Matches(hash, "senha-forte-1") || h.Matches("", "Senha-forte-1") {
		t.Fatal("comparação errada")
	}
	if _, err := Cost("nao-e-hash"); err == nil {
		t.Fatal("Cost de lixo deveria falhar")
	}
	if _, err := h.Hash(strings.Repeat("a", 73)); err == nil {
		t.Fatal("senha acima de 72 bytes deveria falhar no bcrypt")
	}
}

// FR-12 / AC-21: a comparação fictícia usa o mesmo custo de um hash real, então
// o login inexistente gasta o mesmo tempo.
func TestCompareDummyUsesSameCost(t *testing.T) {
	h := NewHasher(11)
	h.CompareDummy("qualquer")
	if c, err := Cost(string(h.dummy)); err != nil || c != 11 {
		t.Fatalf("custo da comparação fictícia %d %v, quero 11", c, err)
	}
	start := time.Now()
	h.CompareDummy("outra")
	dummy := time.Since(start)
	real, _ := h.Hash("Senha-forte-1")
	start = time.Now()
	h.Matches(real, "errada-errada")
	actual := time.Since(start)
	// Mesma ordem de grandeza: nenhuma das duas é instantânea.
	if dummy < actual/4 || actual < dummy/4 {
		t.Fatalf("tempos muito diferentes: fictícia %v, real %v", dummy, actual)
	}
}
