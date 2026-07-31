package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	CollFluencyTasks    = "fluency_tasks"
	CollFluencyAttempts = "fluency_attempts"
)

type fluencyTaskDoc struct {
	ID         string    `bson:"_id"`
	TenantID   string    `bson:"tenant_id"`
	OwnerID    string    `bson:"owner_id"`
	Title      string    `bson:"title"`
	Subject    string    `bson:"subject"`
	Grade      string    `bson:"grade"`
	ClassIDs   []string  `bson:"class_ids"`
	Modality   string    `bson:"modality"`
	Words      []string  `bson:"words"`
	Passage    string    `bson:"passage"`
	Status     string    `bson:"status"`
	MaxSeconds int       `bson:"max_seconds"`
	CreatedAt  time.Time `bson:"created_at"`
	UpdatedAt  time.Time `bson:"updated_at"`
}

type fluencyAttemptDoc struct {
	ID           string    `bson:"_id"`
	TenantID     string    `bson:"tenant_id"`
	TaskID       string    `bson:"task_id"`
	ClassID      string    `bson:"class_id"`
	StudentID    string    `bson:"student_id"`
	StudentName  string    `bson:"student_name"`
	OwnerID      string    `bson:"owner_id"`
	AudioKey     string    `bson:"audio_key"`
	Transcript   string    `bson:"transcript"`
	Level        int       `bson:"level"`
	LevelLabel   string    `bson:"level_label"`
	Score        *float64  `bson:"score,omitempty"`
	Accuracy     float64   `bson:"accuracy"`
	Feedback     string    `bson:"feedback"`
	Errors       []string  `bson:"errors"`
	Status       string    `bson:"status"`
	CreatedAt    time.Time `bson:"created_at"`
	UpdatedAt    time.Time `bson:"updated_at"`
}

func toFluencyTaskDoc(t *fluency.Task) fluencyTaskDoc {
	return fluencyTaskDoc{
		ID: t.ID, TenantID: t.TenantID, OwnerID: t.OwnerID, Title: t.Title,
		Subject: t.Subject, Grade: t.Grade, ClassIDs: t.ClassIDs,
		Modality: string(t.Modality), Words: t.Words, Passage: t.Passage,
		Status: string(t.Status), MaxSeconds: t.MaxSeconds,
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

func fromFluencyTaskDoc(d fluencyTaskDoc) *fluency.Task {
	return &fluency.Task{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID, Title: d.Title,
		Subject: d.Subject, Grade: d.Grade, ClassIDs: d.ClassIDs,
		Modality: fluency.Modality(d.Modality), Words: d.Words, Passage: d.Passage,
		Status: fluency.Status(d.Status), MaxSeconds: d.MaxSeconds,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

func toFluencyAttemptDoc(a *fluency.Attempt) fluencyAttemptDoc {
	return fluencyAttemptDoc{
		ID: a.ID, TenantID: a.TenantID, TaskID: a.TaskID, ClassID: a.ClassID,
		StudentID: a.StudentID, StudentName: a.StudentName, OwnerID: a.OwnerID,
		AudioKey: a.AudioKey, Transcript: a.Transcript, Level: int(a.Level),
		LevelLabel: a.LevelLabel, Score: a.Score, Accuracy: a.Accuracy,
		Feedback: a.Feedback, Errors: a.Errors, Status: string(a.Status),
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
	}
}

func fromFluencyAttemptDoc(d fluencyAttemptDoc) *fluency.Attempt {
	return &fluency.Attempt{
		ID: d.ID, TenantID: d.TenantID, TaskID: d.TaskID, ClassID: d.ClassID,
		StudentID: d.StudentID, StudentName: d.StudentName, OwnerID: d.OwnerID,
		AudioKey: d.AudioKey, Transcript: d.Transcript, Level: fluency.Level(d.Level),
		LevelLabel: d.LevelLabel, Score: d.Score, Accuracy: d.Accuracy,
		Feedback: d.Feedback, Errors: d.Errors, Status: fluency.AttemptStatus(d.Status),
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

// InsertFluencyTask grava uma tarefa.
func (r *Repo) InsertFluencyTask(ctx context.Context, t *fluency.Task) error {
	_, err := r.fluencyTasks.InsertOne(ctx, toFluencyTaskDoc(t))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("tarefa já existe")
	}
	if err != nil {
		return lessonplan.Internal("falha ao gravar tarefa de fluência", err)
	}
	return nil
}

// UpdateFluencyTask atualiza uma tarefa.
func (r *Repo) UpdateFluencyTask(ctx context.Context, t *fluency.Task) error {
	res, err := r.fluencyTasks.ReplaceOne(ctx, bson.M{"_id": t.ID, "tenant_id": t.TenantID}, toFluencyTaskDoc(t))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar tarefa de fluência", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("tarefa não encontrada")
	}
	return nil
}

// FindFluencyTaskByID busca tarefa.
func (r *Repo) FindFluencyTaskByID(ctx context.Context, tenantID, id string) (*fluency.Task, error) {
	var d fluencyTaskDoc
	err := r.fluencyTasks.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("tarefa não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar tarefa de fluência", err)
	}
	return fromFluencyTaskDoc(d), nil
}

// ListFluencyTasks lista tarefas.
func (r *Repo) ListFluencyTasks(ctx context.Context, tenantID, ownerID string, filter ports.FluencyTaskFilter) ([]*fluency.Task, error) {
	q := bson.M{"tenant_id": tenantID}
	if ownerID != "" {
		q["owner_id"] = ownerID
	}
	if filter.Status != "" {
		q["status"] = string(filter.Status)
	}
	if filter.Modality != "" {
		q["modality"] = string(filter.Modality)
	}
	if filter.ClassID != "" {
		q["class_ids"] = filter.ClassID
	}
	cur, err := r.fluencyTasks.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar tarefas de fluência", err)
	}
	defer cur.Close(ctx)
	out := make([]*fluency.Task, 0)
	for cur.Next(ctx) {
		var d fluencyTaskDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar tarefa de fluência", err)
		}
		out = append(out, fromFluencyTaskDoc(d))
	}
	return out, cur.Err()
}

// InsertFluencyAttempt grava tentativa.
func (r *Repo) InsertFluencyAttempt(ctx context.Context, a *fluency.Attempt) error {
	_, err := r.fluencyAttempts.InsertOne(ctx, toFluencyAttemptDoc(a))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("tentativa já existe")
	}
	if err != nil {
		return lessonplan.Internal("falha ao gravar tentativa de fluência", err)
	}
	return nil
}

// UpdateFluencyAttempt atualiza tentativa.
func (r *Repo) UpdateFluencyAttempt(ctx context.Context, a *fluency.Attempt) error {
	res, err := r.fluencyAttempts.ReplaceOne(ctx, bson.M{"_id": a.ID, "tenant_id": a.TenantID}, toFluencyAttemptDoc(a))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar tentativa de fluência", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("tentativa não encontrada")
	}
	return nil
}

// FindFluencyAttemptByID busca tentativa.
func (r *Repo) FindFluencyAttemptByID(ctx context.Context, tenantID, id string) (*fluency.Attempt, error) {
	var d fluencyAttemptDoc
	err := r.fluencyAttempts.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("tentativa não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar tentativa de fluência", err)
	}
	return fromFluencyAttemptDoc(d), nil
}

// ListFluencyAttempts lista tentativas.
func (r *Repo) ListFluencyAttempts(ctx context.Context, tenantID string, filter ports.FluencyAttemptFilter) ([]*fluency.Attempt, error) {
	q := bson.M{"tenant_id": tenantID}
	if filter.TaskID != "" {
		q["task_id"] = filter.TaskID
	}
	if filter.StudentID != "" {
		q["student_id"] = filter.StudentID
	}
	if filter.Status != "" {
		q["status"] = string(filter.Status)
	}
	cur, err := r.fluencyAttempts.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar tentativas de fluência", err)
	}
	defer cur.Close(ctx)
	out := make([]*fluency.Attempt, 0)
	for cur.Next(ctx) {
		var d fluencyAttemptDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar tentativa de fluência", err)
		}
		out = append(out, fromFluencyAttemptDoc(d))
	}
	return out, cur.Err()
}
