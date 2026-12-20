package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	collPlans        = "lesson_plans"
	collPlanVersions = "lesson_plan_versions"
	collLessons      = "lesson_plan_lessons"
)

func (s *Store) plansReady() {
	if s.plans == nil {
		s.plans = s.db.Collection(collPlans)
		s.planVersions = s.db.Collection(collPlanVersions)
		s.lessons = s.db.Collection(collLessons)
	}
}

// EnsurePlanIndexes cria os índices dos planos.
func (s *Store) EnsurePlanIndexes(ctx context.Context) error {
	s.plansReady()
	models := []struct {
		coll  *mongo.Collection
		model mongo.IndexModel
	}{
		{s.plans, mongo.IndexModel{Keys: bson.D{{Key: "tenantid", Value: 1}, {Key: "status", Value: 1}}, Options: options.Index().SetName("plans_tenant_status")}},
		{s.planVersions, mongo.IndexModel{Keys: bson.D{{Key: "planid", Value: 1}, {Key: "number", Value: 1}}, Options: options.Index().SetName("plan_versions_plan_number")}},
		{s.lessons, mongo.IndexModel{Keys: bson.D{{Key: "tenantid", Value: 1}, {Key: "planid", Value: 1}}, Options: options.Index().SetName("plan_lessons_tenant_plan")}},
	}
	for _, item := range models {
		if _, err := item.coll.Indexes().CreateOne(ctx, item.model); err != nil {
			return err
		}
	}
	return nil
}

// DropPlans apaga as coleções da Fase 4.
func (s *Store) DropPlans(ctx context.Context) error {
	s.plansReady()
	for _, coll := range []*mongo.Collection{s.plans, s.planVersions, s.lessons} {
		if err := coll.Drop(ctx); err != nil {
			return err
		}
	}
	return nil
}

// InsertPlan grava o plano.
func (s *Store) InsertPlan(ctx context.Context, value lessonplan.Plan) error {
	s.plansReady()
	_, err := s.plans.InsertOne(ctx, value)
	return err
}

// UpdatePlan substitui o plano.
func (s *Store) UpdatePlan(ctx context.Context, value lessonplan.Plan) error {
	s.plansReady()
	res, err := s.plans.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindPlan busca o plano na escola.
func (s *Store) FindPlan(ctx context.Context, tenantID, id string) (lessonplan.Plan, error) {
	s.plansReady()
	var value lessonplan.Plan
	err := s.plans.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListPlans lista os planos da escola.
func (s *Store) ListPlans(ctx context.Context, tenantID string) ([]lessonplan.Plan, error) {
	s.plansReady()
	return findAll[lessonplan.Plan](ctx, s.plans, bson.M{"tenantid": tenantID})
}

// DeletePlan apaga o plano.
func (s *Store) DeletePlan(ctx context.Context, tenantID, id string) error {
	s.plansReady()
	res, err := s.plans.DeleteOne(ctx, bson.M{"id": id, "tenantid": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// InsertVersion grava o retrato.
func (s *Store) InsertVersion(ctx context.Context, value lessonplan.Version) error {
	s.plansReady()
	_, err := s.planVersions.InsertOne(ctx, value)
	return err
}

// ListVersions lista os retratos.
func (s *Store) ListVersions(ctx context.Context, _, planID string) ([]lessonplan.Version, error) {
	s.plansReady()
	return findAll[lessonplan.Version](ctx, s.planVersions, bson.M{"planid": planID})
}

// FindVersion busca um retrato.
func (s *Store) FindVersion(ctx context.Context, _, planID string, number int) (lessonplan.Version, error) {
	s.plansReady()
	var value lessonplan.Version
	err := s.planVersions.FindOne(ctx, bson.M{"planid": planID, "number": number}).Decode(&value)
	return value, mapNotFound(err)
}

// InsertLesson grava a aula.
func (s *Store) InsertLesson(ctx context.Context, value lessonplan.Lesson) error {
	s.plansReady()
	_, err := s.lessons.InsertOne(ctx, value)
	return err
}

// UpdateLesson substitui a aula.
func (s *Store) UpdateLesson(ctx context.Context, value lessonplan.Lesson) error {
	s.plansReady()
	res, err := s.lessons.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindLesson busca a aula.
func (s *Store) FindLesson(ctx context.Context, tenantID, id string) (lessonplan.Lesson, error) {
	s.plansReady()
	var value lessonplan.Lesson
	err := s.lessons.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListLessons lista as aulas do plano.
func (s *Store) ListLessons(ctx context.Context, tenantID, planID string) ([]lessonplan.Lesson, error) {
	s.plansReady()
	return findAll[lessonplan.Lesson](ctx, s.lessons, bson.M{"tenantid": tenantID, "planid": planID})
}

// DeleteLesson desmarca a aula.
func (s *Store) DeleteLesson(ctx context.Context, tenantID, id string) error {
	s.plansReady()
	res, err := s.lessons.DeleteOne(ctx, bson.M{"id": id, "tenantid": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
