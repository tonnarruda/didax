package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
)

// Prova, plano e material baixam PDF direto (gerado no servidor), como anexo.
func TestPDFExportRoutes(t *testing.T) {
	a := newAPI(t)
	plan := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/assessments", assessmentPayload())
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST assessment = %d, corpo: %s", rec.Code, rec.Body)
	}
	assessmentID := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodPost, "/v1/materials", materialPayload())
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST material = %d, corpo: %s", rec.Code, rec.Body)
	}
	materialID := decode(t, rec)["id"].(string)

	for name, path := range map[string]string{
		"plano":    "/v1/lesson-plans/" + plan["id"].(string) + "/export?format=pdf",
		"prova":    "/v1/assessments/" + assessmentID + "/export?format=pdf&layout=two_column&include_answer_key=true",
		"material": "/v1/materials/" + materialID + "/export?format=pdf",
	} {
		rec := a.do(http.MethodGet, path, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: GET pdf = %d, corpo: %s", name, rec.Code, rec.Body)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/pdf" {
			t.Errorf("%s: Content-Type = %q", name, ct)
		}
		cd := rec.Header().Get("Content-Disposition")
		if !strings.HasPrefix(cd, "attachment;") || !strings.HasSuffix(cd, `.pdf"`) {
			t.Errorf("%s: Content-Disposition = %q", name, cd)
		}
		for _, r := range cd {
			if r > 127 {
				t.Errorf("%s: nome do arquivo com caractere não ASCII: %q", name, cd)
				break
			}
		}
		if !strings.HasPrefix(rec.Body.String(), "%PDF-") {
			t.Errorf("%s: corpo não é PDF: %.20q", name, rec.Body.String())
		}
	}

	rec = a.do(http.MethodGet, "/v1/materials/"+materialID+"/export?format=docx", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("material docx = %d, quer 422", rec.Code)
	}
	rec = a.do(http.MethodGet, "/v1/materials/"+materialID+"/export", nil)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("material sem format continua HTML: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}

// O DOCX da prova é um .docx de verdade (zip OOXML), não HTML renomeado.
func TestAssessmentDOCXRoute(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/assessments", assessmentPayload())
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST assessment = %d, corpo: %s", rec.Code, rec.Body)
	}
	id := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodGet, "/v1/assessments/"+id+"/export?format=docx&layout=two_column&include_answer_key=true", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET docx = %d, corpo: %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/vnd.openxmlformats-officedocument.wordprocessingml.document" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.HasSuffix(cd, `.docx"`) {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if !strings.HasPrefix(rec.Body.String(), "PK") {
		t.Errorf("corpo não é zip: %.10q", rec.Body.String())
	}
}
