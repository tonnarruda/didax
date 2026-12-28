package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appfluency "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestFluencySessionFlow(t *testing.T) {
	a := fluencyAPI(t)
	admin := map[string]string{
		httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a",
	}
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	aluno := map[string]string{
		httpapi.HeaderUser: "usr_al", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}

	rec := a.doAs(http.MethodPost, "/v1/fluency/texts", map[string]any{
		"grade": 3, "bncc_codes": []string{"EF35LP01"}, "body": "O gato subiu na árvore.",
	}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar texto: %d %s", rec.Code, rec.Body.String())
	}
	var txt map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &txt)
	id, _ := txt["id"].(string)
	rec = a.doAs(http.MethodPost, "/v1/fluency/texts/"+id+"/publish", map[string]any{"text_version_id": "txt_3ano_v1"}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("publicar: %d %s", rec.Code, rec.Body.String())
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions", map[string]any{
		"class_id": "cls_3a", "student_ref": "usr_al", "window_id": "win_1",
		"text_version_id": "txt_3ano_v1", "grade": 3,
	}, withIdem(prof, "idem-http-1"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar sessão: %d %s", rec.Code, rec.Body.String())
	}
	var sess map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &sess)
	sid, _ := sess["id"].(string)

	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions/"+sid+"/upload-url", map[string]any{}, prof)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload-url: %d %s", rec.Code, rec.Body.String())
	}
	var ticket map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &ticket)
	if ticket["expires_at"] == nil || ticket["signature"] == nil {
		t.Fatalf("URL assinada com TTL: %s", rec.Body.String())
	}

	req := putAudio(t, a, sid, prof)
	if req.Code != http.StatusOK {
		t.Fatalf("áudio: %d %s", req.Code, req.Body.String())
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions/"+sid+"/complete-upload", map[string]any{"checksum": appfluency.SHA256Hex(appfluency.TestWAV(0.4))}, prof)
	if rec.Code != http.StatusOK {
		t.Fatalf("complete: %d %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &sess)
	if sess["state"] != "audio_validated" {
		t.Fatalf("complete-upload deve publicar e devolver audio_validated: %v", sess["state"])
	}
	if err := a.fluency.ProcessQueued(context.Background()); err != nil {
		t.Fatal(err)
	}
	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions/"+sid, nil, prof)
	if rec.Code != http.StatusOK {
		t.Fatalf("sessão após worker: %d %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &sess)
	if sess["state"] != "pending_teacher_review" {
		t.Fatalf("estado = %v", sess["state"])
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions/"+sid+"/review", nil, aluno)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("aluno não revisa: %d", rec.Code)
	}
	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions/"+sid, nil, aluno)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("aluno não lê sessão já processada: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions/"+sid+"/audio", nil, aluno)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("aluno não ouve o próprio áudio: %d", rec.Code)
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions/"+sid+"/review", nil, prof)
	if rec.Code != http.StatusOK {
		t.Fatalf("review: %d %s", rec.Code, rec.Body.String())
	}
	var review map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &review)
	current, _ := review["current"].(map[string]any)
	draft, _ := review["ai_draft"].(map[string]any)
	tokens, _ := current["tokens"].([]any)
	if len(tokens) == 0 || draft == nil {
		t.Fatalf("revisão sem tokens ou rascunho: %s", rec.Body.String())
	}
	if review["text_body"] == nil || review["playback_url"] == nil {
		t.Fatalf("review deve trazer texto e URL de áudio: %s", rec.Body.String())
	}
	first, _ := tokens[0].(map[string]any)
	if first["start_ms"] == nil || first["end_ms"] == nil {
		t.Fatalf("token sem timestamp: %v", first)
	}
	first["status"] = "omission"
	before := current["metrics"].(map[string]any)
	beforeTier := current["classification"].(map[string]any)["suggested_tier"]
	rec = a.doAs(http.MethodPatch, "/v1/fluency/sessions/"+sid+"/review", map[string]any{
		"tokens": tokens, "prosody": 3,
	}, prof)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH review: %d %s", rec.Code, rec.Body.String())
	}
	var patched map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &patched)
	after, _ := patched["current"].(map[string]any)
	afterMetrics, _ := after["metrics"].(map[string]any)
	kept, _ := patched["ai_draft"].(map[string]any)
	if afterMetrics["pcpm"] == before["pcpm"] || afterMetrics["ppm"] == before["ppm"] || afterMetrics["accuracy_pct"] == before["accuracy_pct"] {
		t.Fatalf("PATCH deve recalcular PPM, PCPM e precisão: %s", rec.Body.String())
	}
	afterTier := after["classification"].(map[string]any)["suggested_tier"]
	if afterTier == beforeTier && beforeTier == "leitor_fluente" {
		t.Fatalf("PATCH deve recalcular a faixa: %s", rec.Body.String())
	}
	if kept == nil || kept["idempotency_key"] != draft["idempotency_key"] {
		t.Fatalf("ai_draft deve permanecer: %s", rec.Body.String())
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions/"+sid+"/consolidate", map[string]any{}, prof)
	if rec.Code != http.StatusOK {
		t.Fatalf("consolidate: %d %s", rec.Code, rec.Body.String())
	}
}

func TestFluencyStudentListShowsHistoryWithoutRawAnalysis(t *testing.T) {
	a := fluencyAPI(t)
	admin := map[string]string{
		httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a",
	}
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	aluno := map[string]string{
		httpapi.HeaderUser: "usr_al", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}

	rec := a.doAs(http.MethodPost, "/v1/fluency/texts", map[string]any{
		"grade": 3, "bncc_codes": []string{"EF35LP01"}, "body": "O gato subiu na árvore.",
	}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar texto: %d %s", rec.Code, rec.Body.String())
	}
	var txt map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &txt)
	id, _ := txt["id"].(string)
	rec = a.doAs(http.MethodPost, "/v1/fluency/texts/"+id+"/publish", map[string]any{"text_version_id": "txt_3ano_v1"}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("publicar: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions", map[string]any{
		"class_id": "cls_3a", "student_ref": "usr_al", "window_id": "win_1",
		"text_version_id": "txt_3ano_v1", "grade": 3,
	}, withIdem(prof, "idem-student-history"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar sessão: %d %s", rec.Code, rec.Body.String())
	}
	var sess map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &sess)
	sid, _ := sess["id"].(string)

	req := putAudio(t, a, sid, aluno)
	if req.Code != http.StatusOK {
		t.Fatalf("áudio: %d %s", req.Code, req.Body.String())
	}
	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions/"+sid+"/complete-upload", map[string]any{"checksum": appfluency.SHA256Hex(appfluency.TestWAV(0.4))}, aluno)
	if rec.Code != http.StatusOK {
		t.Fatalf("complete: %d %s", rec.Code, rec.Body.String())
	}
	if err := a.fluency.ProcessQueued(context.Background()); err != nil {
		t.Fatal(err)
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions", nil, aluno)
	if rec.Code != http.StatusOK {
		t.Fatalf("lista do aluno: %d %s", rec.Code, rec.Body.String())
	}
	var list map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	items, _ := list["items"].([]any)
	var found map[string]any
	for _, item := range items {
		row, _ := item.(map[string]any)
		if row["id"] == sid {
			found = row
		}
	}
	if found == nil {
		t.Fatalf("aluno vê a leitura depois do envio: %s", rec.Body.String())
	}
	if found["state"] != "pending_teacher_review" || found["created_at"] == nil || found["title"] == nil {
		t.Fatalf("lista do aluno traz estado, data e título: %v", found)
	}
	if found["accuracy_pct"] != nil || found["current"] != nil || found["ai_draft"] != nil || found["final_snapshot"] != nil || found["audio"] != nil {
		t.Fatalf("aluno não vê análise bruta antes da consolidação: %v", found)
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions/"+sid, nil, aluno)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("aluno não abre a sessão processada: %d %s", rec.Code, rec.Body.String())
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions/"+sid+"/consolidate", map[string]any{}, prof)
	if rec.Code != http.StatusOK {
		t.Fatalf("consolidate: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions", nil, aluno)
	if rec.Code != http.StatusOK {
		t.Fatalf("lista após consolidar: %d %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	items, _ = list["items"].([]any)
	found = nil
	for _, item := range items {
		row, _ := item.(map[string]any)
		if row["id"] == sid {
			found = row
		}
	}
	if found == nil || found["state"] != "consolidated" {
		t.Fatalf("aluno vê a leitura consolidada: %s", rec.Body.String())
	}
	if _, ok := found["accuracy_pct"].(float64); !ok {
		t.Fatalf("aluno vê a precisão consolidada: %v", found)
	}
	if found["current"] != nil || found["final_snapshot"] != nil || found["audio"] != nil {
		t.Fatalf("aluno continua sem análise bruta: %v", found)
	}
}

func TestFluencyReviseTextAndReprocessRoutes(t *testing.T) {
	a := fluencyAPI(t)
	admin := map[string]string{
		httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a",
	}
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	rec := a.doAs(http.MethodPost, "/v1/fluency/texts", map[string]any{
		"grade": 3, "bncc_codes": []string{"EF35LP01"}, "body": "O gato subiu na árvore.",
	}, admin)
	var txt map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &txt)
	id, _ := txt["id"].(string)
	rec = a.doAs(http.MethodPost, "/v1/fluency/texts/"+id+"/publish", map[string]any{"text_version_id": "txt_3ano_v1"}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("publicar: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodPatch, "/v1/fluency/texts/"+id, map[string]any{
		"grade": 3, "bncc_codes": []string{"EF35LP01"}, "body": "O gato subiu no muro.",
	}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("revisar texto: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodPatch, "/v1/fluency/texts/"+id, map[string]any{
		"grade": 3, "bncc_codes": []string{"EF35LP01"}, "body": "Outro.",
	}, prof)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("professor não revisa texto oficial: %d", rec.Code)
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions", map[string]any{
		"class_id": "cls_3a", "student_ref": "usr_al", "window_id": "win_1",
		"text_version_id": "txt_3ano_v1", "grade": 3,
	}, withIdem(prof, "idem-reprocess"))
	var sess map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &sess)
	sid, _ := sess["id"].(string)
	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions/"+sid+"/reprocess", map[string]any{}, prof)
	if rec.Code != http.StatusConflict {
		t.Fatalf("reprocessar sessão que não está em dead_letter: %d %s", rec.Code, rec.Body.String())
	}
}

func TestFluencyTypedTextSession(t *testing.T) {
	a := fluencyAPI(t)
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	aluno := map[string]string{
		httpapi.HeaderUser: "usr_al", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	rec := a.doAs(http.MethodPost, "/v1/fluency/sessions", map[string]any{
		"class_id": "cls_3a", "student_ref": "usr_al", "window_id": "win_1",
		"grade": 1, "assessment_type": "text", "text": "O gato dorme no sofá.",
	}, withIdem(prof, "idem-http-text"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar sessão de texto digitado: %d %s", rec.Code, rec.Body.String())
	}
	var sess map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &sess)
	sid, _ := sess["id"].(string)
	if sess["assessment_type"] != "text" {
		t.Fatalf("assessment_type = %v", sess["assessment_type"])
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions", nil, aluno)
	if rec.Code != http.StatusOK {
		t.Fatalf("aluno lista sessão: %d %s", rec.Code, rec.Body.String())
	}
	var list map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	items, _ := list["items"].([]any)
	if len(items) == 0 {
		t.Fatal("aluno precisa ver a sessão de texto")
	}
	first, _ := items[0].(map[string]any)
	if first["id"] != sid || first["text_body"] != "O gato dorme no sofá." || first["assessment_type"] != "text" {
		t.Fatalf("aluno vê o texto digitado: %v", first)
	}
}

func TestFluencyTypedWordSession(t *testing.T) {
	a := fluencyAPI(t)
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	aluno := map[string]string{
		httpapi.HeaderUser: "usr_al", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	rec := a.doAs(http.MethodPost, "/v1/fluency/sessions", map[string]any{
		"class_id": "cls_3a", "student_ref": "usr_al", "window_id": "win_1",
		"grade": 1, "assessment_type": "words", "words": []string{"casa", "bola", "pato"},
	}, withIdem(prof, "idem-http-words"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar sessão de palavras: %d %s", rec.Code, rec.Body.String())
	}
	var sess map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &sess)
	sid, _ := sess["id"].(string)
	if sess["assessment_type"] != "words" {
		t.Fatalf("assessment_type = %v", sess["assessment_type"])
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions", nil, aluno)
	if rec.Code != http.StatusOK {
		t.Fatalf("aluno lista sessão: %d %s", rec.Code, rec.Body.String())
	}
	var list map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	items, _ := list["items"].([]any)
	if len(items) == 0 {
		t.Fatal("aluno precisa ver a sessão de palavras")
	}
	first, _ := items[0].(map[string]any)
	if first["id"] != sid || first["text_body"] != "casa\nbola\npato" || first["assessment_type"] != "words" {
		t.Fatalf("aluno vê as palavras: %v", first)
	}
}

func TestFluencyTextBankRBAC(t *testing.T) {
	a := fluencyAPI(t)
	admin := map[string]string{
		httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a",
	}
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	aluno := map[string]string{
		httpapi.HeaderUser: "usr_al", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	rec := a.doAs(http.MethodPost, "/v1/fluency/texts", map[string]any{
		"grade": 3, "bncc_codes": []string{"EF35LP01"}, "body": "O gato subiu na árvore.",
	}, admin)
	var txt map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &txt)
	id, _ := txt["id"].(string)
	rec = a.doAs(http.MethodPost, "/v1/fluency/texts/"+id+"/publish", map[string]any{"text_version_id": "txt_3ano_v1"}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("publicar: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodPost, "/v1/fluency/texts", map[string]any{
		"grade": 3, "bncc_codes": []string{"EF35LP02"}, "body": "Rascunho interno.",
	}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("rascunho: %d %s", rec.Code, rec.Body.String())
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/texts", nil, prof)
	if rec.Code != http.StatusOK {
		t.Fatalf("professor lista publicados: %d %s", rec.Code, rec.Body.String())
	}
	var listed map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &listed)
	items, _ := listed["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("professor não vê rascunho: %s", rec.Body.String())
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/texts", nil, aluno)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("aluno não lista o banco: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodGet, "/v1/fluency/text-versions/txt_3ano_v1", nil, aluno)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("aluno sem sessão não lê versão: %d %s", rec.Code, rec.Body.String())
	}
}

func TestFluencyThresholdsCurateAndRead(t *testing.T) {
	a := fluencyAPI(t)
	admin := map[string]string{
		httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a",
	}
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	rec := a.doAs(http.MethodGet, "/v1/fluency/thresholds", nil, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("ler limiares: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodPost, "/v1/fluency/thresholds", map[string]any{
		"pre_reader_accuracy": 70, "beginner_accuracy_max": 89, "developing_accuracy_max": 94,
		"fluent_accuracy": 95, "min_complete_sentences": 2, "critical_omission_rate": 0.3,
		"high_syllabification": 0.25, "low_confidence": 0.6,
		"pcpm_goal_by_grade": map[string]float64{"1": 20, "2": 40, "3": 60, "4": 80, "5": 100},
	}, prof)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("professor não publica limiares: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodPost, "/v1/fluency/thresholds", map[string]any{
		"pre_reader_accuracy": 72, "beginner_accuracy_max": 89, "developing_accuracy_max": 94,
		"fluent_accuracy": 95, "min_complete_sentences": 2, "critical_omission_rate": 0.3,
		"high_syllabification": 0.25, "low_confidence": 0.6,
		"pcpm_goal_by_grade": map[string]float64{"1": 20, "2": 40, "3": 60, "4": 80, "5": 100},
	}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("publicar limiares: %d %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got["version"] != float64(1) {
		t.Fatalf("versão publicada: %s", rec.Body.String())
	}
}

func TestFluencyStudentProgressTeacherOnly(t *testing.T) {
	a := fluencyAPI(t)
	admin := map[string]string{
		httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a",
	}
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	aluno := map[string]string{
		httpapi.HeaderUser: "usr_al", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	rec := a.doAs(http.MethodPost, "/v1/fluency/texts", map[string]any{
		"grade": 3, "bncc_codes": []string{"EF35LP01"}, "body": "O gato subiu na árvore.",
	}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar texto: %d %s", rec.Code, rec.Body.String())
	}
	var txt map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &txt)
	id, _ := txt["id"].(string)
	rec = a.doAs(http.MethodPost, "/v1/fluency/texts/"+id+"/publish", map[string]any{"text_version_id": "txt_3ano_v1"}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("publicar: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions", map[string]any{
		"class_id": "cls_3a", "student_ref": "usr_al", "window_id": "janela_2026",
		"text_version_id": "txt_3ano_v1", "grade": 3,
	}, withIdem(prof, "idem-progress-http"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar sessão: %d %s", rec.Code, rec.Body.String())
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/students/usr_al/progress?class_id=cls_3a", nil, aluno)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("aluno não vê a ficha: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodGet, "/v1/fluency/students/usr_al/progress", nil, prof)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("turma obrigatória: %d %s", rec.Code, rec.Body.String())
	}
	rec = a.doAs(http.MethodGet, "/v1/fluency/students/usr_al/progress?class_id=cls_3a", nil, prof)
	if rec.Code != http.StatusOK {
		t.Fatalf("ficha do professor: %d %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got["student_ref"] != "usr_al" || got["class_id"] != "cls_3a" {
		t.Fatalf("ficha: %s", rec.Body.String())
	}
	items, _ := got["readings"].([]any)
	if len(items) != 1 {
		t.Fatalf("leituras: %s", rec.Body.String())
	}
	row, _ := items[0].(map[string]any)
	if row["created_at"] == nil || row["window_id"] != "janela_2026" || row["assessment_type"] != "text" {
		t.Fatalf("leitura da ficha: %v", row)
	}
	if row["consolidated"] != false {
		t.Fatalf("sessão ainda não consolidada: %v", row["consolidated"])
	}
}

func TestFluencySessionTimerAndDeadlinesHTTP(t *testing.T) {
	a := fluencyAPI(t)
	admin := map[string]string{
		httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a",
	}
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	aluno := map[string]string{
		httpapi.HeaderUser: "usr_al", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}

	rec := a.doAs(http.MethodPost, "/v1/fluency/texts", map[string]any{
		"grade": 3, "bncc_codes": []string{"EF35LP01"}, "body": "O gato subiu na árvore.",
	}, admin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar texto: %d %s", rec.Code, rec.Body.String())
	}
	var txt map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &txt)
	id, _ := txt["id"].(string)
	rec = a.doAs(http.MethodPost, "/v1/fluency/texts/"+id+"/publish", map[string]any{"text_version_id": "txt_3ano_v1"}, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("publicar: %d %s", rec.Code, rec.Body.String())
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions", map[string]any{
		"class_id": "cls_3a", "student_ref": "usr_al", "window_id": "win_1",
		"text_version_id": "txt_3ano_v1", "grade": 3,
	}, withIdem(prof, "idem-timer-default"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar sessão: %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created["show_timer"] != true {
		t.Fatalf("cronômetro padrão: %s", rec.Body.String())
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions", map[string]any{
		"class_id": "cls_3a", "student_ref": "usr_al", "window_id": "win_1",
		"text_version_id": "txt_3ano_v1", "grade": 3, "show_timer": false,
		"starts_at": "2026-05-21T08:00:00Z", "due_at": "2026-05-22T18:00:00Z",
	}, withIdem(prof, "idem-timer-off"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar com prazo: %d %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	sid, _ := created["id"].(string)
	if created["show_timer"] != false || created["starts_at"] == nil || created["due_at"] == nil {
		t.Fatalf("sessão com cronômetro e prazo: %s", rec.Body.String())
	}

	rec = a.doAs(http.MethodGet, "/v1/fluency/sessions", nil, aluno)
	if rec.Code != http.StatusOK {
		t.Fatalf("lista do aluno: %d %s", rec.Code, rec.Body.String())
	}
	var list map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	items, _ := list["items"].([]any)
	var found map[string]any
	for _, item := range items {
		row, _ := item.(map[string]any)
		if row["id"] == sid {
			found = row
		}
	}
	if found == nil || found["show_timer"] != false || found["starts_at"] == nil || found["due_at"] == nil {
		t.Fatalf("aluno vê cronômetro e prazo: %s", rec.Body.String())
	}

	req := putAudio(t, a, sid, aluno)
	if req.Code != http.StatusConflict {
		t.Fatalf("áudio antes do início: %d %s", req.Code, req.Body.String())
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/sessions", map[string]any{
		"class_id": "cls_3a", "student_ref": "usr_al", "window_id": "win_1",
		"text_version_id": "txt_3ano_v1", "grade": 3,
		"starts_at": "2026-05-22T18:00:00Z", "due_at": "2026-05-21T08:00:00Z",
	}, withIdem(prof, "idem-prazo-invertido"))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("prazo invertido: %d %s", rec.Code, rec.Body.String())
	}
}

func TestFluencyGenerateMaterialHTTP(t *testing.T) {
	a := fluencyAPI(t)
	prof := map[string]string{
		httpapi.HeaderUser: "usr_prof", httpapi.HeaderName: "Prof", httpapi.HeaderRole: "professor",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}
	aluno := map[string]string{
		httpapi.HeaderUser: "usr_al", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno",
		httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_3a",
	}

	rec := a.doAs(http.MethodPost, "/v1/fluency/materials/generate", map[string]any{"grade": 3, "kind": "text"}, withIdem(prof, "gen-1"))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("sem IA: %d %s", rec.Code, rec.Body.String())
	}

	a.fluency.SetMaterialAI(stubHTTPMaterialAI{})
	rec = a.doAs(http.MethodPost, "/v1/fluency/materials/generate", map[string]any{"grade": 3, "kind": "text"}, withIdem(prof, "gen-2"))
	if rec.Code != http.StatusOK {
		t.Fatalf("gerar texto: %d %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got["kind"] != "text" || got["grade"] != float64(3) || got["body"] == "" {
		t.Fatalf("rascunho: %s", rec.Body.String())
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/materials/generate", map[string]any{"grade": 3, "kind": "words"}, withIdem(prof, "gen-3"))
	if rec.Code != http.StatusOK {
		t.Fatalf("gerar lista: %d %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	words, _ := got["words"].([]any)
	if got["kind"] != "words" || len(words) == 0 {
		t.Fatalf("lista: %s", rec.Body.String())
	}

	rec = a.doAs(http.MethodPost, "/v1/fluency/materials/generate", map[string]any{"grade": 3, "kind": "text"}, withIdem(aluno, "gen-aluno"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("aluno: %d %s", rec.Code, rec.Body.String())
	}
}

type stubHTTPMaterialAI struct{}

func (stubHTTPMaterialAI) GenerateFluencyMaterial(_ context.Context, in ports.FluencyMaterialInput) (ports.GeneratedFluencyMaterial, error) {
	if in.Kind == fluency.MaterialWords {
		return ports.GeneratedFluencyMaterial{Title: "Lista gerada", Words: []string{"casa", "bola"}, BNCCCodes: []string{"EF35LP01"}}, nil
	}
	return ports.GeneratedFluencyMaterial{Title: "Texto gerado", Body: "O gato pulou a bola.", BNCCCodes: []string{"EF35LP01"}}, nil
}

func fluencyAPI(t *testing.T) *api {
	t.Helper()
	var svc *appfluency.Service
	a := newAPIWithDeps(t, nil, func(r *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		store, err := localstore.NewLocalStorage(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		svc = appfluency.New(appfluency.Deps{
			Repo: r, Blobs: store, Analyzer: appfluency.NewFakeAnalyzer(), Clock: clock, IDs: &sys.SeqIDGen{},
			Classes: appfluency.ClassesFrom(r),
		})
		deps.Fluency = svc
		sc, _ := school.New("sch_a", "Escola A", time.Now())
		sc.Modules = []school.Module{school.ModuleFluenciaLeitora}
		_ = r.InsertSchool(context.Background(), sc)
		_ = r.InsertClass(context.Background(), &classroom.Class{
			ID: "cls_3a", TenantID: "sch_a", Name: "3º A", Grade: "3º ano",
			Teachers: []classroom.Assignment{{TeacherID: "usr_prof", Subject: "Língua Portuguesa"}},
			Students: []classroom.Student{{ID: "usr_al", Name: "Aluno"}},
		})
	})
	a.fluency = svc
	return a
}

func withIdem(h map[string]string, key string) map[string]string {
	out := map[string]string{}
	for k, v := range h {
		out[k] = v
	}
	out["Idempotency-Key"] = key
	return out
}

func putAudio(t *testing.T, a *api, sid string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/v1/fluency/sessions/"+sid+"/audio", bytes.NewReader(appfluency.TestWAV(0.4)))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Content-Type", "audio/wav")
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}
