package config

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pemOf(t *testing.T, key any) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func edKey(t *testing.T) (ed25519.PrivateKey, string) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv, pemOf(t, priv)
}

func jwtEnv(kv ...string) map[string]string {
	return with(minimal(), append([]string{"AUTH_MODE", "jwt"}, kv...)...)
}

func load(env map[string]string) (Config, error) {
	return Load(func(k string) string { return env[k] })
}

func TestJWTKeyInline(t *testing.T) {
	priv, p := edKey(t)
	cfg, err := load(jwtEnv("JWT_PRIVATE_KEY", p))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AuthMode != AuthModeJWT || !priv.Equal(cfg.Auth.PrivateKey) {
		t.Fatal("chave lida não é a gerada")
	}
	// Painel de variáveis com \n literal no lugar da quebra de linha.
	escaped := strings.ReplaceAll(strings.TrimSpace(p), "\n", `\n`)
	cfg, err = load(jwtEnv("JWT_PRIVATE_KEY", escaped))
	if err != nil || !priv.Equal(cfg.Auth.PrivateKey) {
		t.Fatalf("PEM com \\n literal: %v", err)
	}
}

func TestJWTKeyFile(t *testing.T) {
	priv, p := edKey(t)
	f := filepath.Join(t.TempDir(), "jwt.pem")
	if err := os.WriteFile(f, []byte(p), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := load(jwtEnv("JWT_PRIVATE_KEY_FILE", f))
	if err != nil || !priv.Equal(cfg.Auth.PrivateKey) {
		t.Fatalf("arquivo: %v", err)
	}
}

func TestJWTKeyErrors(t *testing.T) {
	_, p := edKey(t)
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Split(p, "\n")[1] // conteúdo base64 da chave: nunca pode aparecer na mensagem
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"sem chave", jwtEnv(), "exige JWT_PRIVATE_KEY ou JWT_PRIVATE_KEY_FILE"},
		{"as duas", jwtEnv("JWT_PRIVATE_KEY", p, "JWT_PRIVATE_KEY_FILE", "/x.pem"), "juntas"},
		{"sem BEGIN/END", jwtEnv("JWT_PRIVATE_KEY", body), "PEM inválido"},
		{"PKCS#8 corrompido", jwtEnv("JWT_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\nAAAA\n-----END PRIVATE KEY-----"), "PKCS#8 inválida"},
		{"ECDSA", jwtEnv("JWT_PRIVATE_KEY", pemOf(t, ec)), "não é Ed25519"},
		{"arquivo inexistente", jwtEnv("JWT_PRIVATE_KEY_FILE", filepath.Join(t.TempDir(), "nao.pem")), "não foi possível ler"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := load(c.env)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("erro = %v, quero %q", err, c.want)
			}
			if strings.Contains(err.Error(), body) || strings.Contains(err.Error(), "-----BEGIN") {
				t.Fatalf("a mensagem vazou o conteúdo da chave: %v", err)
			}
		})
	}
}

// No modo dev a chave não é exigida nem lida.
func TestDevModeIgnoresKey(t *testing.T) {
	cfg, err := load(with(minimal(), "JWT_PRIVATE_KEY", "lixo"))
	if err != nil || cfg.Auth.PrivateKey != nil {
		t.Fatalf("dev: %v %v", err, cfg.Auth.PrivateKey)
	}
}

func TestAuthDurationsAndCost(t *testing.T) {
	cfg, err := load(with(minimal(), "ACCESS_TOKEN_TTL", "5m", "REFRESH_TOKEN_TTL", "24h", "INVITE_TTL", "48h", "BCRYPT_COST", "10",
		"JWT_ISSUER", "didax-hml", "JWT_AUDIENCE", "didax-api-hml"))
	if err != nil {
		t.Fatal(err)
	}
	a := cfg.Auth
	if a.AccessTokenTTL != 5*time.Minute || a.RefreshTokenTTL != 24*time.Hour || a.InviteTTL != 48*time.Hour || a.BcryptCost != 10 ||
		a.Issuer != "didax-hml" || a.Audience != "didax-api-hml" {
		t.Fatalf("auth = %+v", a)
	}
	for _, c := range []struct{ key, value string }{
		{"ACCESS_TOKEN_TTL", "30s"}, {"ACCESS_TOKEN_TTL", "2h"}, {"ACCESS_TOKEN_TTL", "15"},
		{"REFRESH_TOKEN_TTL", "30m"}, {"REFRESH_TOKEN_TTL", "721h"},
		{"INVITE_TTL", "0s"}, {"INVITE_TTL", "721h"},
		{"BCRYPT_COST", "9"}, {"BCRYPT_COST", "15"}, {"BCRYPT_COST", "doze"},
	} {
		if _, err := load(with(minimal(), c.key, c.value)); err == nil || !strings.Contains(err.Error(), c.key+"=") {
			t.Errorf("%s=%s: erro = %v", c.key, c.value, err)
		}
	}
}

func TestAppBaseURL(t *testing.T) {
	cfg, err := load(with(minimal(), "APP_BASE_URL", "http://localhost:5173/"))
	if err != nil || cfg.Auth.AppBaseURL != "http://localhost:5173" {
		t.Fatalf("barra final: %q %v", cfg.Auth.AppBaseURL, err)
	}
	if cfg, err := load(minimal()); err != nil || cfg.Auth.AppBaseURL != "" {
		t.Fatalf("local sem APP_BASE_URL: %v", err)
	}
	for _, bad := range []string{"didax-app.vercel.app", "ftp://x.com", "https://x.com/?a=1", "https://x.com/#f", "https://"} {
		if _, err := load(with(minimal(), "APP_BASE_URL", bad)); err == nil || !strings.Contains(err.Error(), "APP_BASE_URL") {
			t.Errorf("%q: erro = %v", bad, err)
		}
	}
}

// Configuração de produção completa e os três motivos do AC-35.
// productionEnv é uma configuração de produção completa (SPEC-002 AC-35, SPEC-004 §4.4).
func productionEnv(t *testing.T) map[string]string {
	t.Helper()
	_, p := edKey(t)
	return map[string]string{
		"ENV": "production", "AUTH_MODE": "jwt", "MONGO_URI": "mongodb+srv://u:p@cluster0.example.net",
		"JWT_PRIVATE_KEY": p, "APP_BASE_URL": "https://didax-app.vercel.app", "ANTHROPIC_API_KEY": "sk-teste",
	}
}

func TestProductionAuth(t *testing.T) {
	prod := productionEnv(t)
	if _, err := load(prod); err != nil {
		t.Fatalf("produção válida: %v", err)
	}
	for key, want := range map[string]string{
		"JWT_PRIVATE_KEY": "exige JWT_PRIVATE_KEY",
		"APP_BASE_URL":    "APP_BASE_URL é obrigatória",
	} {
		env := with(prod)
		delete(env, key)
		if _, err := load(env); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("sem %s: %v", key, err)
		}
	}
	if _, err := load(with(prod, "APP_BASE_URL", "http://didax-app.vercel.app")); err == nil || !strings.Contains(err.Error(), "https") {
		t.Errorf("http em produção: %v", err)
	}
	if _, err := load(with(prod, "AUTH_MODE", "dev")); err == nil || !strings.Contains(err.Error(), "BR-10") {
		t.Errorf("dev em produção: %v", err)
	}
}
