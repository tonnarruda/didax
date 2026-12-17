package memrepo

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// scanMem guarda folhas, lotes e páginas (SPEC-021) com trava própria.
type scanMem struct {
	mu      sync.Mutex
	sheets  map[string]*answersheet.Sheet
	batches map[string]*scan.Batch
	pages   map[string]*scan.Page
	order   []string // IDs das páginas na ordem de gravação
	// sheetKey é a chave do QR das folhas (LoadOrCreateSheetKey).
	sheetKey []byte
}

func newScanMem() *scanMem {
	return &scanMem{sheets: map[string]*answersheet.Sheet{}, batches: map[string]*scan.Batch{}, pages: map[string]*scan.Page{}}
}

func cloneSheet(s *answersheet.Sheet) *answersheet.Sheet {
	out := *s
	out.Items = append([]answersheet.Item(nil), s.Items...)
	// nil é folha anterior ao embaralhamento; vazia continua vazia.
	if s.DiscItems != nil {
		out.DiscItems = append([]int{}, s.DiscItems...)
	}
	return &out
}

func clonePage(p *scan.Page) *scan.Page {
	out := *p
	out.Answers = make([]scan.Answer, len(p.Answers))
	for i, a := range p.Answers {
		a.Fills = append([]float64(nil), a.Fills...)
		out.Answers[i] = a
	}
	if p.LeaseUntil != nil {
		t := *p.LeaseUntil
		out.LeaseUntil = &t
	}
	if p.ReviewedAt != nil {
		t := *p.ReviewedAt
		out.ReviewedAt = &t
	}
	return &out
}

// InsertAnswerSheet grava a folha; uma por aluno e avaliação.
func (r *Repo) InsertAnswerSheet(_ context.Context, s *answersheet.Sheet) error {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, cur := range m.sheets {
		if cur.TenantID == s.TenantID && (cur.ID == s.ID || cur.TokenHash == s.TokenHash ||
			(cur.AssessmentID == s.AssessmentID && cur.StudentID == s.StudentID)) {
			return lessonplan.Conflict("folha de respostas já existe")
		}
	}
	m.sheets[planKey(s.TenantID, s.ID)] = cloneSheet(s)
	return nil
}

// UpdateAnswerSheet regrava a folha.
func (r *Repo) UpdateAnswerSheet(_ context.Context, s *answersheet.Sheet) error {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	key := planKey(s.TenantID, s.ID)
	if _, ok := m.sheets[key]; !ok {
		return lessonplan.NotFound("folha de respostas não encontrada")
	}
	m.sheets[key] = cloneSheet(s)
	return nil
}

// FindAnswerSheetByID busca a folha.
func (r *Repo) FindAnswerSheetByID(_ context.Context, tenantID, id string) (*answersheet.Sheet, error) {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sheets[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("folha de respostas não encontrada")
	}
	return cloneSheet(s), nil
}

// FindAnswerSheetByTokenHash acha a folha pelo hash do token do QR.
func (r *Repo) FindAnswerSheetByTokenHash(_ context.Context, tenantID, hash string) (*answersheet.Sheet, error) {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.sheets {
		if s.TenantID == tenantID && s.TokenHash == hash {
			return cloneSheet(s), nil
		}
	}
	return nil, lessonplan.NotFound("folha de respostas não encontrada")
}

// ListAnswerSheets lista as folhas da avaliação.
func (r *Repo) ListAnswerSheets(_ context.Context, tenantID, assessmentID string) ([]*answersheet.Sheet, error) {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*answersheet.Sheet
	for _, s := range m.sheets {
		if s.TenantID == tenantID && s.AssessmentID == assessmentID {
			out = append(out, cloneSheet(s))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// InsertScanBatch grava o lote.
func (r *Repo) InsertScanBatch(_ context.Context, b *scan.Batch) error {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	c := *b
	m.batches[planKey(b.TenantID, b.ID)] = &c
	return nil
}

// FindScanBatch busca o lote.
func (r *Repo) FindScanBatch(_ context.Context, tenantID, id string) (*scan.Batch, error) {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.batches[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("lote não encontrado")
	}
	c := *b
	return &c, nil
}

// ListScanBatches lista os lotes da avaliação, o mais recente primeiro.
func (r *Repo) ListScanBatches(_ context.Context, tenantID, assessmentID string) ([]*scan.Batch, error) {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*scan.Batch
	for _, b := range m.batches {
		if b.TenantID == tenantID && b.AssessmentID == assessmentID {
			c := *b
			out = append(out, &c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// InsertScanPages grava as páginas do lote.
func (r *Repo) InsertScanPages(_ context.Context, pages []*scan.Page) error {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range pages {
		key := planKey(p.TenantID, p.ID)
		m.pages[key] = clonePage(p)
		m.order = append(m.order, key)
	}
	return nil
}

// UpdateScanPage regrava a página.
func (r *Repo) UpdateScanPage(_ context.Context, p *scan.Page) error {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	key := planKey(p.TenantID, p.ID)
	if _, ok := m.pages[key]; !ok {
		return lessonplan.NotFound("página não encontrada")
	}
	m.pages[key] = clonePage(p)
	return nil
}

// FindScanPage busca a página.
func (r *Repo) FindScanPage(_ context.Context, tenantID, id string) (*scan.Page, error) {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.pages[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("página não encontrada")
	}
	return clonePage(p), nil
}

// ListScanPages lista as páginas do lote na ordem de envio.
func (r *Repo) ListScanPages(_ context.Context, tenantID, batchID string) ([]*scan.Page, error) {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*scan.Page
	for _, key := range m.order {
		p := m.pages[key]
		if p.TenantID == tenantID && p.BatchID == batchID {
			out = append(out, clonePage(p))
		}
	}
	return out, nil
}

// ClaimScanPage pega a próxima página da fila, de qualquer escola.
func (r *Repo) ClaimScanPage(_ context.Context, now time.Time, lease time.Duration) (*scan.Page, error) {
	m := r.scans
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, key := range m.order {
		p := m.pages[key]
		stale := p.Status == scan.StatusProcessing && p.LeaseUntil != nil && !p.LeaseUntil.After(now)
		if p.Status != scan.StatusQueued && !stale {
			continue
		}
		until := now.Add(lease)
		p.Status, p.LeaseUntil, p.UpdatedAt = scan.StatusProcessing, &until, now
		p.Attempts++
		return clonePage(p), nil
	}
	return nil, nil
}

var (
	_ ports.AnswerSheetRepository = (*Repo)(nil)
	_ ports.ScanRepository        = (*Repo)(nil)
)
