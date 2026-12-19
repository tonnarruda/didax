package literacy

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// memBlobs é um armazenamento em memória.
type memBlobs struct {
	mu   sync.Mutex
	data map[string][]byte
}

func (m *memBlobs) Put(_ context.Context, k string, d []byte, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data == nil {
		m.data = map[string][]byte{}
	}
	m.data[k] = d
	return nil
}

func (m *memBlobs) Get(_ context.Context, k string) ([]byte, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.data[k]
	if !ok {
		return nil, "", lessonplan.NotFound("arquivo")
	}
	return d, "image/png", nil
}

func (m *memBlobs) Delete(_ context.Context, k string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, k)
	return nil
}

// page gera uma "foto" PNG com listras (não é uniforme).
func page(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8(230)
			if (y/20)%2 == 0 && x%7 != 0 {
				v = 60
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func handwritingFlow(t *testing.T) (*flow, *memBlobs) {
	t.Helper()
	ctx := context.Background()
	s, repo, clock := fullSvc(t)
	blobs := &memBlobs{}
	s.blobs = blobs
	f := &flow{s: s, repo: repo, clock: clock, ai: s.ai.(*ai.Fake), credits: s.credits.(*fakeCredits)}
	p := approved(t, s, prof)
	res, err := s.CreateActivity(ctx, prof, lit.ActivityInput{PromptID: p.ID, ClassIDs: []string{"cls_5a"}, Modes: []lit.Mode{lit.ModeDigital, lit.ModeHandwritten}})
	if err != nil {
		t.Fatal(err)
	}
	f.act, _ = s.PublishActivity(ctx, prof, res.Activity.ID)
	return f, blobs
}

func TestHandwritingHighConfidence(t *testing.T) {
	ctx := context.Background()
	f, blobs := handwritingFlow(t)
	f.ai.Literacy.Transcription = texto
	sub, _ := f.s.OpenSubmission(ctx, student("al1"), f.act.ID)
	if _, err := f.s.UploadHandwriting(ctx, student("al1"), sub.ID, []UploadFile{{Data: page(t, 1100, 1400)}}); err != nil {
		t.Fatal(err)
	}
	if len(blobs.data) != 1 {
		t.Fatalf("arquivos guardados = %d", len(blobs.data))
	}
	if _, err := f.s.Submit(ctx, student("al1"), sub.ID); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	// Confiança alta também espera a validação: a correção não começa sobre
	// texto que ninguém conferiu com a foto (decisão do Ton, 2026-12-16).
	if v, _ := f.s.GetSubmission(ctx, prof, sub.ID); v.Submission.Status != lit.SubmissionAwaitingValidation || len(v.Versions) != 0 {
		t.Fatalf("antes de validar = %s, %d versões", v.Submission.Status, len(v.Versions))
	}
	if _, err := f.s.ValidateTranscription(ctx, prof, sub.ID, texto); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	view, _ := f.s.GetSubmission(ctx, prof, sub.ID)
	if view.Submission.Status != lit.SubmissionCompleted || len(view.Versions) != 1 || view.Versions[0].Source != lit.SourceTranscription {
		t.Fatalf("manuscrito = %s %+v", view.Submission.Status, view.Versions)
	}
	if !strings.Contains(view.Versions[0].Content, "menino") {
		t.Fatal("versão sem o texto transcrito")
	}
	if data, _, err := f.s.GetFile(ctx, prof, sub.ID, 1); err != nil || len(data) == 0 {
		t.Fatalf("professor abre a foto = %v", err)
	}
	if _, _, err := f.s.GetFile(ctx, student("al2"), sub.ID, 1); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro aluno abre a foto = %v", err)
	}
}

// MS-14, MS-20, MS-21: confiança baixa espera validação; no 5º ano quem
// valida é o professor; edição grande sinaliza e a correção pede atenção.
func TestHandwritingLowConfidenceValidation(t *testing.T) {
	ctx := context.Background()
	f, _ := handwritingFlow(t)
	f.ai.Literacy.Transcription = texto
	f.ai.Literacy.TranscriptionConfidence = 0.6
	sub, _ := f.s.OpenSubmission(ctx, student("al1"), f.act.ID)
	_, _ = f.s.UploadHandwriting(ctx, student("al1"), sub.ID, []UploadFile{{Data: page(t, 1100, 1400)}})
	_, _ = f.s.Submit(ctx, student("al1"), sub.ID)
	f.drain(t)
	view, _ := f.s.GetSubmission(ctx, prof, sub.ID)
	if view.Submission.Status != lit.SubmissionAwaitingValidation || len(view.Versions) != 0 || f.ai.Literacy.EvaluateCalls != 0 {
		t.Fatalf("baixa confiança = %s versões %d", view.Submission.Status, len(view.Versions))
	}
	if _, err := f.s.ValidateTranscription(ctx, student("al1"), sub.ID, texto); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluna do 5º ano valida = %v", err)
	}
	edited := strings.Replace(texto, "menino que morava perto do rio", "garoto que vivia longe da praia", 1)
	if _, err := f.s.ValidateTranscription(ctx, prof, sub.ID, edited); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	view, _ = f.s.GetSubmission(ctx, prof, sub.ID)
	if !view.Submission.NeedsReview || view.Versions[0].Source != lit.SourceTranscriptionEdited || len(view.Results) != 1 || !view.Results[0].NeedsAttention {
		t.Fatalf("depois da validação = review=%v %+v", view.Submission.NeedsReview, view.Results)
	}
}

func TestHandwritingUploadValidation(t *testing.T) {
	ctx := context.Background()
	f, blobs := handwritingFlow(t)
	sub, _ := f.s.OpenSubmission(ctx, student("al1"), f.act.ID)
	cases := map[string][]UploadFile{
		"executável disfarçado": {{Data: []byte("MZ\x90\x00 isto não é imagem"), Name: "foto.jpg"}},
		"foto pequena":          {{Data: page(t, 600, 800)}},
		"páginas demais":        {{Data: page(t, 1000, 1000)}, {Data: page(t, 1000, 1000)}, {Data: page(t, 1000, 1000)}, {Data: page(t, 1000, 1000)}, {Data: page(t, 1000, 1000)}},
		"nada":                  {},
	}
	for name, files := range cases {
		if _, err := f.s.UploadHandwriting(ctx, student("al1"), sub.ID, files); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: erro = %v", name, err)
		}
	}
	if len(blobs.data) != 0 {
		t.Fatalf("upload recusado deixou arquivo: %d", len(blobs.data))
	}
	// Trocar as fotos apaga as antigas.
	_, _ = f.s.UploadHandwriting(ctx, student("al1"), sub.ID, []UploadFile{{Data: page(t, 1000, 1000)}})
	_, _ = f.s.UploadHandwriting(ctx, student("al1"), sub.ID, []UploadFile{{Data: page(t, 1000, 1000)}})
	if len(blobs.data) != 1 {
		t.Fatalf("fotos antigas não foram apagadas: %d", len(blobs.data))
	}
}
