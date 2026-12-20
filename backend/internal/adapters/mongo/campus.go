package mongo

import (
	"context"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	collClasses      = "classes"
	collStudents     = "students"
	collEnrollments  = "enrollments"
	collTerms        = "terms"
	collAttendance   = "attendance"
	collClosures     = "gradebook_closures"
	collObservations = "observations"
	collCoordScopes  = "coordinator_scopes"
)

func (s *Store) campusReady() {
	if s.classes == nil {
		s.classes = s.db.Collection(collClasses)
		s.students = s.db.Collection(collStudents)
		s.enrollments = s.db.Collection(collEnrollments)
		s.terms = s.db.Collection(collTerms)
		s.attendance = s.db.Collection(collAttendance)
		s.closures = s.db.Collection(collClosures)
		s.observations = s.db.Collection(collObservations)
		s.coordScopes = s.db.Collection(collCoordScopes)
	}
}

// ListUsersByRole lista as contas da escola com o papel pedido.
func (s *Store) ListUsersByRole(ctx context.Context, tenantID string, role identity.Role) ([]identity.User, error) {
	cur, err := s.users.Find(ctx, bson.M{"tenant_id": tenantID, "role": role})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []userDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]identity.User, 0, len(docs))
	for _, doc := range docs {
		out = append(out, userFrom(doc))
	}
	return out, nil
}

// InsertClass grava a turma.
func (s *Store) InsertClass(ctx context.Context, value classroom.Class) error {
	s.campusReady()
	_, err := s.classes.InsertOne(ctx, value)
	return err
}

// UpdateClass substitui a turma da escola.
func (s *Store) UpdateClass(ctx context.Context, value classroom.Class) error {
	s.campusReady()
	res, err := s.classes.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindClass busca a turma na escola.
func (s *Store) FindClass(ctx context.Context, tenantID, id string) (classroom.Class, error) {
	s.campusReady()
	var value classroom.Class
	err := s.classes.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListClasses lista as turmas da escola.
func (s *Store) ListClasses(ctx context.Context, tenantID string) ([]classroom.Class, error) {
	s.campusReady()
	return findAll[classroom.Class](ctx, s.classes, bson.M{"tenantid": tenantID})
}

// InsertStudent grava o aluno.
func (s *Store) InsertStudent(ctx context.Context, value student.Student) error {
	s.campusReady()
	_, err := s.students.InsertOne(ctx, value)
	return err
}

// UpdateStudent substitui o aluno.
func (s *Store) UpdateStudent(ctx context.Context, value student.Student) error {
	s.campusReady()
	res, err := s.students.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindStudent busca o aluno na escola.
func (s *Store) FindStudent(ctx context.Context, tenantID, id string) (student.Student, error) {
	s.campusReady()
	var value student.Student
	err := s.students.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListStudents lista os alunos da escola.
func (s *Store) ListStudents(ctx context.Context, tenantID string) ([]student.Student, error) {
	s.campusReady()
	return findAll[student.Student](ctx, s.students, bson.M{"tenantid": tenantID})
}

// InsertEnrollment grava a matrícula.
func (s *Store) InsertEnrollment(ctx context.Context, value student.Enrollment) error {
	s.campusReady()
	_, err := s.enrollments.InsertOne(ctx, value)
	return err
}

// UpdateEnrollment substitui a matrícula.
func (s *Store) UpdateEnrollment(ctx context.Context, value student.Enrollment) error {
	s.campusReady()
	res, err := s.enrollments.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindEnrollment busca a matrícula na escola.
func (s *Store) FindEnrollment(ctx context.Context, tenantID, id string) (student.Enrollment, error) {
	s.campusReady()
	var value student.Enrollment
	err := s.enrollments.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListEnrollments lista as matrículas da escola.
func (s *Store) ListEnrollments(ctx context.Context, tenantID string) ([]student.Enrollment, error) {
	s.campusReady()
	return findAll[student.Enrollment](ctx, s.enrollments, bson.M{"tenantid": tenantID})
}

// SaveTerm grava o ano letivo.
func (s *Store) SaveTerm(ctx context.Context, value term.Term) error {
	s.campusReady()
	_, err := s.terms.ReplaceOne(ctx, bson.M{"tenantid": value.TenantID, "year": value.Year}, value, options.Replace().SetUpsert(true))
	return err
}

// FindTerm busca o ano letivo.
func (s *Store) FindTerm(ctx context.Context, tenantID string, year int) (term.Term, error) {
	s.campusReady()
	var value term.Term
	err := s.terms.FindOne(ctx, bson.M{"tenantid": tenantID, "year": year}).Decode(&value)
	return value, mapNotFound(err)
}

// SaveAttendance grava a chamada da turma, disciplina e data.
func (s *Store) SaveAttendance(ctx context.Context, value attendance.Session) error {
	s.campusReady()
	filter := bson.M{"tenantid": value.TenantID, "classid": value.ClassID, "subject": value.Subject, "date": value.Date}
	var current attendance.Session
	err := s.attendance.FindOne(ctx, filter).Decode(&current)
	if err == nil {
		value.ID = current.ID
		value.CreatedAt = current.CreatedAt
	}
	_, err = s.attendance.ReplaceOne(ctx, filter, value, options.Replace().SetUpsert(true))
	return err
}

// ListAttendance lista as chamadas da turma.
func (s *Store) ListAttendance(ctx context.Context, tenantID, classID string) ([]attendance.Session, error) {
	s.campusReady()
	return findAll[attendance.Session](ctx, s.attendance, bson.M{"tenantid": tenantID, "classid": classID})
}

// SaveClosure grava o fechamento do diário.
func (s *Store) SaveClosure(ctx context.Context, value gradebook.Closure) error {
	s.campusReady()
	filter := bson.M{"tenantid": value.TenantID, "classid": value.ClassID, "periodid": value.PeriodID, "subject": value.Subject}
	_, err := s.closures.ReplaceOne(ctx, filter, value, options.Replace().SetUpsert(true))
	return err
}

// FindClosure busca o fechamento do diário.
func (s *Store) FindClosure(ctx context.Context, tenantID, classID, periodID, subject string) (gradebook.Closure, error) {
	s.campusReady()
	var value gradebook.Closure
	err := s.closures.FindOne(ctx, bson.M{"tenantid": tenantID, "classid": classID, "periodid": periodID, "subject": subject}).Decode(&value)
	return value, mapNotFound(err)
}

// InsertObservation grava a observação.
func (s *Store) InsertObservation(ctx context.Context, value observation.Observation) error {
	s.campusReady()
	_, err := s.observations.InsertOne(ctx, value)
	return err
}

// UpdateObservation substitui a observação.
func (s *Store) UpdateObservation(ctx context.Context, value observation.Observation) error {
	s.campusReady()
	res, err := s.observations.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindObservation busca a observação na escola.
func (s *Store) FindObservation(ctx context.Context, tenantID, id string) (observation.Observation, error) {
	s.campusReady()
	var value observation.Observation
	err := s.observations.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListObservations lista as observações do aluno na turma.
func (s *Store) ListObservations(ctx context.Context, tenantID, classID, studentID string) ([]observation.Observation, error) {
	s.campusReady()
	return findAll[observation.Observation](ctx, s.observations, bson.M{"tenantid": tenantID, "classid": classID, "studentid": studentID})
}

// DeleteObservation apaga a observação da escola.
func (s *Store) DeleteObservation(ctx context.Context, tenantID, id string) error {
	s.campusReady()
	res, err := s.observations.DeleteOne(ctx, bson.M{"id": id, "tenantid": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

type coordScopeDoc struct {
	ID            string   `bson:"_id"`
	TenantID      string   `bson:"tenant_id"`
	CoordinatorID string   `bson:"coordinator_id"`
	ClassIDs      []string `bson:"class_ids"`
}

// SaveCoordinatorScope grava o recorte do coordenador.
func (s *Store) SaveCoordinatorScope(ctx context.Context, tenantID, coordinatorID string, classIDs []string) error {
	s.campusReady()
	id := tenantID + ":" + coordinatorID
	_, err := s.coordScopes.ReplaceOne(ctx, bson.M{"_id": id}, coordScopeDoc{
		ID: id, TenantID: tenantID, CoordinatorID: coordinatorID, ClassIDs: classIDs,
	}, options.Replace().SetUpsert(true))
	return err
}

// CoordinatorScope devolve o recorte. Vazio significa a escola inteira.
func (s *Store) CoordinatorScope(ctx context.Context, tenantID, coordinatorID string) ([]string, error) {
	s.campusReady()
	var doc coordScopeDoc
	err := s.coordScopes.FindOne(ctx, bson.M{"_id": tenantID + ":" + coordinatorID}).Decode(&doc)
	if err != nil {
		if mapNotFound(err) == ErrNotFound {
			return []string{}, nil
		}
		return nil, err
	}
	return doc.ClassIDs, nil
}

func findAll[T any](ctx context.Context, coll *mongo.Collection, filter bson.M) ([]T, error) {
	cur, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []T
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []T{}
	}
	return out, nil
}

// EnsureCampusIndexes cria os índices da estrutura da escola.
func (s *Store) EnsureCampusIndexes(ctx context.Context) error {
	s.campusReady()
	models := []struct {
		coll  *mongo.Collection
		model mongo.IndexModel
	}{
		{s.classes, mongo.IndexModel{Keys: bson.D{{Key: "tenantid", Value: 1}, {Key: "schoolyear", Value: 1}}, Options: options.Index().SetName("classes_tenant_year")}},
		{s.students, mongo.IndexModel{Keys: bson.D{{Key: "tenantid", Value: 1}, {Key: "name", Value: 1}}, Options: options.Index().SetName("students_tenant_name")}},
		{s.enrollments, mongo.IndexModel{Keys: bson.D{{Key: "tenantid", Value: 1}, {Key: "studentid", Value: 1}, {Key: "schoolyear", Value: 1}}, Options: options.Index().SetName("enrollments_tenant_student_year")}},
		{s.attendance, mongo.IndexModel{Keys: bson.D{{Key: "tenantid", Value: 1}, {Key: "classid", Value: 1}, {Key: "date", Value: 1}}, Options: options.Index().SetName("attendance_tenant_class_date")}},
		{s.observations, mongo.IndexModel{Keys: bson.D{{Key: "tenantid", Value: 1}, {Key: "classid", Value: 1}, {Key: "studentid", Value: 1}}, Options: options.Index().SetName("observations_tenant_class_student")}},
	}
	for _, item := range models {
		if _, err := item.coll.Indexes().CreateOne(ctx, item.model); err != nil {
			return err
		}
	}
	return nil
}

// DropCampus apaga as coleções da estrutura da escola.
func (s *Store) DropCampus(ctx context.Context) error {
	s.campusReady()
	for _, coll := range []*mongo.Collection{s.classes, s.students, s.enrollments, s.terms, s.attendance, s.closures, s.observations, s.coordScopes} {
		if err := coll.Drop(ctx); err != nil {
			return err
		}
	}
	return nil
}
