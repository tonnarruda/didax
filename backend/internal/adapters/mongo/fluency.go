package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	CollFluencyTexts      = "fluency_texts"
	CollFluencyVersions   = "fluency_text_versions"
	CollFluencySessions   = "fluency_sessions"
	CollFluencyAudit      = "fluency_audit_logs"
	CollFluencyThresholds = "fluency_thresholds"
)

type fluencyColls struct {
	texts      *mongo.Collection
	versions   *mongo.Collection
	sessions   *mongo.Collection
	audit      *mongo.Collection
	thresholds *mongo.Collection
}

func newFluencyColls(db *mongo.Database) fluencyColls {
	return fluencyColls{
		texts: db.Collection(CollFluencyTexts), versions: db.Collection(CollFluencyVersions),
		sessions: db.Collection(CollFluencySessions), audit: db.Collection(CollFluencyAudit),
		thresholds: db.Collection(CollFluencyThresholds),
	}
}

func (r *Repo) ensureFluencyIndexes(ctx context.Context) error {
	if _, err := r.flu.sessions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "idempotency_key", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "school_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "state", Value: 1}}},
		{Keys: bson.D{{Key: "state", Value: 1}, {Key: "purge_at", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollFluencySessions, err)
	}
	if _, err := r.flu.texts.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "grade", Value: 1}, {Key: "status", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollFluencyTexts, err)
	}
	if _, err := r.flu.versions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "text_id", Value: 1}, {Key: "version", Value: 1}}, Options: options.Index().SetUnique(true)},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollFluencyVersions, err)
	}
	if _, err := r.flu.thresholds.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "version", Value: 1}}, Options: options.Index().SetUnique(true)},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollFluencyThresholds, err)
	}
	return nil
}

func (r *Repo) InsertText(ctx context.Context, t *fluency.Text) error {
	_, err := r.flu.texts.InsertOne(ctx, t)
	return err
}

func (r *Repo) UpdateText(ctx context.Context, t *fluency.Text) error {
	res, err := r.flu.texts.ReplaceOne(ctx, bson.M{"_id": t.ID, "tenant_id": t.TenantID}, t)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("texto não encontrado")
	}
	return nil
}

func (r *Repo) FindText(ctx context.Context, tenantID, id string) (*fluency.Text, error) {
	var t fluency.Text
	if err := r.flu.texts.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&t); err != nil {
		return nil, lessonplan.NotFound("texto não encontrado")
	}
	return &t, nil
}

func (r *Repo) ListTexts(ctx context.Context, tenantID string, grade int) ([]*fluency.Text, error) {
	f := bson.M{"tenant_id": tenantID}
	if grade > 0 {
		f["grade"] = grade
	}
	cur, err := r.flu.texts.Find(ctx, f)
	if err != nil {
		return nil, err
	}
	var out []*fluency.Text
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) InsertTextVersion(ctx context.Context, v *fluency.TextVersion) error {
	_, err := r.flu.versions.InsertOne(ctx, v)
	return err
}

func (r *Repo) FindTextVersion(ctx context.Context, tenantID, versionID string) (*fluency.TextVersion, error) {
	var v fluency.TextVersion
	if err := r.flu.versions.FindOne(ctx, bson.M{"_id": versionID, "tenant_id": tenantID}).Decode(&v); err != nil {
		return nil, lessonplan.NotFound("versão de texto não encontrada")
	}
	return &v, nil
}

func (r *Repo) InsertFluencySession(ctx context.Context, s *fluency.Session) error {
	_, err := r.flu.sessions.InsertOne(ctx, sessionDoc(s))
	return err
}

func (r *Repo) UpdateFluencySession(ctx context.Context, s *fluency.Session) error {
	res, err := r.flu.sessions.ReplaceOne(ctx, bson.M{"_id": s.ID, "tenant_id": s.TenantID}, sessionDoc(s))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("sessão não encontrada")
	}
	return nil
}

func (r *Repo) FindFluencySession(ctx context.Context, tenantID, id string) (*fluency.Session, error) {
	var d sessionDocument
	if err := r.flu.sessions.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d); err != nil {
		return nil, lessonplan.NotFound("sessão não encontrada")
	}
	return d.session(), nil
}

func (r *Repo) FindFluencySessionByIdempotency(ctx context.Context, tenantID, key string) (*fluency.Session, error) {
	var d sessionDocument
	if err := r.flu.sessions.FindOne(ctx, bson.M{"tenant_id": tenantID, "idempotency_key": key}).Decode(&d); err != nil {
		return nil, lessonplan.NotFound("sessão não encontrada")
	}
	return d.session(), nil
}

func (r *Repo) ListFluencySessions(ctx context.Context, tenantID string, f ports.FluencySessionFilter) ([]*fluency.Session, error) {
	q := bson.M{"tenant_id": tenantID}
	if f.ClassID != "" {
		q["class_id"] = f.ClassID
	}
	if f.StudentRef != "" {
		q["student_ref"] = f.StudentRef
	}
	if f.State != "" {
		q["state"] = f.State
	}
	if f.WindowID != "" {
		q["window_id"] = f.WindowID
	}
	cur, err := r.flu.sessions.Find(ctx, q)
	if err != nil {
		return nil, err
	}
	var docs []sessionDocument
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]*fluency.Session, len(docs))
	for i, d := range docs {
		out[i] = d.session()
	}
	return out, nil
}

func (r *Repo) ListFluencySessionsByState(ctx context.Context, state fluency.SessionState) ([]*fluency.Session, error) {
	ctx = CrossTenant(ctx, "jobs da Fluência Leitora, todas as escolas")
	cur, err := r.flu.sessions.Find(ctx, bson.M{"state": state})
	if err != nil {
		return nil, err
	}
	var docs []sessionDocument
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]*fluency.Session, len(docs))
	for i, d := range docs {
		out[i] = d.session()
	}
	return out, nil
}

func (r *Repo) ListFluencySessionsDuePurge(ctx context.Context, now time.Time) ([]*fluency.Session, error) {
	ctx = CrossTenant(ctx, "expurgo de áudio da Fluência Leitora, todas as escolas")
	cur, err := r.flu.sessions.Find(ctx, bson.M{"state": fluency.StateConsolidated, "purge_at": bson.M{"$lte": now}})
	if err != nil {
		return nil, err
	}
	var docs []sessionDocument
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]*fluency.Session, len(docs))
	for i, d := range docs {
		out[i] = d.session()
	}
	return out, nil
}

func (r *Repo) InsertFluencyAudit(ctx context.Context, log fluency.AuditLog) error {
	_, err := r.flu.audit.InsertOne(ctx, log)
	return err
}

func (r *Repo) InsertFluencyThreshold(ctx context.Context, v *fluency.ThresholdVersion) error {
	_, err := r.flu.thresholds.InsertOne(ctx, v)
	return err
}

func (r *Repo) FindLatestFluencyThreshold(ctx context.Context, tenantID string) (*fluency.ThresholdVersion, error) {
	var v fluency.ThresholdVersion
	err := r.flu.thresholds.FindOne(ctx, bson.M{"tenant_id": tenantID}, options.FindOne().SetSort(bson.D{{Key: "version", Value: -1}})).Decode(&v)
	if err != nil {
		return nil, lessonplan.NotFound("tabela de limiares não encontrada")
	}
	return &v, nil
}

func (r *Repo) ListFluencyAudit(ctx context.Context, tenantID, sessionID string) ([]fluency.AuditLog, error) {
	cur, err := r.flu.audit.Find(ctx, bson.M{"tenant_id": tenantID, "session_id": sessionID})
	if err != nil {
		return nil, err
	}
	var out []fluency.AuditLog
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type sessionDocument struct {
	ID                 string               `bson:"_id"`
	TenantID           string               `bson:"tenant_id"`
	SchoolID           string               `bson:"school_id"`
	ClassID            string               `bson:"class_id"`
	StudentRef         string               `bson:"student_ref"`
	WindowID           string               `bson:"window_id"`
	TextVersionID      string               `bson:"text_version_id"`
	AssessmentType     fluency.MaterialKind `bson:"assessment_type,omitempty"`
	MaterialTitle      string               `bson:"material_title,omitempty"`
	MaterialBody       string               `bson:"material_body,omitempty"`
	Words              []string             `bson:"words,omitempty"`
	Grade              int                  `bson:"grade"`
	AccessibilityFlags []string             `bson:"accessibility_flags"`
	ShowTimer          *bool                `bson:"show_timer,omitempty"`
	StartsAt           time.Time            `bson:"starts_at,omitempty"`
	DueAt              time.Time            `bson:"due_at,omitempty"`
	State              fluency.SessionState `bson:"state"`
	IdempotencyKey     string               `bson:"idempotency_key"`
	AudioMeta          fluency.AudioMeta    `bson:"audio_meta"`
	AIDraft            *fluency.Analysis    `bson:"ai_draft"`
	Current            *fluency.Analysis    `bson:"current"`
	FinalSnapshot      *fluency.Analysis    `bson:"final_snapshot"`
	CreditReserved     bool                 `bson:"credit_reserved"`
	CreditSettled      bool                 `bson:"credit_settled"`
	CreditLedgerRef    string               `bson:"credit_ledger_ref"`
	PurgeAt            time.Time            `bson:"purge_at"`
	InvalidReason      string               `bson:"invalid_reason"`
	RetryCount         int                  `bson:"retry_count"`
	NextRetryAt        time.Time            `bson:"next_retry_at"`
	CreatedAt          time.Time            `bson:"created_at"`
	UpdatedAt          time.Time            `bson:"updated_at"`
}

func sessionDoc(s *fluency.Session) sessionDocument {
	return sessionDocument{
		ID: s.ID, TenantID: s.TenantID, SchoolID: s.SchoolID, ClassID: s.ClassID, StudentRef: s.StudentRef,
		WindowID: s.WindowID, TextVersionID: s.TextVersionID, AssessmentType: s.AssessmentType,
		MaterialTitle: s.MaterialTitle, MaterialBody: s.MaterialBody, Words: s.Words,
		Grade: s.Grade, AccessibilityFlags: s.AccessibilityFlags,
		ShowTimer: boolPtr(s.ShowTimer), StartsAt: s.StartsAt, DueAt: s.DueAt,
		State: s.State, IdempotencyKey: s.IdempotencyKey, AudioMeta: s.AudioMeta, AIDraft: s.AIDraft, Current: s.Current,
		FinalSnapshot: s.FinalSnapshot, CreditReserved: s.CreditReserved, CreditSettled: s.CreditSettled,
		CreditLedgerRef: s.CreditLedgerRef, PurgeAt: s.PurgeAt, InvalidReason: s.InvalidReason,
		RetryCount: s.RetryCount, NextRetryAt: s.NextRetryAt,
		CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
}

func (d sessionDocument) session() *fluency.Session {
	return &fluency.Session{
		ID: d.ID, TenantID: d.TenantID, SchoolID: d.SchoolID, ClassID: d.ClassID, StudentRef: d.StudentRef,
		WindowID: d.WindowID, TextVersionID: d.TextVersionID, AssessmentType: d.AssessmentType,
		MaterialTitle: d.MaterialTitle, MaterialBody: d.MaterialBody, Words: d.Words,
		Grade: d.Grade, AccessibilityFlags: d.AccessibilityFlags,
		ShowTimer: d.ShowTimer == nil || *d.ShowTimer, StartsAt: d.StartsAt, DueAt: d.DueAt,
		State: d.State, IdempotencyKey: d.IdempotencyKey, AudioMeta: d.AudioMeta, AIDraft: d.AIDraft, Current: d.Current,
		FinalSnapshot: d.FinalSnapshot, CreditReserved: d.CreditReserved, CreditSettled: d.CreditSettled,
		CreditLedgerRef: d.CreditLedgerRef, PurgeAt: d.PurgeAt, InvalidReason: d.InvalidReason,
		RetryCount: d.RetryCount, NextRetryAt: d.NextRetryAt,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

func boolPtr(v bool) *bool { return &v }
