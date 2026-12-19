package httpapi_test

import (
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func sessionFeatures(t *testing.T, body map[string]any) []any {
	t.Helper()
	if u, ok := body["user"].(map[string]any); ok {
		body = u
	}
	f, ok := body["features"].([]any)
	if !ok {
		t.Fatalf("features ausente ou não é lista: %v", body)
	}
	return f
}

func sessionModules(t *testing.T, body map[string]any) []any {
	t.Helper()
	if u, ok := body["user"].(map[string]any); ok {
		body = u
	}
	mods, ok := body["modules"].([]any)
	if !ok {
		t.Fatalf("modules ausente ou não é lista: %v", body)
	}
	return mods
}

// SPEC-022 MD-30: login, refresh e /me devolvem a lista explícita dos
// módulos da escola; [] é o Essencial, não "ausente".
func TestSessionCarriesModules(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mods     []school.Module
		want     []any
		writing  bool
		features []any
	}{
		{"escola anterior", nil, []any{"gestao", "fluencia"}, false, []any{}},
		{"gestão", []school.Module{school.ModuleGestao}, []any{"gestao"}, false, []any{}},
		{"core", []school.Module{}, []any{}, false, []any{}},
		{"só fluência", []school.Module{school.ModuleFluencia}, []any{"fluencia"}, false, []any{}},
		// SPEC-023 D-07: a flag da Produção Textual vai na sessão só com o
		// módulo contratado.
		{"fluência com Produção Textual liberada", []school.Module{school.ModuleFluencia}, []any{"fluencia"}, true, []any{"literacy_writing"}},
		{"flag ligada sem o módulo não vale", []school.Module{}, []any{}, true, []any{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			priv, pub, err := edjwt.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			clock := &sys.FixedClock{T: time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)}
			repo := memrepo.New()
			if err := repo.InsertSchool(t.Context(), &school.School{ID: "sch_a", Name: "A", Status: school.StatusActive, Modules: tc.mods, LiteracyWriting: tc.writing, CreatedAt: clock.T, UpdatedAt: clock.T}); err != nil {
				t.Fatal(err)
			}
			idsvc := appidentity.New(appidentity.Deps{
				Users: repo, Sessions: repo, Schools: repo,
				Signer: appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, &sys.SeqIDGen{}),
				Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: &sys.SeqIDGen{},
				RefreshTTL: 7 * 24 * time.Hour,
			})
			if _, err := idsvc.SeedDemoUsers(t.Context(), "Didax!demo"); err != nil {
				t.Fatal(err)
			}
			srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc, SchoolGate: httpapi.NewSchoolGate(repo, clock)},
				httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc), slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
			h := srv.Handler()

			rec := doJSON(h, http.MethodPost, "/v1/auth/login", map[string]string{"email": "ana@escola.didax", "password": "Didax!demo"}, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("login = %d %s", rec.Code, rec.Body)
			}
			login := decodeMap(t, rec)
			if got := sessionModules(t, login); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("login modules = %v, quer %v", got, tc.want)
			}
			if got := sessionFeatures(t, login); !reflect.DeepEqual(got, tc.features) {
				t.Fatalf("login features = %v, quer %v", got, tc.features)
			}
			ref := doJSON(h, http.MethodPost, "/v1/auth/refresh", nil, rec.Result().Cookies())
			if got := sessionModules(t, decodeMap(t, ref)); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("refresh modules = %v", got)
			}
			me := doJSON(h, http.MethodGet, "/v1/auth/me", nil, nil, "Bearer "+login["access_token"].(string))
			if me.Code != http.StatusOK {
				t.Fatalf("/me = %d %s", me.Code, me.Body)
			}
			meBody := decodeMap(t, me)
			if got := sessionModules(t, meBody); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("/me modules = %v", got)
			}
			if got := sessionFeatures(t, meBody); !reflect.DeepEqual(got, tc.features) {
				t.Fatalf("/me features = %v, quer %v", got, tc.features)
			}
		})
	}
}

// Sem gate (testes antigos, modo dev), a sessão diz "todos": a tela não
// esconde nada que o backend não bloqueie.
func TestMeWithoutGateListsAllModules(t *testing.T) {
	a := newAPI(t)
	got := sessionModules(t, decode(t, a.do(http.MethodGet, "/v1/auth/me", nil)))
	if len(got) != 2 {
		t.Fatalf("modules = %v", got)
	}
}
