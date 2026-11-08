package httpapi_test

import (
	"net/http"
	"testing"
	"time"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
)

// BACKLOG P0-7: troca de senha autenticada, para qualquer papel.
func TestChangePasswordHTTP(t *testing.T) {
	handler, clock := newSessionHandler(t)

	login := func(email, password string) (int, string) {
		rec := doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{"email": email, "password": password}, nil)
		if rec.Code != http.StatusOK {
			return rec.Code, ""
		}
		tok, _ := decodeMap(t, rec)["access_token"].(string)
		return rec.Code, tok
	}

	// Aluno (o caso que mais vira chamado) troca a própria senha.
	code, tok := login("ana.beatriz@aluno.didax", "Didax!demo")
	if code != http.StatusOK {
		t.Fatalf("login aluno = %d", code)
	}
	rec := doJSON(handler, http.MethodPost, "/v1/auth/password", map[string]string{
		"current_password": "errada!!", "new_password": "nova-senha-123",
	}, nil, "Bearer "+tok)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("senha atual errada = %d %s, quer 422 (401 derrubaria a sessão)", rec.Code, rec.Body)
	}
	// Outra sessão do mesmo aluno, aberta antes da troca.
	otherLogin := doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{"email": "ana.beatriz@aluno.didax", "password": "Didax!demo"}, nil)
	otherCookie := otherLogin.Result().Cookies()[0]
	clock.T = clock.T.Add(time.Minute) // a troca acontece depois do login

	rec = doJSON(handler, http.MethodPost, "/v1/auth/password", map[string]string{
		"current_password": "Didax!demo", "new_password": "nova-senha-123",
	}, nil, "Bearer "+tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("troca = %d %s", rec.Code, rec.Body)
	}
	newAccess, _ := decodeMap(t, rec)["access_token"].(string)
	if newAccess == "" || len(rec.Result().Cookies()) == 0 {
		t.Fatal("troca deveria devolver sessão nova (access + cookie)")
	}
	newCookie := rec.Result().Cookies()[0]
	// O access antigo (deste e de qualquer aparelho) deixa de valer na hora.
	if rec := doJSON(handler, http.MethodGet, "/v1/auth/me", nil, nil, "Bearer "+tok); rec.Code != http.StatusUnauthorized {
		t.Fatalf("access antigo após troca = %d, quer 401", rec.Code)
	}
	if rec := doJSON(handler, http.MethodGet, "/v1/auth/me", nil, nil, "Bearer "+newAccess); rec.Code != http.StatusOK {
		t.Fatalf("access novo = %d %s", rec.Code, rec.Body)
	}
	if rec := doJSON(handler, http.MethodPost, "/v1/auth/refresh", nil, []*http.Cookie{otherCookie}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh da outra sessão = %d, quer 401", rec.Code)
	}
	if rec := doJSON(handler, http.MethodPost, "/v1/auth/refresh", nil, []*http.Cookie{newCookie}); rec.Code != http.StatusOK {
		t.Fatalf("refresh da sessão nova = %d", rec.Code)
	}
	if code, _ := login("ana.beatriz@aluno.didax", "nova-senha-123"); code != http.StatusOK {
		t.Fatalf("login com a senha nova = %d", code)
	}
	if code, _ := login("ana.beatriz@aluno.didax", "Didax!demo"); code != http.StatusUnauthorized {
		t.Fatalf("login com a senha antiga = %d, quer 401", code)
	}

	// Coordenação também troca (não é só professor).
	_, coordTok := login("celia@escola.didax", "Didax!demo")
	rec = doJSON(handler, http.MethodPost, "/v1/auth/password", map[string]string{
		"current_password": "Didax!demo", "new_password": "coord-nova-123",
	}, nil, "Bearer "+coordTok)
	if rec.Code != http.StatusOK {
		t.Fatalf("troca coordenação = %d %s", rec.Code, rec.Body)
	}
}

// Falsificação: sem sessão não há troca de senha.
func TestChangePasswordHTTPRequiresSession(t *testing.T) {
	handler, _ := newSessionHandler(t)
	rec := doJSON(handler, http.MethodPost, "/v1/auth/password", map[string]string{
		"current_password": "Didax!demo", "new_password": "nova-senha-123",
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem bearer = %d, quer 401", rec.Code)
	}
}

// Desativar o usuário derruba o access já emitido na hora (antes valia até
// vencer, 15 min).
func TestDisabledUserLosesAccessImmediately(t *testing.T) {
	handler, idsvc, clock := buildSessionHandler(t)
	rec := doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{"email": "ana.beatriz@aluno.didax", "password": "Didax!demo"}, nil)
	tok, _ := decodeMap(t, rec)["access_token"].(string)
	if rec := doJSON(handler, http.MethodGet, "/v1/auth/me", nil, nil, "Bearer "+tok); rec.Code != http.StatusOK {
		t.Fatalf("me antes = %d", rec.Code)
	}
	clock.T = clock.T.Add(time.Minute)
	if _, err := idsvc.SetUserStatus(t.Context(), "stu_e582edf5eced3b15", domainid.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if rec := doJSON(handler, http.MethodGet, "/v1/auth/me", nil, nil, "Bearer "+tok); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me após desativar = %d, quer 401", rec.Code)
	}
}
