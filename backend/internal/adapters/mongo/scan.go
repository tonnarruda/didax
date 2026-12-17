package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Coleções da folha de respostas com QR (SPEC-021, seção 3).
const (
	CollAnswerSheets = "answer_sheets"
	CollScanBatches  = "scan_batches"
	CollScanPages    = "scan_pages"
)

type sheetItemDoc struct {
	ItemIndex int     `bson:"item_index"`
	Type      string  `bson:"type"`
	Choices   int     `bson:"choices"`
	Points    float64 `bson:"points,omitempty"`
}

type answerSheetDoc struct {
	ID           string         `bson:"_id"`
	TenantID     string         `bson:"tenant_id"`
	OwnerID      string         `bson:"owner_id"`
	AssessmentID string         `bson:"assessment_id"`
	ClassID      string         `bson:"class_id"`
	StudentID    string         `bson:"student_id"`
	StudentName  string         `bson:"student_name"`
	Nonce        string         `bson:"nonce"`
	TokenHash    string         `bson:"token_hash"`
	Layout       string         `bson:"layout"`
	Items        []sheetItemDoc `bson:"items"`
	// DiscItems: discursivas na ordem impressa (prova embaralhada,
	// 17/12/2026). Ausente em folha anterior: vale a ordem original.
	DiscItems *[]int    `bson:"disc_items,omitempty"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}

type scanBatchDoc struct {
	ID           string    `bson:"_id"`
	TenantID     string    `bson:"tenant_id"`
	OwnerID      string    `bson:"owner_id"`
	AssessmentID string    `bson:"assessment_id"`
	CreatedAt    time.Time `bson:"created_at"`
}

type scanAnswerDoc struct {
	ItemIndex  int       `bson:"item_index"`
	Type       string    `bson:"type"`
	State      string    `bson:"state"`
	Choice     int       `bson:"choice"`
	Fills      []float64 `bson:"fills"`
	Confidence float64   `bson:"confidence"`
	Reviewed   bool      `bson:"reviewed"`
	Half       bool      `bson:"half,omitempty"`
	Points     float64   `bson:"points,omitempty"`
	Max        float64   `bson:"max,omitempty"`
	Written    bool      `bson:"written,omitempty"`
	Text       string    `bson:"text,omitempty"`
	// Number: número que o aluno viu (prova embaralhada); ausente = índice+1.
	Number int `bson:"number,omitempty"`
}

type scanPageDoc struct {
	ID           string          `bson:"_id"`
	TenantID     string          `bson:"tenant_id"`
	OwnerID      string          `bson:"owner_id"`
	BatchID      string          `bson:"batch_id"`
	AssessmentID string          `bson:"assessment_id"`
	FileName     string          `bson:"file_name"`
	PageNumber   int             `bson:"page_number"`
	Seq          int64           `bson:"seq"`
	Status       string          `bson:"status"`
	Reason       string          `bson:"reason,omitempty"`
	ImageKey     string          `bson:"image_key,omitempty"`
	ImageType    string          `bson:"image_type,omitempty"`
	Normalized   bool            `bson:"normalized"`
	SheetID      string          `bson:"sheet_id,omitempty"`
	StudentID    string          `bson:"student_id,omitempty"`
	StudentName  string          `bson:"student_name,omitempty"`
	ClassID      string          `bson:"class_id,omitempty"`
	Answers      []scanAnswerDoc `bson:"answers"`
	Sharpness    float64         `bson:"sharpness"`
	Attempts     int             `bson:"attempts"`
	LeaseUntil   *time.Time      `bson:"lease_until,omitempty"`
	SubmissionID string          `bson:"submission_id,omitempty"`
	ReviewedBy   string          `bson:"reviewed_by,omitempty"`
	ReviewedAt   *time.Time      `bson:"reviewed_at,omitempty"`
	LastError    string          `bson:"last_error,omitempty"`
	DiscPage     int             `bson:"disc_page,omitempty"`
	CreatedAt    time.Time       `bson:"created_at"`
	UpdatedAt    time.Time       `bson:"updated_at"`
}

func toAnswerSheetDoc(s *answersheet.Sheet) answerSheetDoc {
	items := make([]sheetItemDoc, len(s.Items))
	for i, it := range s.Items {
		items[i] = sheetItemDoc{ItemIndex: it.ItemIndex, Type: string(it.Type), Choices: it.Choices, Points: it.Points}
	}
	return answerSheetDoc{
		ID: s.ID, TenantID: s.TenantID, OwnerID: s.OwnerID, AssessmentID: s.AssessmentID,
		ClassID: s.ClassID, StudentID: s.StudentID, StudentName: s.StudentName, Nonce: s.Nonce,
		TokenHash: s.TokenHash, Layout: s.Layout, Items: items, DiscItems: discItemsDoc(s.DiscItems),
		CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
}

// discItemsDoc distingue folha antiga (nil, campo ausente) de lista vazia.
func discItemsDoc(v []int) *[]int {
	if v == nil {
		return nil
	}
	out := append([]int{}, v...)
	return &out
}

func fromAnswerSheetDoc(d answerSheetDoc) *answersheet.Sheet {
	items := make([]answersheet.Item, len(d.Items))
	for i, it := range d.Items {
		items[i] = answersheet.Item{ItemIndex: it.ItemIndex, Type: question.Type(it.Type), Choices: it.Choices, Points: it.Points}
	}
	return &answersheet.Sheet{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID, AssessmentID: d.AssessmentID,
		ClassID: d.ClassID, StudentID: d.StudentID, StudentName: d.StudentName, Nonce: d.Nonce,
		TokenHash: d.TokenHash, Layout: d.Layout, Items: items, DiscItems: fromDiscItemsDoc(d.DiscItems),
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

func fromDiscItemsDoc(v *[]int) []int {
	if v == nil {
		return nil
	}
	return append([]int{}, (*v)...)
}

func toScanPageDoc(p *scan.Page) scanPageDoc {
	answers := make([]scanAnswerDoc, len(p.Answers))
	for i, a := range p.Answers {
		answers[i] = scanAnswerDoc{ItemIndex: a.ItemIndex, Type: string(a.Type), State: a.State, Choice: a.Choice,
			Fills: emptyIfNilFloat(a.Fills), Confidence: a.Confidence, Reviewed: a.Reviewed, Half: a.Half, Points: a.Points, Max: a.Max,
			Written: a.Written, Text: a.Text, Number: a.Number}
	}
	return scanPageDoc{
		ID: p.ID, TenantID: p.TenantID, OwnerID: p.OwnerID, BatchID: p.BatchID, AssessmentID: p.AssessmentID,
		FileName: p.FileName, PageNumber: p.PageNumber, Seq: p.CreatedAt.UnixNano(), Status: string(p.Status), Reason: p.Reason,
		ImageKey: p.ImageKey, ImageType: p.ImageType, Normalized: p.Normalized, SheetID: p.SheetID,
		StudentID: p.StudentID, StudentName: p.StudentName, ClassID: p.ClassID, Answers: answers,
		Sharpness: p.Sharpness, Attempts: p.Attempts, LeaseUntil: p.LeaseUntil, SubmissionID: p.SubmissionID,
		ReviewedBy: p.ReviewedBy, ReviewedAt: p.ReviewedAt, LastError: p.LastError, DiscPage: p.DiscPage,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func fromScanPageDoc(d scanPageDoc) *scan.Page {
	answers := make([]scan.Answer, len(d.Answers))
	for i, a := range d.Answers {
		answers[i] = scan.Answer{ItemIndex: a.ItemIndex, Type: question.Type(a.Type), State: a.State, Choice: a.Choice,
			Fills: a.Fills, Confidence: a.Confidence, Reviewed: a.Reviewed, Half: a.Half, Points: a.Points, Max: a.Max,
			Written: a.Written, Text: a.Text, Number: a.Number}
	}
	return &scan.Page{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID, BatchID: d.BatchID, AssessmentID: d.AssessmentID,
		FileName: d.FileName, PageNumber: d.PageNumber, Status: scan.Status(d.Status), Reason: d.Reason,
		ImageKey: d.ImageKey, ImageType: d.ImageType, Normalized: d.Normalized, SheetID: d.SheetID,
		StudentID: d.StudentID, StudentName: d.StudentName, ClassID: d.ClassID, Answers: answers,
		Sharpness: d.Sharpness, Attempts: d.Attempts, LeaseUntil: d.LeaseUntil, SubmissionID: d.SubmissionID,
		ReviewedBy: d.ReviewedBy, ReviewedAt: d.ReviewedAt, LastError: d.LastError, DiscPage: d.DiscPage,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

func emptyIfNilFloat(v []float64) []float64 {
	if v == nil {
		return []float64{}
	}
	return v
}

func (r *Repo) ensureScanIndexes(ctx context.Context) error {
	if _, err := r.answerSheets.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "token_hash", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "assessment_id", Value: 1}, {Key: "student_id", Value: 1}}, Options: options.Index().SetUnique(true)},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAnswerSheets, err)
	}
	if _, err := r.scanBatches.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "assessment_id", Value: 1}, {Key: "created_at", Value: -1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollScanBatches, err)
	}
	if _, err := r.scanPages.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "batch_id", Value: 1}, {Key: "seq", Value: 1}}},
		// Fila do worker, entre escolas (SC-12).
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "lease_until", Value: 1}, {Key: "seq", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollScanPages, err)
	}
	return nil
}

// InsertAnswerSheet grava a folha; uma por aluno e avaliação (índice único).
func (r *Repo) InsertAnswerSheet(ctx context.Context, s *answersheet.Sheet) error {
	if _, err := r.answerSheets.InsertOne(ctx, toAnswerSheetDoc(s)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("folha de respostas já existe")
		}
		return lessonplan.Internal("falha ao gravar folha de respostas", err)
	}
	return nil
}

// UpdateAnswerSheet regrava a folha.
func (r *Repo) UpdateAnswerSheet(ctx context.Context, s *answersheet.Sheet) error {
	res, err := r.answerSheets.ReplaceOne(ctx, bson.M{"_id": s.ID, "tenant_id": s.TenantID}, toAnswerSheetDoc(s))
	if err != nil {
		return lessonplan.Internal("falha ao gravar folha de respostas", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("folha de respostas não encontrada")
	}
	return nil
}

func (r *Repo) findSheet(ctx context.Context, filter bson.M) (*answersheet.Sheet, error) {
	var d answerSheetDoc
	err := r.answerSheets.FindOne(ctx, filter).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("folha de respostas não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar folha de respostas", err)
	}
	return fromAnswerSheetDoc(d), nil
}

// FindAnswerSheetByID busca a folha.
func (r *Repo) FindAnswerSheetByID(ctx context.Context, tenantID, id string) (*answersheet.Sheet, error) {
	return r.findSheet(ctx, bson.M{"_id": id, "tenant_id": tenantID})
}

// FindAnswerSheetByTokenHash acha a folha pelo hash do token do QR.
func (r *Repo) FindAnswerSheetByTokenHash(ctx context.Context, tenantID, hash string) (*answersheet.Sheet, error) {
	return r.findSheet(ctx, bson.M{"tenant_id": tenantID, "token_hash": hash})
}

// ListAnswerSheets lista as folhas da avaliação.
func (r *Repo) ListAnswerSheets(ctx context.Context, tenantID, assessmentID string) ([]*answersheet.Sheet, error) {
	cur, err := r.answerSheets.Find(ctx, bson.M{"tenant_id": tenantID, "assessment_id": assessmentID})
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar folhas de respostas", err)
	}
	var docs []answerSheetDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao listar folhas de respostas", err)
	}
	out := make([]*answersheet.Sheet, len(docs))
	for i, d := range docs {
		out[i] = fromAnswerSheetDoc(d)
	}
	return out, nil
}

// InsertScanBatch grava o lote.
func (r *Repo) InsertScanBatch(ctx context.Context, b *scan.Batch) error {
	if _, err := r.scanBatches.InsertOne(ctx, scanBatchDoc{ID: b.ID, TenantID: b.TenantID, OwnerID: b.OwnerID,
		AssessmentID: b.AssessmentID, CreatedAt: b.CreatedAt}); err != nil {
		return lessonplan.Internal("falha ao gravar lote", err)
	}
	return nil
}

func fromScanBatchDoc(d scanBatchDoc) *scan.Batch {
	return &scan.Batch{ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID, AssessmentID: d.AssessmentID, CreatedAt: d.CreatedAt}
}

// FindScanBatch busca o lote.
func (r *Repo) FindScanBatch(ctx context.Context, tenantID, id string) (*scan.Batch, error) {
	var d scanBatchDoc
	err := r.scanBatches.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("lote não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar lote", err)
	}
	return fromScanBatchDoc(d), nil
}

// ListScanBatches lista os lotes da avaliação, o mais recente primeiro.
func (r *Repo) ListScanBatches(ctx context.Context, tenantID, assessmentID string) ([]*scan.Batch, error) {
	cur, err := r.scanBatches.Find(ctx, bson.M{"tenant_id": tenantID, "assessment_id": assessmentID},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(200))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar lotes", err)
	}
	var docs []scanBatchDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao listar lotes", err)
	}
	out := make([]*scan.Batch, len(docs))
	for i, d := range docs {
		out[i] = fromScanBatchDoc(d)
	}
	return out, nil
}

// InsertScanPages grava as páginas do lote.
func (r *Repo) InsertScanPages(ctx context.Context, pages []*scan.Page) error {
	if len(pages) == 0 {
		return nil
	}
	docs := make([]any, len(pages))
	for i, p := range pages {
		d := toScanPageDoc(p)
		d.Seq += int64(i) // páginas gravadas no mesmo instante mantêm a ordem
		docs[i] = d
	}
	if _, err := r.scanPages.InsertMany(ctx, docs); err != nil {
		return lessonplan.Internal("falha ao gravar páginas", err)
	}
	return nil
}

// UpdateScanPage regrava a página, sem mexer na ordem.
func (r *Repo) UpdateScanPage(ctx context.Context, p *scan.Page) error {
	d := toScanPageDoc(p)
	set, err := toBSONMap(d)
	if err != nil {
		return lessonplan.Internal("falha ao gravar página", err)
	}
	delete(set, "_id")
	delete(set, "seq")
	unset := bson.M{}
	for _, f := range []string{"reason", "image_key", "image_type", "sheet_id", "student_id", "student_name", "class_id", "lease_until", "submission_id", "reviewed_by", "reviewed_at", "last_error"} {
		if _, ok := set[f]; !ok {
			unset[f] = ""
		}
	}
	update := bson.M{"$set": set}
	if len(unset) > 0 {
		update["$unset"] = unset
	}
	res, err := r.scanPages.UpdateOne(ctx, bson.M{"_id": p.ID, "tenant_id": p.TenantID}, update)
	if err != nil {
		return lessonplan.Internal("falha ao gravar página", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("página não encontrada")
	}
	return nil
}

func toBSONMap(v any) (bson.M, error) {
	raw, err := bson.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m bson.M
	return m, bson.Unmarshal(raw, &m)
}

// FindScanPage busca a página.
func (r *Repo) FindScanPage(ctx context.Context, tenantID, id string) (*scan.Page, error) {
	var d scanPageDoc
	err := r.scanPages.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("página não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar página", err)
	}
	return fromScanPageDoc(d), nil
}

// ListScanPages lista as páginas do lote na ordem de envio.
func (r *Repo) ListScanPages(ctx context.Context, tenantID, batchID string) ([]*scan.Page, error) {
	cur, err := r.scanPages.Find(ctx, bson.M{"tenant_id": tenantID, "batch_id": batchID},
		options.Find().SetSort(bson.D{{Key: "seq", Value: 1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar páginas", err)
	}
	var docs []scanPageDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao listar páginas", err)
	}
	out := make([]*scan.Page, len(docs))
	for i, d := range docs {
		out[i] = fromScanPageDoc(d)
	}
	return out, nil
}

// ClaimScanPage pega a próxima página da fila, de qualquer escola.
func (r *Repo) ClaimScanPage(ctx context.Context, now time.Time, lease time.Duration) (*scan.Page, error) {
	ctx = CrossTenant(ctx, "fila de leitura das folhas de resposta, todas as escolas (SPEC-021 SC-12)")
	filter := bson.M{"$or": []bson.M{
		{"status": string(scan.StatusQueued)},
		{"status": string(scan.StatusProcessing), "lease_until": bson.M{"$lte": now}},
	}}
	update := bson.M{
		"$set": bson.M{"status": string(scan.StatusProcessing), "lease_until": now.Add(lease), "updated_at": now},
		"$inc": bson.M{"attempts": 1},
	}
	opts := options.FindOneAndUpdate().SetSort(bson.D{{Key: "seq", Value: 1}}).SetReturnDocument(options.After)
	var d scanPageDoc
	err := r.scanPages.FindOneAndUpdate(ctx, filter, update, opts).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao pegar página da fila", err)
	}
	return fromScanPageDoc(d), nil
}

var (
	_ ports.AnswerSheetRepository = (*Repo)(nil)
	_ ports.ScanRepository        = (*Repo)(nil)
)
