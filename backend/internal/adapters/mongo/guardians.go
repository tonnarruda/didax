package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Portal dos responsáveis (F4-02).
const (
	CollGuardianLinks    = "guardian_links"
	CollGuardianSettings = "guardian_settings"
)

type guardianLinkDoc struct {
	ID           string          `bson:"_id"`
	TenantID     string          `bson:"tenant_id"`
	GuardianID   string          `bson:"guardian_id"`
	StudentID    string          `bson:"student_id"`
	ClassID      string          `bson:"class_id"`
	Relationship string          `bson:"relationship"`
	Status       guardian.Status `bson:"status"`
	CreatedBy    string          `bson:"created_by"`
	CreatedAt    time.Time       `bson:"created_at"`
	RevokedBy    string          `bson:"revoked_by,omitempty"`
	RevokedAt    *time.Time      `bson:"revoked_at,omitempty"`
}

type guardianSettingsDoc struct {
	ID         string    `bson:"_id"`
	TenantID   string    `bson:"tenant_id"`
	Enabled    bool      `bson:"enabled"`
	ReportCard bool      `bson:"report_card"`
	Activities bool      `bson:"activities"`
	Grades     bool      `bson:"grades"`
	UpdatedBy  string    `bson:"updated_by"`
	UpdatedAt  time.Time `bson:"updated_at"`
}

func toGuardianLinkDoc(l *guardian.Link) guardianLinkDoc {
	return guardianLinkDoc{ID: l.ID, TenantID: l.TenantID, GuardianID: l.GuardianID, StudentID: l.StudentID, ClassID: l.ClassID,
		Relationship: l.Relationship, Status: l.Status, CreatedBy: l.CreatedBy, CreatedAt: l.CreatedAt, RevokedBy: l.RevokedBy, RevokedAt: l.RevokedAt}
}

func fromGuardianLinkDoc(d guardianLinkDoc) *guardian.Link {
	return &guardian.Link{ID: d.ID, TenantID: d.TenantID, GuardianID: d.GuardianID, StudentID: d.StudentID, ClassID: d.ClassID,
		Relationship: d.Relationship, Status: d.Status, CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt, RevokedBy: d.RevokedBy, RevokedAt: d.RevokedAt}
}

// InsertGuardianLink grava um vínculo novo.
func (r *Repo) InsertGuardianLink(ctx context.Context, l *guardian.Link) error {
	if _, err := r.guardianLinks.InsertOne(ctx, toGuardianLinkDoc(l)); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return lessonplan.Conflict("vínculo já existe")
		}
		return lessonplan.Internal("falha ao gravar vínculo", err)
	}
	return nil
}

// UpdateGuardianLink regrava o vínculo (revogação).
func (r *Repo) UpdateGuardianLink(ctx context.Context, l *guardian.Link) error {
	res, err := r.guardianLinks.ReplaceOne(ctx, bson.M{"_id": l.ID, "tenant_id": l.TenantID}, toGuardianLinkDoc(l))
	if err != nil {
		return lessonplan.Internal("falha ao gravar vínculo", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("vínculo não encontrado")
	}
	return nil
}

// FindGuardianLink busca um vínculo da escola.
func (r *Repo) FindGuardianLink(ctx context.Context, tenantID, id string) (*guardian.Link, error) {
	var d guardianLinkDoc
	err := r.guardianLinks.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("vínculo não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao ler vínculo", err)
	}
	return fromGuardianLinkDoc(d), nil
}

// ListGuardianLinks lista os vínculos da escola, do mais novo para o mais antigo.
func (r *Repo) ListGuardianLinks(ctx context.Context, tenantID string, f ports.GuardianLinkFilter) ([]*guardian.Link, error) {
	q := bson.M{"tenant_id": tenantID}
	if f.GuardianID != "" {
		q["guardian_id"] = f.GuardianID
	}
	if f.StudentID != "" {
		q["student_id"] = f.StudentID
	}
	cur, err := r.guardianLinks.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar vínculos", err)
	}
	defer cur.Close(ctx)
	out := []*guardian.Link{}
	for cur.Next(ctx) {
		var d guardianLinkDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao ler vínculo", err)
		}
		out = append(out, fromGuardianLinkDoc(d))
	}
	if err := cur.Err(); err != nil {
		return nil, lessonplan.Internal("falha ao listar vínculos", err)
	}
	return out, nil
}

// GuardianSettings devolve o que a escola libera; nunca salvo é o padrão (desligado).
func (r *Repo) GuardianSettings(ctx context.Context, tenantID string) (*guardian.Settings, error) {
	var d guardianSettingsDoc
	err := r.guardianSettings.FindOne(ctx, bson.M{"_id": tenantID, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return guardian.Default(tenantID), nil
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao ler o portal dos responsáveis", err)
	}
	return &guardian.Settings{TenantID: d.TenantID, Enabled: d.Enabled, ReportCard: d.ReportCard, Activities: d.Activities,
		Grades: d.Grades, UpdatedBy: d.UpdatedBy, UpdatedAt: d.UpdatedAt}, nil
}

// SaveGuardianSettings grava o que a escola libera.
func (r *Repo) SaveGuardianSettings(ctx context.Context, s *guardian.Settings) error {
	d := guardianSettingsDoc{ID: s.TenantID, TenantID: s.TenantID, Enabled: s.Enabled, ReportCard: s.ReportCard,
		Activities: s.Activities, Grades: s.Grades, UpdatedBy: s.UpdatedBy, UpdatedAt: s.UpdatedAt}
	if _, err := r.guardianSettings.ReplaceOne(ctx, bson.M{"_id": s.TenantID, "tenant_id": s.TenantID}, d, options.Replace().SetUpsert(true)); err != nil {
		return lessonplan.Internal("falha ao gravar o portal dos responsáveis", err)
	}
	return nil
}
