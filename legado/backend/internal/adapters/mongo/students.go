package mongo

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Cadastro único do aluno e matrícula (SPEC-025).
const (
	CollStudents    = "students"
	CollEnrollments = "enrollments"
)

func (r *Repo) studentsColl() *mongo.Collection { return r.classes.Database().Collection(CollStudents) }
func (r *Repo) enrollmentsColl() *mongo.Collection {
	return r.classes.Database().Collection(CollEnrollments)
}

type studentDocV2 struct {
	ID               string    `bson:"_id"`
	TenantID         string    `bson:"tenant_id"`
	Name             string    `bson:"name"`
	NameKey          string    `bson:"name_key"`
	RegistrationCode string    `bson:"registration_code,omitempty"`
	CodeKey          string    `bson:"registration_code_key,omitempty"`
	Email            string    `bson:"email,omitempty"`
	Status           string    `bson:"status"`
	UserID           string    `bson:"user_id,omitempty"`
	CreatedBy        string    `bson:"created_by,omitempty"`
	CreatedAt        time.Time `bson:"created_at"`
	UpdatedAt        time.Time `bson:"updated_at"`
}

func toStudentDoc(s *student.Student) studentDocV2 {
	return studentDocV2{ID: s.ID, TenantID: s.TenantID, Name: s.Name, NameKey: s.NameKey(), RegistrationCode: s.RegistrationCode,
		CodeKey: s.CodeKey(), Email: s.Email, Status: string(s.Status), UserID: s.UserID, CreatedBy: s.CreatedBy,
		CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt}
}

func (d studentDocV2) toDomain() *student.Student {
	return &student.Student{ID: d.ID, TenantID: d.TenantID, Name: d.Name, RegistrationCode: d.RegistrationCode, Email: d.Email,
		Status: student.Status(d.Status), UserID: d.UserID, CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}
}

type enrollmentDoc struct {
	ID         string    `bson:"_id"`
	TenantID   string    `bson:"tenant_id"`
	StudentID  string    `bson:"student_id"`
	ClassID    string    `bson:"class_id"`
	SchoolYear int       `bson:"school_year"`
	Status     string    `bson:"status"`
	StartedAt  time.Time `bson:"started_at"`
	EndedAt    time.Time `bson:"ended_at,omitempty"`
	EndReason  string    `bson:"end_reason,omitempty"`
	CreatedBy  string    `bson:"created_by,omitempty"`
	EndedBy    string    `bson:"ended_by,omitempty"`
}

func toEnrollmentDoc(e *student.Enrollment) enrollmentDoc {
	return enrollmentDoc{ID: e.ID, TenantID: e.TenantID, StudentID: e.StudentID, ClassID: e.ClassID, SchoolYear: e.SchoolYear,
		Status: string(e.Status), StartedAt: e.StartedAt, EndedAt: e.EndedAt, EndReason: string(e.EndReason),
		CreatedBy: e.CreatedBy, EndedBy: e.EndedBy}
}

func (d enrollmentDoc) toDomain() *student.Enrollment {
	return &student.Enrollment{ID: d.ID, TenantID: d.TenantID, StudentID: d.StudentID, ClassID: d.ClassID, SchoolYear: d.SchoolYear,
		Status: student.EnrollmentStatus(d.Status), StartedAt: d.StartedAt, EndedAt: d.EndedAt, EndReason: student.EndReason(d.EndReason),
		CreatedBy: d.CreatedBy, EndedBy: d.EndedBy}
}

func (r *Repo) ensureStudentIndexes(ctx context.Context) error {
	if _, err := r.studentsColl().Indexes().CreateMany(ctx, []mongo.IndexModel{
		// Código de matrícula único na escola, quando informado (AL-02).
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "registration_code_key", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("code_unique").
				SetPartialFilterExpression(bson.M{"registration_code_key": bson.M{"$gt": ""}})},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "name_key", Value: 1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "status", Value: 1}, {Key: "name_key", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollStudents, err)
	}
	if _, err := r.enrollmentsColl().Indexes().CreateMany(ctx, []mongo.IndexModel{
		// Uma matrícula ativa por aluno por ano letivo (MT-02).
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}, {Key: "school_year", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("active_per_year_unique").
				SetPartialFilterExpression(bson.M{"status": string(student.EnrollmentActive)})},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "status", Value: 1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}, {Key: "started_at", Value: -1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollEnrollments, err)
	}
	return nil
}

func codeConflict(err error) error {
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("já existe um aluno com este código de matrícula")
	}
	return err
}

// InsertStudent grava o aluno.
func (r *Repo) InsertStudent(ctx context.Context, s *student.Student) error {
	_, err := r.studentsColl().InsertOne(ctx, toStudentDoc(s))
	return codeConflict(err)
}

// UpdateStudent substitui o aluno.
func (r *Repo) UpdateStudent(ctx context.Context, s *student.Student) error {
	res, err := r.studentsColl().ReplaceOne(ctx, bson.M{"_id": s.ID, "tenant_id": s.TenantID}, toStudentDoc(s))
	if err != nil {
		return codeConflict(err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("aluno não encontrado")
	}
	return nil
}

// FindStudent devolve o aluno da escola.
func (r *Repo) FindStudent(ctx context.Context, tenantID, id string) (*student.Student, error) {
	var d studentDocV2
	err := r.studentsColl().FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("aluno não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

func (r *Repo) findStudents(ctx context.Context, q bson.M) ([]*student.Student, error) {
	cur, err := r.studentsColl().Find(ctx, q, options.Find().SetSort(bson.D{{Key: "name_key", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var docs []studentDocV2
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]*student.Student, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}

// FindStudentsByIDs devolve os alunos achados.
func (r *Repo) FindStudentsByIDs(ctx context.Context, tenantID string, ids []string) ([]*student.Student, error) {
	if len(ids) == 0 {
		return []*student.Student{}, nil
	}
	return r.findStudents(ctx, bson.M{"tenant_id": tenantID, "_id": bson.M{"$in": ids}})
}

// ListStudents lista os alunos da escola por nome.
func (r *Repo) ListStudents(ctx context.Context, tenantID string, f ports.StudentFilter) ([]*student.Student, error) {
	q := bson.M{"tenant_id": tenantID}
	if f.Status != "" {
		q["status"] = string(f.Status)
	}
	if f.IDs != nil {
		q["_id"] = bson.M{"$in": f.IDs}
	}
	if key := student.Key(f.Query); key != "" {
		re := regexp.QuoteMeta(key)
		q["$or"] = bson.A{
			bson.M{"name_key": bson.M{"$regex": re}},
			bson.M{"registration_code_key": bson.M{"$regex": re}},
			bson.M{"email": bson.M{"$regex": re}},
		}
	}
	return r.findStudents(ctx, q)
}

// FindStudentByCode acha o aluno pela chave do código.
func (r *Repo) FindStudentByCode(ctx context.Context, tenantID, codeKey string) (*student.Student, error) {
	if codeKey == "" {
		return nil, lessonplan.NotFound("aluno não encontrado")
	}
	var d studentDocV2
	err := r.studentsColl().FindOne(ctx, bson.M{"tenant_id": tenantID, "registration_code_key": codeKey}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("aluno não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

// FindStudentsByNameKey lista os alunos ativos com o mesmo nome.
func (r *Repo) FindStudentsByNameKey(ctx context.Context, tenantID, nameKey string) ([]*student.Student, error) {
	return r.findStudents(ctx, bson.M{"tenant_id": tenantID, "name_key": nameKey, "status": string(student.StatusActive)})
}

func enrollmentConflict(err error) error {
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("o aluno já tem matrícula ativa neste ano letivo")
	}
	return err
}

// InsertEnrollment grava a matrícula (o índice parcial garante a MT-02).
func (r *Repo) InsertEnrollment(ctx context.Context, e *student.Enrollment) error {
	_, err := r.enrollmentsColl().InsertOne(ctx, toEnrollmentDoc(e))
	return enrollmentConflict(err)
}

// UpdateEnrollment substitui a matrícula.
func (r *Repo) UpdateEnrollment(ctx context.Context, e *student.Enrollment) error {
	res, err := r.enrollmentsColl().ReplaceOne(ctx, bson.M{"_id": e.ID, "tenant_id": e.TenantID}, toEnrollmentDoc(e))
	if err != nil {
		return enrollmentConflict(err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("matrícula não encontrada")
	}
	return nil
}

// FindEnrollment devolve a matrícula.
func (r *Repo) FindEnrollment(ctx context.Context, tenantID, id string) (*student.Enrollment, error) {
	var d enrollmentDoc
	err := r.enrollmentsColl().FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("matrícula não encontrada")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

func (r *Repo) findEnrollments(ctx context.Context, q bson.M) ([]*student.Enrollment, error) {
	cur, err := r.enrollmentsColl().Find(ctx, q, options.Find().SetSort(bson.D{{Key: "started_at", Value: -1}, {Key: "_id", Value: -1}}))
	if err != nil {
		return nil, err
	}
	var docs []enrollmentDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]*student.Enrollment, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}

// ListEnrollmentsByClasses devolve as matrículas dessas turmas.
func (r *Repo) ListEnrollmentsByClasses(ctx context.Context, tenantID string, classIDs []string) ([]*student.Enrollment, error) {
	if len(classIDs) == 0 {
		return []*student.Enrollment{}, nil
	}
	return r.findEnrollments(ctx, bson.M{"tenant_id": tenantID, "class_id": bson.M{"$in": classIDs}})
}

// ListEnrollmentsByStudent devolve o histórico do aluno.
func (r *Repo) ListEnrollmentsByStudent(ctx context.Context, tenantID, studentID string) ([]*student.Enrollment, error) {
	return r.findEnrollments(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
}

// ListActiveEnrollments devolve as matrículas ativas da escola.
func (r *Repo) ListActiveEnrollments(ctx context.Context, tenantID string) ([]*student.Enrollment, error) {
	return r.findEnrollments(ctx, bson.M{"tenant_id": tenantID, "status": string(student.EnrollmentActive)})
}

// hydrate monta Class.Students das turmas a partir das matrículas, com duas
// consultas para qualquer número de turmas (SPEC-025: a matrícula é a fonte).
func (r *Repo) hydrate(ctx context.Context, classes []*classroom.Class) error {
	byTenant := map[string][]string{}
	for _, c := range classes {
		c.Students = []classroom.Student{}
		byTenant[c.TenantID] = append(byTenant[c.TenantID], c.ID)
	}
	for tenantID, ids := range byTenant {
		enr, err := r.findEnrollments(ctx, bson.M{"tenant_id": tenantID, "class_id": bson.M{"$in": ids},
			"$or": bson.A{bson.M{"status": string(student.EnrollmentActive)}, bson.M{"end_reason": string(student.ReasonYearClosed)}}})
		if err != nil {
			return err
		}
		if len(enr) == 0 {
			continue
		}
		seen := map[string]bool{}
		studentIDs := []string{}
		for _, e := range enr {
			if !seen[e.StudentID] {
				seen[e.StudentID] = true
				studentIDs = append(studentIDs, e.StudentID)
			}
		}
		studs, err := r.FindStudentsByIDs(ctx, tenantID, studentIDs)
		if err != nil {
			return err
		}
		byID := map[string]*student.Student{}
		for _, s := range studs {
			byID[s.ID] = s
		}
		byClass := map[string]*classroom.Class{}
		for _, c := range classes {
			if c.TenantID == tenantID {
				byClass[c.ID] = c
			}
		}
		for _, e := range enr {
			c, s := byClass[e.ClassID], byID[e.StudentID]
			if c == nil || s == nil {
				continue
			}
			c.Students = append(c.Students, classroom.Student{ID: s.ID, Name: s.Name, Email: s.Email, CreatedAt: e.StartedAt})
		}
	}
	for _, c := range classes {
		sort.Slice(c.Students, func(i, j int) bool {
			a, b := student.Key(c.Students[i].Name), student.Key(c.Students[j].Name)
			if a != b {
				return a < b
			}
			return c.Students[i].ID < c.Students[j].ID
		})
	}
	return nil
}

// ClassHasRecords diz se a turma tem dado ligado (TU-05): matrícula, chamada,
// fechamento, foto do boletim, avaliação, material, plano, aula agendada,
// quiz ao vivo, observação, intervenção ou Letramento.
func (r *Repo) ClassHasRecords(ctx context.Context, tenantID, classID string) (bool, error) {
	db := r.classes.Database()
	checks := []struct{ coll, field string }{
		{CollEnrollments, "class_id"}, {CollAttendanceSessions, "class_id"}, {CollPeriodClosures, "class_id"},
		{CollPeriodResults, "class_id"}, {CollAssessments, "class_ids"}, {CollMaterials, "class_ids"},
		{CollPlans, "info.class_ids"}, {CollCalendarEvents, "class_id"}, {CollLiveSessions, "class_id"},
		{CollObservations, "class_id"}, {CollInterventions, "class_id"}, {CollLiteracyActivities, "class_ids"},
	}
	for _, c := range checks {
		n, err := db.Collection(c.coll).CountDocuments(ctx, bson.M{"tenant_id": tenantID, c.field: classID}, options.Count().SetLimit(1))
		if err != nil {
			return false, err
		}
		if n > 0 {
			return true, nil
		}
	}
	return false, nil
}
