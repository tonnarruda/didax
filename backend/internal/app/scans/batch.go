package scans

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfimages"
)

// Limites do envio (SC-10).
const (
	MaxFiles      = 60
	MaxPhotoBytes = 15 << 20
	MaxPDFBytes   = 40 << 20
	MaxPDFPages   = 80
	// MaxBatchPages limita um lote (uma turma grande cabe com folga).
	MaxBatchPages = 300
)

// UploadFile é um arquivo enviado.
type UploadFile struct {
	Name string
	Data []byte
}

// BatchView é o lote com as páginas e as contagens (SC-24).
type BatchView struct {
	Batch  *scan.Batch
	Pages  []*scan.Page
	Counts map[scan.Status]int
}

type kind int

const (
	kindUnknown kind = iota
	kindJPEG
	kindPNG
	kindPDF
	kindHEIC
)

func sniff(b []byte) kind {
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return kindJPEG
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return kindPNG
	case bytes.HasPrefix(b, []byte("%PDF-")):
		return kindPDF
	case len(b) >= 12 && string(b[4:8]) == "ftyp":
		switch string(b[8:12]) {
		case "heic", "heix", "hevc", "heim", "heis", "mif1", "msf1":
			return kindHEIC
		}
	}
	return kindUnknown
}

// CreateBatch abre um lote vazio para a avaliação (SC-10). Os arquivos chegam
// um por requisição (AddFile): o envio grande não passa inteiro pelo proxy.
func (s *Service) CreateBatch(ctx context.Context, actor lessonplan.Actor, assessmentID string) (*BatchView, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	asm, err := s.ownAssessment(ctx, actor, assessmentID)
	if err != nil {
		return nil, err
	}
	if s.store == nil {
		return nil, lessonplan.Internal("armazenamento de scans indisponível", nil)
	}
	if _, err := answersheet.ItemsFor(asm); err != nil {
		return nil, err
	}
	batch := &scan.Batch{ID: s.ids.NewID("scb"), TenantID: actor.TenantID, OwnerID: actor.UserID, AssessmentID: asm.ID, CreatedAt: s.clock.Now()}
	if err := s.repo.InsertScanBatch(ctx, batch); err != nil {
		return nil, err
	}
	return s.view(batch, nil), nil
}

// Upload cria o lote e envia os arquivos de uma vez (testes e clientes simples).
func (s *Service) Upload(ctx context.Context, actor lessonplan.Actor, assessmentID string, files []UploadFile) (*BatchView, error) {
	if len(files) > MaxFiles {
		return nil, lessonplan.Invalid(fmt.Sprintf("envie até %d arquivos por vez", MaxFiles), lessonplan.FieldError{Field: "files", Reason: "too_many"})
	}
	v, err := s.CreateBatch(ctx, actor, assessmentID)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		if _, err := s.AddFile(ctx, actor, v.Batch.ID, f); err != nil {
			return nil, err
		}
	}
	return s.Batch(ctx, actor, v.Batch.ID)
}

// AddFile põe as páginas de uma foto ou PDF na fila do lote (SC-10, SC-11).
// Arquivo recusado vira página com falha, para aparecer no relatório do lote.
func (s *Service) AddFile(ctx context.Context, actor lessonplan.Actor, batchID string, f UploadFile) ([]*scan.Page, error) {
	batch, err := s.ownBatch(ctx, actor, batchID)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.ListScanPages(ctx, actor.TenantID, batch.ID)
	if err != nil {
		return nil, err
	}
	if len(existing) >= MaxBatchPages {
		return nil, lessonplan.Invalid(fmt.Sprintf("o lote já tem %d páginas: abra outro", MaxBatchPages), lessonplan.FieldError{Field: "file", Reason: "batch_full"})
	}
	now := s.clock.Now()
	var pages []*scan.Page
	var stored []string
	cleanup := func() {
		for _, k := range stored {
			_ = s.store.Delete(context.WithoutCancel(ctx), k)
		}
	}
	name := strings.TrimSpace(f.Name)
	if name == "" {
		name = "arquivo"
	}
	newPage := func(number int) *scan.Page {
		return &scan.Page{ID: s.ids.NewID("scp"), TenantID: actor.TenantID, OwnerID: actor.UserID, BatchID: batch.ID,
			AssessmentID: batch.AssessmentID, FileName: name, PageNumber: number, Status: scan.StatusQueued, CreatedAt: now, UpdatedAt: now}
	}
	failed := func(reason, msg string) {
		p := newPage(1)
		p.Fail(reason, now)
		p.LastError = msg
		pages = append(pages, p)
	}
	put := func(p *scan.Page, data []byte, contentType, ext string) error {
		key := path.Join(actor.TenantID, batch.AssessmentID, batch.ID, p.ID+ext)
		if err := s.store.Put(ctx, key, data, contentType); err != nil {
			return lessonplan.Internal("falha ao gravar o arquivo", err)
		}
		stored = append(stored, key)
		p.ImageKey, p.ImageType = key, contentType
		return nil
	}
	switch k := sniff(f.Data); k {
	case kindJPEG, kindPNG:
		if len(f.Data) > MaxPhotoBytes {
			failed(scan.ReasonUnsupported, "foto acima de 15 MB")
			break
		}
		ct, ext := "image/jpeg", ".jpg"
		if k == kindPNG {
			ct, ext = "image/png", ".png"
		}
		p := newPage(1)
		if err := put(p, f.Data, ct, ext); err != nil {
			return nil, err
		}
		pages = append(pages, p)
	case kindPDF:
		if len(f.Data) > MaxPDFBytes {
			failed(scan.ReasonUnsupported, "PDF acima de 40 MB")
			break
		}
		extracted, perr := pdfimages.Pages(f.Data, MaxPDFPages)
		if perr != nil {
			failed(scan.ReasonUnsupported, perr.Error())
			break
		}
		for _, pg := range extracted {
			p := newPage(pg.Number)
			if pg.Err != nil {
				p.Fail(scan.ReasonNoImage, now)
				p.LastError = pg.Err.Error()
				pages = append(pages, p)
				continue
			}
			ext := ".jpg"
			if pg.ContentType == "image/png" {
				ext = ".png"
			}
			if err := put(p, pg.Data, pg.ContentType, ext); err != nil {
				cleanup()
				return nil, err
			}
			pages = append(pages, p)
		}
	case kindHEIC:
		failed(scan.ReasonUnsupported, "foto HEIC: no iPhone, use Ajustes > Câmera > Formatos > Mais compatível, ou envie pelo navegador")
	default:
		failed(scan.ReasonUnsupported, "formato não suportado: envie JPG, PNG ou PDF")
	}
	if err := s.repo.InsertScanPages(ctx, pages); err != nil {
		cleanup()
		return nil, err
	}
	s.Wake()
	return pages, nil
}

func (s *Service) view(b *scan.Batch, pages []*scan.Page) *BatchView {
	counts := map[scan.Status]int{}
	for _, p := range pages {
		counts[p.Status]++
	}
	return &BatchView{Batch: b, Pages: pages, Counts: counts}
}

func (s *Service) ownBatch(ctx context.Context, actor lessonplan.Actor, id string) (*scan.Batch, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	b, err := s.repo.FindScanBatch(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if b.OwnerID != actor.UserID {
		return nil, lessonplan.NotFound("lote não encontrado")
	}
	return b, nil
}

func (s *Service) ownPage(ctx context.Context, actor lessonplan.Actor, id string) (*scan.Page, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	p, err := s.repo.FindScanPage(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if p.OwnerID != actor.UserID {
		return nil, lessonplan.NotFound("página não encontrada")
	}
	return p, nil
}

// Batch devolve o lote com as páginas.
func (s *Service) Batch(ctx context.Context, actor lessonplan.Actor, id string) (*BatchView, error) {
	b, err := s.ownBatch(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	pages, err := s.repo.ListScanPages(ctx, actor.TenantID, b.ID)
	if err != nil {
		return nil, err
	}
	return s.view(b, pages), nil
}

// Batches lista os lotes da avaliação.
func (s *Service) Batches(ctx context.Context, actor lessonplan.Actor, assessmentID string) ([]*BatchView, error) {
	asm, err := s.ownAssessment(ctx, actor, assessmentID)
	if err != nil {
		return nil, err
	}
	batches, err := s.repo.ListScanBatches(ctx, actor.TenantID, asm.ID)
	if err != nil {
		return nil, err
	}
	out := make([]*BatchView, 0, len(batches))
	for _, b := range batches {
		pages, err := s.repo.ListScanPages(ctx, actor.TenantID, b.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, s.view(b, pages))
	}
	return out, nil
}

// Page devolve a página (para a revisão) e as alternativas de cada questão.
func (s *Service) Page(ctx context.Context, actor lessonplan.Actor, id string) (*scan.Page, error) {
	return s.ownPage(ctx, actor, id)
}

// PageImage devolve a imagem da página.
func (s *Service) PageImage(ctx context.Context, actor lessonplan.Actor, id string) ([]byte, string, error) {
	p, err := s.ownPage(ctx, actor, id)
	if err != nil {
		return nil, "", err
	}
	if p.ImageKey == "" || s.store == nil {
		return nil, "", lessonplan.NotFound("imagem não encontrada")
	}
	data, _, err := s.store.Get(ctx, p.ImageKey)
	if err != nil {
		return nil, "", lessonplan.NotFound("imagem não encontrada")
	}
	return data, p.ImageType, nil
}

// Review aplica a revisão do professor e, sem pendência, lança a nota (SC-21).
// decisions: questão → alternativa (nil = em branco) ou nota da linha de nota.
func (s *Service) Review(ctx context.Context, actor lessonplan.Actor, id string, decisions map[int]scan.Decision) (*scan.Page, error) {
	p, err := s.ownPage(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if p.Status != scan.StatusNeedsReview {
		return nil, lessonplan.Conflict("esta página não está em revisão")
	}
	choices := map[int]int{}
	for _, a := range p.Answers {
		choices[a.ItemIndex] = len(a.Fills)
	}
	if err := p.Review(decisions, choices, actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	if p.Pending() > 0 {
		p.Reason = scan.ReasonPendingItems
		if err := s.repo.UpdateScanPage(ctx, p); err != nil {
			return nil, err
		}
		return p, nil
	}
	s.commit(ctx, p)
	if err := s.repo.UpdateScanPage(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// Reprocess devolve a página à fila (SC-23).
func (s *Service) Reprocess(ctx context.Context, actor lessonplan.Actor, id string) (*scan.Page, error) {
	p, err := s.ownPage(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !p.Open() || p.Status == scan.StatusQueued || p.Status == scan.StatusProcessing {
		return nil, lessonplan.Conflict("esta página não pode ser reprocessada")
	}
	if p.ImageKey == "" {
		return nil, lessonplan.Conflict("esta página não tem imagem para ler de novo")
	}
	now := s.clock.Now()
	p.Status, p.Reason, p.LastError, p.Attempts, p.LeaseUntil, p.UpdatedAt = scan.StatusQueued, "", "", 0, nil, now
	p.Answers, p.ReviewedBy, p.ReviewedAt = nil, "", nil
	if err := s.repo.UpdateScanPage(ctx, p); err != nil {
		return nil, err
	}
	s.Wake()
	return p, nil
}

// Discard descarta a página e apaga a imagem (SC-23).
func (s *Service) Discard(ctx context.Context, actor lessonplan.Actor, id string) (*scan.Page, error) {
	p, err := s.ownPage(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if p.Status == scan.StatusCommitted || p.Status == scan.StatusProcessing {
		return nil, lessonplan.Conflict("esta página não pode ser descartada")
	}
	if p.ImageKey != "" && s.store != nil {
		_ = s.store.Delete(ctx, p.ImageKey)
	}
	now := s.clock.Now()
	p.Status, p.ImageKey, p.ImageType, p.LeaseUntil, p.UpdatedAt = scan.StatusDiscarded, "", "", nil, now
	if err := s.repo.UpdateScanPage(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}
