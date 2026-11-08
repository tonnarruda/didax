package httpapi_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

func TestFluencyCreatePublishSubmit(t *testing.T) {
	a := newAPI(t)

	rec := a.classDo(http.MethodPost, "/v1/classes", map[string]any{
		"name": "9º A Fluência", "subject": "Língua Portuguesa", "grade": "9º ano",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create class status=%d body=%s", rec.Code, rec.Body.String())
	}
	classID := decode(t, rec)["id"].(string)

	rec = a.classDo(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{
		"name": "Maria Silva",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("add student status=%d body=%s", rec.Code, rec.Body.String())
	}
	students := decode(t, rec)["students"].([]any)
	studentID := students[0].(map[string]any)["id"].(string)

	rec = a.do(http.MethodPost, "/v1/fluency-tasks", map[string]any{
		"title": "Ditado casa", "subject": "Língua Portuguesa", "grade": "9º ano",
		"class_ids": []string{classID}, "modality": "dictation",
		"words": []string{"casa", "bola", "sol", "mar"},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create task status=%d body=%s", rec.Code, rec.Body.String())
	}
	taskID := decode(t, rec)["id"].(string)

	rec = a.do(http.MethodPost, "/v1/fluency-tasks/"+taskID+"/publish", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("publish status=%d body=%s", rec.Code, rec.Body.String())
	}

	student := map[string]string{
		httpapi.HeaderUser: studentID, httpapi.HeaderName: "Maria Silva",
		httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a",
	}
	rec = a.doAs(http.MethodGet, "/v1/fluency-tasks", nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("student list status=%d body=%s", rec.Code, rec.Body.String())
	}
	items := decode(t, rec)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("student items=%d", len(items))
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("class_id", classID)
	part, err := w.CreateFormFile("audio", "leitura.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("casa bola sol mar")); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/v1/fluency-tasks/"+taskID+"/attempts", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	for k, v := range student {
		req.Header.Set(k, v)
	}
	rec = httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit status=%d body=%s", rec.Code, rec.Body.String())
	}
	attempt := decode(t, rec)
	if attempt["level_label"] != "Fluente" {
		t.Fatalf("level=%v score=%v", attempt["level_label"], attempt["score"])
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency-attempts?task_id="+taskID, nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("list attempts status=%d body=%s", rec.Code, rec.Body.String())
	}

	attemptID := attempt["id"].(string)
	rec = a.doAs(http.MethodGet, "/v1/fluency-attempts/"+attemptID+"/audio", nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET audio = %d body=%s", rec.Code, rec.Body.String())
	}
	cd := rec.Header().Get("Content-Disposition")
	if !strings.Contains(cd, "attachment") || strings.Contains(cd, "inline") {
		t.Fatalf("Content-Disposition = %q", cd)
	}
}

func TestFluencyNilModule(t *testing.T) {
	a := newPartialAPI(t, httpapi.Deps{})
	rec := a.do(http.MethodGet, "/v1/fluency-tasks", nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestFluencyDisabledReturnsDisclaimer(t *testing.T) {
	a := newAPI(t)
	a.srv.SetFluencyEnabled(false)
	rec := a.do(http.MethodGet, "/v1/fluency-tasks", nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d, quer 503, corpo: %s", rec.Code, rec.Body)
	}
	if errorCode(t, rec) != "feature_disabled" {
		t.Fatalf("code=%s, quer feature_disabled", errorCode(t, rec))
	}
	if !strings.Contains(rec.Body.String(), "transcrição") {
		t.Fatalf("disclaimer ausente: %s", rec.Body)
	}
}
