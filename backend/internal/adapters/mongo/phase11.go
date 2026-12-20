package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (s *Store) litCol(name string) *mongo.Collection {
	return s.db.Collection(name)
}

// EnsurePhase11Indexes cria os índices da Fase 11.
func (s *Store) EnsurePhase11Indexes(ctx context.Context) error {
	_, err := s.litCol("literacy_prompts").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}},
		Options: options.Index().SetName("literacy_prompts_tenant"),
	})
	return err
}

func insertLit[T any](ctx context.Context, coll *mongo.Collection, value T) error {
	_, err := coll.InsertOne(ctx, value)
	return err
}

func replaceLit(ctx context.Context, coll *mongo.Collection, id, tenantID string, value any) error {
	res, err := coll.ReplaceOne(ctx, bson.M{"id": id, "tenantid": tenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func findLit[T any](ctx context.Context, coll *mongo.Collection, tenantID, id string) (T, error) {
	var value T
	err := coll.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

func (s *Store) InsertLiteracyRubric(ctx context.Context, value literacy.Rubric) error {
	return insertLit(ctx, s.litCol("literacy_rubrics"), value)
}
func (s *Store) UpdateLiteracyRubric(ctx context.Context, value literacy.Rubric) error {
	return replaceLit(ctx, s.litCol("literacy_rubrics"), value.ID, value.TenantID, value)
}
func (s *Store) FindLiteracyRubric(ctx context.Context, tenantID, id string) (literacy.Rubric, error) {
	return findLit[literacy.Rubric](ctx, s.litCol("literacy_rubrics"), tenantID, id)
}
func (s *Store) ListLiteracyRubrics(ctx context.Context, tenantID string) ([]literacy.Rubric, error) {
	return findAll[literacy.Rubric](ctx, s.litCol("literacy_rubrics"), bson.M{"tenantid": tenantID})
}
func (s *Store) InsertLiteracyPrompt(ctx context.Context, value literacy.Prompt) error {
	return insertLit(ctx, s.litCol("literacy_prompts"), value)
}
func (s *Store) UpdateLiteracyPrompt(ctx context.Context, value literacy.Prompt) error {
	return replaceLit(ctx, s.litCol("literacy_prompts"), value.ID, value.TenantID, value)
}
func (s *Store) FindLiteracyPrompt(ctx context.Context, tenantID, id string) (literacy.Prompt, error) {
	return findLit[literacy.Prompt](ctx, s.litCol("literacy_prompts"), tenantID, id)
}
func (s *Store) ListLiteracyPrompts(ctx context.Context, tenantID string) ([]literacy.Prompt, error) {
	return findAll[literacy.Prompt](ctx, s.litCol("literacy_prompts"), bson.M{"tenantid": tenantID})
}
func (s *Store) InsertLiteracyActivity(ctx context.Context, value literacy.Activity) error {
	return insertLit(ctx, s.litCol("literacy_activities"), value)
}
func (s *Store) UpdateLiteracyActivity(ctx context.Context, value literacy.Activity) error {
	return replaceLit(ctx, s.litCol("literacy_activities"), value.ID, value.TenantID, value)
}
func (s *Store) FindLiteracyActivity(ctx context.Context, tenantID, id string) (literacy.Activity, error) {
	return findLit[literacy.Activity](ctx, s.litCol("literacy_activities"), tenantID, id)
}
func (s *Store) ListLiteracyActivities(ctx context.Context, tenantID string) ([]literacy.Activity, error) {
	return findAll[literacy.Activity](ctx, s.litCol("literacy_activities"), bson.M{"tenantid": tenantID})
}
func (s *Store) InsertLiteracySubmission(ctx context.Context, value literacy.Submission) error {
	return insertLit(ctx, s.litCol("literacy_submissions"), value)
}
func (s *Store) UpdateLiteracySubmission(ctx context.Context, value literacy.Submission) error {
	return replaceLit(ctx, s.litCol("literacy_submissions"), value.ID, value.TenantID, value)
}
func (s *Store) FindLiteracySubmission(ctx context.Context, tenantID, id string) (literacy.Submission, error) {
	return findLit[literacy.Submission](ctx, s.litCol("literacy_submissions"), tenantID, id)
}
func (s *Store) ListLiteracySubmissions(ctx context.Context, tenantID string) ([]literacy.Submission, error) {
	return findAll[literacy.Submission](ctx, s.litCol("literacy_submissions"), bson.M{"tenantid": tenantID})
}
func (s *Store) InsertReadingText(ctx context.Context, value literacy.ReadingText) error {
	return insertLit(ctx, s.litCol("literacy_texts"), value)
}
func (s *Store) ListReadingTexts(ctx context.Context, tenantID string) ([]literacy.ReadingText, error) {
	return findAll[literacy.ReadingText](ctx, s.litCol("literacy_texts"), bson.M{"tenantid": tenantID})
}
func (s *Store) InsertReadingActivity(ctx context.Context, value literacy.ReadingActivity) error {
	return insertLit(ctx, s.litCol("literacy_readings"), value)
}
func (s *Store) UpdateReadingActivity(ctx context.Context, value literacy.ReadingActivity) error {
	return replaceLit(ctx, s.litCol("literacy_readings"), value.ID, value.TenantID, value)
}
func (s *Store) FindReadingActivity(ctx context.Context, tenantID, id string) (literacy.ReadingActivity, error) {
	return findLit[literacy.ReadingActivity](ctx, s.litCol("literacy_readings"), tenantID, id)
}
func (s *Store) ListReadingActivities(ctx context.Context, tenantID string) ([]literacy.ReadingActivity, error) {
	return findAll[literacy.ReadingActivity](ctx, s.litCol("literacy_readings"), bson.M{"tenantid": tenantID})
}
func (s *Store) InsertReadingAttempt(ctx context.Context, value literacy.ReadingAttempt) error {
	return insertLit(ctx, s.litCol("literacy_attempts"), value)
}
func (s *Store) UpdateReadingAttempt(ctx context.Context, value literacy.ReadingAttempt) error {
	return replaceLit(ctx, s.litCol("literacy_attempts"), value.ID, value.TenantID, value)
}
func (s *Store) FindReadingAttempt(ctx context.Context, tenantID, id string) (literacy.ReadingAttempt, error) {
	return findLit[literacy.ReadingAttempt](ctx, s.litCol("literacy_attempts"), tenantID, id)
}
func (s *Store) ListReadingAttempts(ctx context.Context, tenantID string) ([]literacy.ReadingAttempt, error) {
	return findAll[literacy.ReadingAttempt](ctx, s.litCol("literacy_attempts"), bson.M{"tenantid": tenantID})
}
func (s *Store) InsertEnemTopic(ctx context.Context, value literacy.EnemTopic) error {
	return insertLit(ctx, s.litCol("literacy_enem"), value)
}
func (s *Store) FindEnemTopic(ctx context.Context, tenantID, id string) (literacy.EnemTopic, error) {
	return findLit[literacy.EnemTopic](ctx, s.litCol("literacy_enem"), tenantID, id)
}
func (s *Store) ListEnemTopics(ctx context.Context, tenantID string) ([]literacy.EnemTopic, error) {
	return findAll[literacy.EnemTopic](ctx, s.litCol("literacy_enem"), bson.M{"tenantid": tenantID})
}
func (s *Store) InsertLiteracyIntervention(ctx context.Context, value literacy.Intervention) error {
	return insertLit(ctx, s.litCol("literacy_interventions"), value)
}
func (s *Store) ListLiteracyInterventions(ctx context.Context, tenantID string) ([]literacy.Intervention, error) {
	return findAll[literacy.Intervention](ctx, s.litCol("literacy_interventions"), bson.M{"tenantid": tenantID})
}
