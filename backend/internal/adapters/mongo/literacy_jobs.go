package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

type litJobDoc struct {
	ID             string     `bson:"_id"`
	TenantID       string     `bson:"tenant_id"`
	Kind           string     `bson:"kind"`
	SubmissionID   string     `bson:"submission_id"`
	VersionID      string     `bson:"version_id"`
	IdempotencyKey string     `bson:"idempotency_key"`
	Status         string     `bson:"status"`
	Attempts       int        `bson:"attempts"`
	MaxAttempts    int        `bson:"max_attempts"`
	NotBefore      time.Time  `bson:"not_before"`
	LeaseUntil     *time.Time `bson:"lease_until,omitempty"`
	LastError      string     `bson:"last_error,omitempty"`
	TraceID        string     `bson:"trace_id"`
	ChargedTo      string     `bson:"charged_to,omitempty"`
	ChargeKey      string     `bson:"charge_key,omitempty"`
	Feature        string     `bson:"feature,omitempty"`
	Part           string     `bson:"part,omitempty"`
	Charged        bool       `bson:"charged,omitempty"`
	CreatedAt      time.Time  `bson:"created_at"`
	UpdatedAt      time.Time  `bson:"updated_at"`
}

func toLitJobDoc(j *literacy.Job) litJobDoc {
	return litJobDoc{ID: j.ID, TenantID: j.TenantID, Kind: string(j.Kind), SubmissionID: j.SubmissionID, VersionID: j.VersionID,
		IdempotencyKey: j.IdempotencyKey, Status: string(j.Status), Attempts: j.Attempts, MaxAttempts: j.MaxAttempts, NotBefore: j.NotBefore,
		LeaseUntil: j.LeaseUntil, LastError: j.LastError, TraceID: j.TraceID, ChargedTo: j.ChargedTo, ChargeKey: j.ChargeKey, Feature: j.Feature, Part: j.Part,
		Charged: j.Charged, CreatedAt: j.CreatedAt, UpdatedAt: j.UpdatedAt}
}

func fromLitJobDoc(d litJobDoc) *literacy.Job {
	return &literacy.Job{ID: d.ID, TenantID: d.TenantID, Kind: literacy.JobKind(d.Kind), SubmissionID: d.SubmissionID, VersionID: d.VersionID,
		IdempotencyKey: d.IdempotencyKey, Status: literacy.JobStatus(d.Status), Attempts: d.Attempts, MaxAttempts: d.MaxAttempts,
		NotBefore: d.NotBefore.UTC(), LeaseUntil: utcPtr(d.LeaseUntil), LastError: d.LastError, TraceID: d.TraceID, ChargedTo: d.ChargedTo,
		ChargeKey: d.ChargeKey, Charged: d.Charged, Feature: d.Feature, Part: d.Part, CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC()}
}

// EnqueueLiteracyJob grava a tarefa, idempotente pela chave (JB-03).
func (r *Repo) EnqueueLiteracyJob(ctx context.Context, j *literacy.Job) (*literacy.Job, bool, error) {
	_, err := r.lit.jobs.InsertOne(ctx, toLitJobDoc(j))
	if err == nil {
		return j, true, nil
	}
	if !mongo.IsDuplicateKeyError(err) {
		return nil, false, lessonplan.Internal("falha ao enfileirar tarefa", err)
	}
	var d litJobDoc
	if err := r.lit.jobs.FindOne(ctx, bson.M{"tenant_id": j.TenantID, "idempotency_key": j.IdempotencyKey}).Decode(&d); err != nil {
		return nil, false, lessonplan.Internal("falha ao ler tarefa existente", err)
	}
	return fromLitJobDoc(d), false, nil
}

// ClaimLiteracyJob pega a próxima tarefa vencida, de qualquer escola.
func (r *Repo) ClaimLiteracyJob(ctx context.Context, now time.Time, lease time.Duration) (*literacy.Job, error) {
	ctx = CrossTenant(ctx, "fila de processamento do Letramento, todas as escolas (SPEC-023 JB-01)")
	filter := bson.M{"$or": []bson.M{
		{"status": bson.M{"$in": []string{string(literacy.JobQueued), string(literacy.JobWaitingPack)}}, "not_before": bson.M{"$lte": now}},
		{"status": string(literacy.JobProcessing), "lease_until": bson.M{"$lte": now}},
	}}
	update := bson.M{"$set": bson.M{"status": string(literacy.JobProcessing), "lease_until": now.Add(lease), "updated_at": now},
		"$inc": bson.M{"attempts": 1}}
	opts := options.FindOneAndUpdate().SetSort(bson.D{{Key: "created_at", Value: 1}}).SetReturnDocument(options.After)
	var d litJobDoc
	err := r.lit.jobs.FindOneAndUpdate(ctx, filter, update, opts).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao pegar tarefa da fila", err)
	}
	return fromLitJobDoc(d), nil
}

// UpdateLiteracyJob grava a tarefa.
func (r *Repo) UpdateLiteracyJob(ctx context.Context, j *literacy.Job) error {
	res, err := r.lit.jobs.ReplaceOne(ctx, bson.M{"_id": j.ID, "tenant_id": j.TenantID}, toLitJobDoc(j))
	if err != nil {
		return lessonplan.Internal("falha ao gravar tarefa", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("tarefa não encontrada")
	}
	return nil
}

// LatestLiteracyJob é a tarefa mais recente da produção.
func (r *Repo) LatestLiteracyJob(ctx context.Context, tenantID, submissionID string) (*literacy.Job, error) {
	var d litJobDoc
	err := r.lit.jobs.FindOne(ctx, bson.M{"tenant_id": tenantID, "submission_id": submissionID},
		options.FindOne().SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}})).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("tarefa não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar tarefa", err)
	}
	return fromLitJobDoc(d), nil
}
