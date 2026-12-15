package curriculum_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/curriculum"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

type item struct {
	ID             string `json:"id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	EducationStage string `json:"educationStage"`
	AgeGroup       string `json:"ageGroup"`
	SortOrder      int    `json:"sortOrder"`
	IsActive       bool   `json:"isActive"`
	IsMandatory    bool   `json:"isMandatory"`
}

type api struct {
	t *testing.T
	g http.Handler
}

// stack monta gateway + módulo sobre um banco descartável semeado.
func stack(t *testing.T) api {
	t.Helper()
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	ctx := context.Background()
	m := curriculum.New(mongotest.Database(t), sys.NewFixedClock(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)))
	if err := m.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	auth, err := gateway.NewDevHeaderAuthenticator("test")
	if err != nil {
		t.Fatal(err)
	}
	return api{t: t, g: gateway.New(gateway.Config{Auth: auth}, m)}
}

func (a api) do(method, path, body string, admin bool) *httptest.ResponseRecorder {
	a.t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set(gateway.DevUserHeader, "u1")
	if admin {
		req.Header.Set(gateway.DevPlatformAdminHeader, "true")
	}
	rec := httptest.NewRecorder()
	a.g.ServeHTTP(rec, req)
	return rec
}

func (a api) items(path string) []item {
	a.t.Helper()
	rec := a.do("GET", path, "", false)
	if rec.Code != 200 {
		a.t.Fatalf("GET %s = %d %s", path, rec.Code, rec.Body.String())
	}
	var out struct{ Items []item }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		a.t.Fatal(err)
	}
	return out.Items
}

func (a api) ids() (grades, subjects map[string]string) {
	a.t.Helper()
	grades, subjects = map[string]string{}, map[string]string{}
	for _, g := range a.items("/api/v1/curriculum/grade-levels") {
		grades[g.Code] = g.ID
	}
	for _, code := range []string{"EF1_03", "EF2_07", "EM_02", "EI_INF5"} {
		for _, s := range a.items("/api/v1/curriculum/grade-levels/" + grades[code] + "/subjects") {
			subjects[s.Code] = s.ID
		}
	}
	return grades, subjects
}

func codes(items []item) map[string]bool {
	out := map[string]bool{}
	for _, i := range items {
		out[i.Code] = true
	}
	return out
}

// AC-03: 17 séries ativas, EI_BER … EM_03.
func TestIntegrationAC03GradeLevels(t *testing.T) {
	a := stack(t)
	grades := a.items("/api/v1/curriculum/grade-levels")
	if len(grades) != 17 || grades[0].Code != "EI_BER" || grades[4].Code != "EI_INF5" || grades[5].Code != "EF1_01" || grades[16].Code != "EM_03" {
		t.Fatalf("%d séries: %+v", len(grades), grades)
	}
	for _, g := range grades {
		if !g.IsActive {
			t.Fatalf("inativa na lista: %+v", g)
		}
	}
	if grades[4].AgeGroup != "03" || grades[5].AgeGroup != "" {
		t.Fatalf("ageGroup: %+v %+v", grades[4], grades[5])
	}
}

// AC-04: 7º ano + Língua Portuguesa.
func TestIntegrationAC04BnccEF(t *testing.T) {
	a := stack(t)
	g, s := a.ids()
	got := codes(a.items("/api/v1/curriculum/bncc-skills?gradeLevelId=" + g["EF2_07"] + "&subjectId=" + s["POR"]))
	for _, c := range []string{"EF07LP01", "EF67LP01", "EF69LP01"} {
		if !got[c] {
			t.Errorf("falta %s", c)
		}
	}
	for _, c := range []string{"EF06LP01", "EF07MA01"} {
		if got[c] {
			t.Errorf("não deveria ter %s", c)
		}
	}
}

// AC-05: 2ª série do EM + Física.
func TestIntegrationAC05BnccEM(t *testing.T) {
	a := stack(t)
	g, s := a.ids()
	got := codes(a.items("/api/v1/curriculum/bncc-skills?gradeLevelId=" + g["EM_02"] + "&subjectId=" + s["FIS"]))
	if !got["EM13CNT101"] || got["EM13CHS101"] {
		t.Fatalf("EM_02/FIS: CNT101=%v CHS101=%v", got["EM13CNT101"], got["EM13CHS101"])
	}
}

// AC-18: Infantil 5 + Educação Infantil → 93, os 32 do grupo 03 primeiro.
func TestIntegrationAC18BnccEI(t *testing.T) {
	a := stack(t)
	g, s := a.ids()
	items := a.items("/api/v1/curriculum/bncc-skills?gradeLevelId=" + g["EI_INF5"] + "&subjectId=" + s["EI"])
	if len(items) != 93 {
		t.Fatalf("%d habilidades", len(items))
	}
	for i, it := range items {
		if (i < 32) != strings.HasPrefix(it.Code, "EI03") {
			t.Fatalf("posição %d: %s", i, it.Code)
		}
		if i > 0 && i != 32 && items[i-1].Code > it.Code {
			t.Fatalf("fora de ordem: %s antes de %s", items[i-1].Code, it.Code)
		}
	}
}

// AC-19: 7º ano + Ensino Religioso.
func TestIntegrationAC19BnccER(t *testing.T) {
	a := stack(t)
	g, s := a.ids()
	got := codes(a.items("/api/v1/curriculum/bncc-skills?gradeLevelId=" + g["EF2_07"] + "&subjectId=" + s["ER"]))
	if !got["EF07ER01"] || got["EF06ER01"] {
		t.Fatalf("EF2_07/ER: EF07ER01=%v EF06ER01=%v", got["EF07ER01"], got["EF06ER01"])
	}
}

// §5.4: erros de parâmetro e de série.
func TestIntegrationQueryErrors(t *testing.T) {
	a := stack(t)
	cases := []struct {
		path   string
		status int
		code   string
	}{
		{"/api/v1/curriculum/bncc-skills", 422, "UNPROCESSABLE"},                                   // gradeLevelId obrigatório
		{"/api/v1/curriculum/bncc-skills?gradeLevelId=abc", 422, "UNPROCESSABLE"},                  // mal formado
		{"/api/v1/curriculum/bncc-skills?gradeLevelId=507f1f77bcf86cd799439011", 404, "NOT_FOUND"}, // inexistente
		{"/api/v1/curriculum/grade-levels/abc/subjects", 422, "UNPROCESSABLE"},                     // mal formado
		{"/api/v1/curriculum/grade-levels/507f1f77bcf86cd799439011/subjects", 404, "NOT_FOUND"},    // inexistente
	}
	for _, c := range cases {
		rec := a.do("GET", c.path, "", false)
		var b httpx.ErrorBody
		_ = json.Unmarshal(rec.Body.Bytes(), &b)
		if rec.Code != c.status || b.Error.Code != c.code {
			t.Errorf("%s = %d %s", c.path, rec.Code, rec.Body.String())
		}
	}
}

// AC-08 com o serviço real, e o ciclo do backoffice: inativar tira da API, reativar devolve.
func TestIntegrationBackofficeCycle(t *testing.T) {
	a := stack(t)
	rec := a.do("PUT", "/api/v1/backoffice/curriculum/subjects/XYZ", `{"name":"x","isActive":true}`, true)
	var b httpx.ErrorBody
	_ = json.Unmarshal(rec.Body.Bytes(), &b)
	if rec.Code != 422 || len(b.Error.Details) == 0 || b.Error.Details[0].Field != "code" {
		t.Fatalf("AC-08: %d %s", rec.Code, rec.Body.String())
	}

	g, _ := a.ids()
	path := "/api/v1/curriculum/grade-levels/" + g["EF2_07"] + "/subjects"
	if !codes(a.items(path))["ER"] {
		t.Fatal("ER deveria estar no 7º ano")
	}
	if rec := a.do("PUT", "/api/v1/backoffice/curriculum/subjects/ER", `{"name":"Ensino Religioso","isActive":false}`, true); rec.Code != 200 {
		t.Fatalf("inativar ER: %d %s", rec.Code, rec.Body.String())
	}
	if codes(a.items(path))["ER"] {
		t.Fatal("ER inativa continua listada")
	}
	if rec := a.do("PUT", "/api/v1/backoffice/curriculum/subjects/ER", `{"name":"Ensino Religioso","isActive":true}`, true); rec.Code != 200 {
		t.Fatalf("reativar ER: %d", rec.Code)
	}
	if !codes(a.items(path))["ER"] {
		t.Fatal("ER reativada não voltou")
	}

	// Matriz: tirar ING do 7º ano e confirmar na listagem.
	rec = a.do("PUT", "/api/v1/backoffice/curriculum/matrix",
		`{"gradeLevelCode":"EF2_07","subjectCode":"ING","isMandatory":true,"weeklyLessonsDefault":2,"isActive":false}`, true)
	if rec.Code != 200 {
		t.Fatalf("matriz: %d %s", rec.Code, rec.Body.String())
	}
	if codes(a.items(path))["ING"] {
		t.Fatal("ING fora da matriz continua listada")
	}

	// Série: renomear e checar que o código e o grupo etário ficam.
	rec = a.do("PUT", "/api/v1/backoffice/curriculum/grade-levels/EI_INF5", `{"name":"Pré II","educationStage":"EI","sortOrder":5,"isActive":true}`, true)
	var gl item
	_ = json.Unmarshal(rec.Body.Bytes(), &gl)
	if rec.Code != 200 || gl.Code != "EI_INF5" || gl.Name != "Pré II" || gl.AgeGroup != "03" || gl.ID != g["EI_INF5"] {
		t.Fatalf("série: %d %+v", rec.Code, gl)
	}
}
