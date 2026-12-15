// Package store é o repositório Mongo do school-service (SPEC-003 §5, T-05).
//
// Só toca as collections sch_* (AR-05). Sem transação (o Mongo local não é
// réplica): o que precisa ser atômico é uma escrita só. O SchoolCreated vai no
// próprio documento da escola (BR-36), e as unicidades (CNPJ, ano, turma, um
// ano ACTIVE por escola) são garantidas por índice único, não por consulta
// antes da escrita.
package store

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/mongox"
)

// Mensagens de conflito (409). Vão para o cliente.
const (
	MsgDocumentTaken  = "CNPJ já cadastrado em outra escola."
	MsgYearTaken      = "A escola já tem esse ano letivo."
	MsgOtherYearOpen  = "A escola já tem um ano letivo ativo: feche-o antes."
	MsgClassGroupDup  = "Já existe turma com esse nome, série e turno no ano letivo."
	MsgYearChanged    = "O ano letivo mudou de status: recarregue e tente de novo."
	MsgSubjectChanged = "As disciplinas da turma foram alteradas ao mesmo tempo: tente de novo."
)

// Mensagens de 404.
const (
	MsgSchoolNotFound     = "escola não encontrada"
	MsgYearNotFound       = "ano letivo não encontrado"
	MsgClassGroupNotFound = "turma não encontrada"
)

// Repo é o repositório do school-service.
type Repo struct {
	schools  *mongo.Collection
	years    *mongo.Collection
	groups   *mongo.Collection
	subjects *mongo.Collection
}

// New cria o repositório sobre o banco da aplicação.
func New(db *mongo.Database) *Repo {
	return &Repo{
		schools:  db.Collection(CollSchools),
		years:    db.Collection(CollAcademicYears),
		groups:   db.Collection(CollClassGroups),
		subjects: db.Collection(CollGroupSubjects),
	}
}

func keys(pairs ...any) bson.D {
	d := bson.D{}
	for i := 0; i < len(pairs); i += 2 {
		d = append(d, bson.E{Key: pairs[i].(string), Value: pairs[i+1]})
	}
	return d
}

// Índices citados pelos testes de explain.
var (
	TeacherSubjectsIndex = keys("schoolId", 1, "teacherUserId", 1)
	GroupSubjectsIndex   = keys("schoolId", 1, "classGroupId", 1)
)

// EnsureIndexes cria os índices da §5. Dois diferem do texto da spec (registrado
// na T-05): o do outbox é {"outbox.pending":1} parcial, porque o Mongo não aceita
// índice parcial com $exists:false; e há um único parcial {schoolId:1} só para
// status ACTIVE, que garante um ano ativo por escola mesmo com pedidos
// simultâneos (D-23).
func (r *Repo) EnsureIndexes(ctx context.Context) error {
	sets := []struct {
		coll   *mongo.Collection
		models []mongo.IndexModel
	}{
		{r.schools, []mongo.IndexModel{
			{Keys: keys("document", 1), Options: options.Index().SetUnique(true).
				SetPartialFilterExpression(bson.M{"document": bson.M{"$type": "string"}})},
			{Keys: keys("status", 1)},
			{Keys: keys("outbox.pending", 1), Options: options.Index().
				SetPartialFilterExpression(bson.M{"outbox.pending": true})},
		}},
		{r.years, []mongo.IndexModel{
			{Keys: keys("schoolId", 1, "year", 1), Options: options.Index().SetUnique(true)},
			{Keys: keys("schoolId", 1, "status", 1)},
			{Keys: keys("schoolId", 1), Options: options.Index().SetUnique(true).SetName("schoolId_1_activeYear").
				SetPartialFilterExpression(bson.M{"status": string(domain.YearActive)})},
		}},
		{r.groups, []mongo.IndexModel{
			{Keys: keys("schoolId", 1, "academicYearId", 1, "gradeLevelId", 1, "nameKey", 1, "shift", 1), Options: options.Index().SetUnique(true)},
			{Keys: keys("schoolId", 1, "academicYearId", 1, "status", 1)},
		}},
		{r.subjects, []mongo.IndexModel{
			{Keys: keys("classGroupId", 1, "subjectId", 1), Options: options.Index().SetUnique(true)},
			{Keys: TeacherSubjectsIndex},
			{Keys: GroupSubjectsIndex},
		}},
	}
	for _, s := range sets {
		if err := mongox.EnsureIndexes(ctx, s.coll, s.models); err != nil {
			return err
		}
	}
	return nil
}

// translate converte o erro do driver e põe a mensagem no 404 e no 409.
func translate(err error, notFoundMsg, conflictMsg string) error {
	err = mongox.Translate(err)
	e, ok := errs.As(err)
	if !ok || e.Message != "" {
		return err
	}
	switch e.Kind {
	case errs.NotFound:
		return errs.Wrap(errs.NotFound, notFoundMsg, e.Cause)
	case errs.Conflict:
		return errs.Wrap(errs.Conflict, conflictMsg, e.Cause)
	}
	return err
}

func findAll[D any](ctx context.Context, coll *mongo.Collection, filter any, opts ...options.Lister[options.FindOptions]) ([]D, error) {
	cur, err := coll.Find(ctx, filter, opts...)
	if err != nil {
		return nil, mongox.Translate(err)
	}
	out := []D{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, mongox.Translate(err)
	}
	return out, nil
}

// --- escolas ------------------------------------------------------------------------

// OutboxEvent é um evento a gravar junto com a escola (BR-36).
type OutboxEvent struct {
	EventID   string
	Type      string
	Payload   json.RawMessage
	CreatedAt time.Time
}

// CreateSchool grava a escola e os eventos do outbox numa escrita só (BR-36).
// CNPJ repetido → Conflict.
func (r *Repo) CreateSchool(ctx context.Context, s domain.School, outbox []OutboxEvent) (domain.School, error) {
	id, err := oidOrNew("id", s.ID)
	if err != nil {
		return domain.School{}, err
	}
	d := schoolDoc{
		ID: id, Name: s.Name, SearchName: searchKey(s.Name), Document: s.Document, Status: string(s.Status), Outbox: []outboxDoc{},
		CreatedBy: s.CreatedBy, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
	for _, ev := range outbox {
		d.Outbox = append(d.Outbox, outboxDoc{
			EventID: ev.EventID, Type: ev.Type, Payload: string(ev.Payload), CreatedAt: ev.CreatedAt, Pending: true,
		})
	}
	if _, err := r.schools.InsertOne(ctx, d); err != nil {
		return domain.School{}, translate(err, MsgSchoolNotFound, MsgDocumentTaken)
	}
	return d.toDomain(), nil
}

// SchoolByID devolve a escola. Inexistente ou ID mal formado → NotFound.
func (r *Repo) SchoolByID(ctx context.Context, id string) (domain.School, error) {
	objID, err := lookupID(id, MsgSchoolNotFound)
	if err != nil {
		return domain.School{}, err
	}
	var d schoolDoc
	if err := r.schools.FindOne(ctx, bson.M{"_id": objID}, options.FindOne().SetProjection(bson.M{"outbox": 0})).Decode(&d); err != nil {
		return domain.School{}, translate(err, MsgSchoolNotFound, "")
	}
	return d.toDomain(), nil
}

// SchoolExists diz se a escola existe (SchoolClient.SchoolExists, FR-33). ID
// mal formado → false.
func (r *Repo) SchoolExists(ctx context.Context, id string) (bool, error) {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return false, nil
	}
	n, err := r.schools.CountDocuments(ctx, bson.M{"_id": objID}, options.Count().SetLimit(1))
	if err != nil {
		return false, mongox.Translate(err)
	}
	return n > 0, nil
}

// UpdateSchool grava nome e CNPJ (FR-37). CNPJ vazio apaga o campo. CNPJ de
// outra escola → Conflict.
func (r *Repo) UpdateSchool(ctx context.Context, s domain.School) error {
	objID, err := lookupID(s.ID, MsgSchoolNotFound)
	if err != nil {
		return err
	}
	update := bson.M{"$set": bson.M{"name": s.Name, "searchName": searchKey(s.Name), "updatedAt": s.UpdatedAt}}
	if s.Document == "" {
		update["$unset"] = bson.M{"document": ""}
	} else {
		update["$set"].(bson.M)["document"] = s.Document
	}
	res, err := r.schools.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		return translate(err, MsgSchoolNotFound, MsgDocumentTaken)
	}
	if res.MatchedCount == 0 {
		return errs.NewNotFound(MsgSchoolNotFound)
	}
	return nil
}

// SetSchoolStatus grava o status espelhado da assinatura (FR-56). Escola
// inexistente → NotFound.
func (r *Repo) SetSchoolStatus(ctx context.Context, id string, status domain.SchoolStatus, now time.Time) error {
	objID, err := lookupID(id, MsgSchoolNotFound)
	if err != nil {
		return err
	}
	res, err := r.schools.UpdateOne(ctx, bson.M{"_id": objID, "status": bson.M{"$ne": string(status)}},
		bson.M{"$set": bson.M{"status": string(status), "updatedAt": now}})
	if err != nil {
		return mongox.Translate(err)
	}
	if res.MatchedCount > 0 {
		return nil
	}
	// Já estava nesse status, ou não existe.
	ok, err := r.SchoolExists(ctx, id)
	switch {
	case err != nil:
		return err
	case !ok:
		return errs.NewNotFound(MsgSchoolNotFound)
	}
	return nil
}

// SchoolFilter é a busca da listagem do backoffice (FR-36).
type SchoolFilter struct {
	Status domain.SchoolStatus // vazio = todos
	Query  string              // busca no nome (sem diferenciar caixa nem acento) e no CNPJ (pelos dígitos)
}

// MaxSchoolList limita a listagem do backoffice.
const MaxSchoolList = 500

// ListSchools devolve as escolas por nome, em ordem de português (FR-36).
func (r *Repo) ListSchools(ctx context.Context, f SchoolFilter) ([]domain.School, error) {
	filter := bson.M{}
	if f.Status != "" {
		filter["status"] = string(f.Status)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		or := bson.A{bson.M{"searchName": bson.M{"$regex": regexp.QuoteMeta(searchKey(q))}}}
		if digits := digitsOnly(q); digits != "" {
			or = append(or, bson.M{"document": bson.M{"$regex": regexp.QuoteMeta(digits)}})
		}
		filter["$or"] = or
	}
	docs, err := findAll[schoolDoc](ctx, r.schools, filter, options.Find().
		SetProjection(bson.M{"outbox": 0}).
		SetSort(keys("name", 1, "_id", 1)).
		SetCollation(&options.Collation{Locale: "pt", Strength: 1}).
		SetLimit(MaxSchoolList))
	if err != nil {
		return nil, err
	}
	out := make([]domain.School, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// --- outbox (events.OutboxStore) ------------------------------------------------------

var _ events.OutboxStore = (*Repo)(nil)

// Pending devolve até limit eventos pendentes, mais antigos primeiro (BR-36).
func (r *Repo) Pending(ctx context.Context, limit int) ([]events.PendingEvent, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"outbox.pending": true}}},
		{{Key: "$project", Value: bson.M{"outbox": 1}}},
		{{Key: "$unwind", Value: "$outbox"}},
		{{Key: "$match", Value: bson.M{"outbox.pending": true}}},
		{{Key: "$sort", Value: keys("outbox.createdAt", 1, "_id", 1)}},
		{{Key: "$limit", Value: limit}},
	}
	cur, err := r.schools.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, mongox.Translate(err)
	}
	var rows []struct {
		ID     bson.ObjectID `bson:"_id"`
		Outbox outboxDoc     `bson:"outbox"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, mongox.Translate(err)
	}
	out := make([]events.PendingEvent, len(rows))
	for i, row := range rows {
		out[i] = events.PendingEvent{
			EventID: row.Outbox.EventID, Type: row.Outbox.Type, Payload: json.RawMessage(row.Outbox.Payload),
			OwnerID: row.ID.Hex(), Attempts: row.Outbox.Attempts,
		}
	}
	return out, nil
}

func outboxFilter(ev events.PendingEvent) (bson.M, error) {
	objID, err := bson.ObjectIDFromHex(ev.OwnerID)
	if err != nil {
		return nil, errs.Wrap(errs.Internal, "", err)
	}
	return bson.M{"_id": objID, "outbox": bson.M{"$elemMatch": bson.M{"eventId": ev.EventID, "pending": true}}}, nil
}

// MarkPublished marca o evento como publicado. Já marcado: nada muda.
func (r *Repo) MarkPublished(ctx context.Context, ev events.PendingEvent, at time.Time) error {
	filter, err := outboxFilter(ev)
	if err != nil {
		return err
	}
	_, err = r.schools.UpdateOne(ctx, filter, bson.M{
		"$set":   bson.M{"outbox.$.publishedAt": at},
		"$unset": bson.M{"outbox.$.pending": ""},
	})
	return mongox.Translate(err)
}

// MarkFailed soma uma tentativa e guarda o motivo.
func (r *Repo) MarkFailed(ctx context.Context, ev events.PendingEvent, _ time.Time, reason string) error {
	filter, err := outboxFilter(ev)
	if err != nil {
		return err
	}
	_, err = r.schools.UpdateOne(ctx, filter, bson.M{
		"$inc": bson.M{"outbox.$.attempts": 1},
		"$set": bson.M{"outbox.$.lastError": reason},
	})
	return mongox.Translate(err)
}

// --- anos letivos -----------------------------------------------------------------------

// InsertAcademicYear grava o ano. Ano repetido na escola → Conflict (DO-04);
// um segundo ACTIVE → Conflict (D-23).
func (r *Repo) InsertAcademicYear(ctx context.Context, y domain.AcademicYear) (domain.AcademicYear, error) {
	id, err := oidOrNew("id", y.ID)
	if err != nil {
		return domain.AcademicYear{}, err
	}
	schoolID, err := oid("schoolId", y.SchoolID)
	if err != nil {
		return domain.AcademicYear{}, err
	}
	d := academicYearDoc{ID: id, SchoolID: schoolID, Year: y.Year, Status: string(y.Status), CreatedAt: y.CreatedAt, UpdatedAt: y.UpdatedAt}
	if _, err := r.years.InsertOne(ctx, d); err != nil {
		return domain.AcademicYear{}, yearConflict(err)
	}
	return d.toDomain(), nil
}

// yearConflict diz qual unicidade falhou: o índice do ano ACTIVE ou o do ano repetido.
func yearConflict(err error) error {
	if mongo.IsDuplicateKeyError(err) && strings.Contains(err.Error(), "activeYear") {
		return errs.Wrap(errs.Conflict, MsgOtherYearOpen, err)
	}
	return translate(err, MsgYearNotFound, MsgYearTaken)
}

// AcademicYearByID devolve o ano da escola. De outra escola, inexistente ou ID
// mal formado → NotFound.
func (r *Repo) AcademicYearByID(ctx context.Context, schoolID, id string) (domain.AcademicYear, error) {
	objID, err := lookupID(id, MsgYearNotFound)
	if err != nil {
		return domain.AcademicYear{}, err
	}
	sID, err := lookupID(schoolID, MsgYearNotFound)
	if err != nil {
		return domain.AcademicYear{}, err
	}
	var d academicYearDoc
	if err := r.years.FindOne(ctx, bson.M{"_id": objID, "schoolId": sID}).Decode(&d); err != nil {
		return domain.AcademicYear{}, translate(err, MsgYearNotFound, "")
	}
	return d.toDomain(), nil
}

// ListAcademicYears devolve os anos da escola, do mais recente para o mais antigo (FR-38).
func (r *Repo) ListAcademicYears(ctx context.Context, schoolID string) ([]domain.AcademicYear, error) {
	sID, err := lookupID(schoolID, MsgSchoolNotFound)
	if err != nil {
		return nil, err
	}
	docs, err := findAll[academicYearDoc](ctx, r.years, bson.M{"schoolId": sID}, options.Find().SetSort(keys("year", -1)))
	if err != nil {
		return nil, err
	}
	out := make([]domain.AcademicYear, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// ActiveAcademicYear devolve o ano ACTIVE da escola; found é false se não houver.
func (r *Repo) ActiveAcademicYear(ctx context.Context, schoolID string) (y domain.AcademicYear, found bool, err error) {
	sID, err := lookupID(schoolID, MsgSchoolNotFound)
	if err != nil {
		return domain.AcademicYear{}, false, err
	}
	var d academicYearDoc
	err = r.years.FindOne(ctx, bson.M{"schoolId": sID, "status": string(domain.YearActive)}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return domain.AcademicYear{}, false, nil
	}
	if err != nil {
		return domain.AcademicYear{}, false, mongox.Translate(err)
	}
	return d.toDomain(), true, nil
}

// UpdateAcademicYearStatus grava a transição (FR-39) só se o ano ainda está em
// from: dois pedidos simultâneos não fazem a mesma transição duas vezes. Ano
// que mudou nesse meio-tempo → Conflict; segundo ACTIVE na escola → Conflict.
func (r *Repo) UpdateAcademicYearStatus(ctx context.Context, y domain.AcademicYear, from domain.YearStatus) error {
	objID, err := lookupID(y.ID, MsgYearNotFound)
	if err != nil {
		return err
	}
	sID, err := lookupID(y.SchoolID, MsgYearNotFound)
	if err != nil {
		return err
	}
	res, err := r.years.UpdateOne(ctx, bson.M{"_id": objID, "schoolId": sID, "status": string(from)},
		bson.M{"$set": bson.M{"status": string(y.Status), "updatedAt": y.UpdatedAt}})
	if err != nil {
		return yearConflict(err)
	}
	if res.MatchedCount == 0 {
		return errs.NewConflict(MsgYearChanged)
	}
	return nil
}

// DeleteAcademicYear apaga o ano. Só serve para desfazer o ano inicial quando a
// escola não chegou a ser gravada (cadastro sem transação, FR-34). Inexistente:
// nada a fazer.
func (r *Repo) DeleteAcademicYear(ctx context.Context, schoolID, id string) error {
	objID, err := lookupID(id, MsgYearNotFound)
	if err != nil {
		return err
	}
	sID, err := lookupID(schoolID, MsgYearNotFound)
	if err != nil {
		return err
	}
	_, err = r.years.DeleteOne(ctx, bson.M{"_id": objID, "schoolId": sID})
	return mongox.Translate(err)
}

// --- turmas ---------------------------------------------------------------------------

func (r *Repo) groupDoc(cg domain.ClassGroup) (classGroupDoc, error) {
	id, err := oidOrNew("id", cg.ID)
	if err != nil {
		return classGroupDoc{}, err
	}
	schoolID, err := oid("schoolId", cg.SchoolID)
	if err != nil {
		return classGroupDoc{}, err
	}
	yearID, err := oid("academicYearId", cg.AcademicYearID)
	if err != nil {
		return classGroupDoc{}, err
	}
	gradeID, err := oid("gradeLevelId", cg.GradeLevelID)
	if err != nil {
		return classGroupDoc{}, err
	}
	return classGroupDoc{
		ID: id, SchoolID: schoolID, AcademicYearID: yearID, GradeLevelID: gradeID, Name: cg.Name, NameKey: cg.NameKey,
		Shift: string(cg.Shift), Status: string(cg.Status), CreatedAt: cg.CreatedAt, UpdatedAt: cg.UpdatedAt,
	}, nil
}

// InsertClassGroup grava a turma. Turma repetida (ano, série, nameKey, turno) → Conflict (DO-04).
func (r *Repo) InsertClassGroup(ctx context.Context, cg domain.ClassGroup) (domain.ClassGroup, error) {
	d, err := r.groupDoc(cg)
	if err != nil {
		return domain.ClassGroup{}, err
	}
	if _, err := r.groups.InsertOne(ctx, d); err != nil {
		return domain.ClassGroup{}, translate(err, MsgClassGroupNotFound, MsgClassGroupDup)
	}
	return d.toDomain(), nil
}

// ClassGroupByID devolve a turma da escola. De outra escola, inexistente ou ID
// mal formado → NotFound (AC-49).
func (r *Repo) ClassGroupByID(ctx context.Context, schoolID, id string) (domain.ClassGroup, error) {
	objID, err := lookupID(id, MsgClassGroupNotFound)
	if err != nil {
		return domain.ClassGroup{}, err
	}
	sID, err := lookupID(schoolID, MsgClassGroupNotFound)
	if err != nil {
		return domain.ClassGroup{}, err
	}
	var d classGroupDoc
	if err := r.groups.FindOne(ctx, bson.M{"_id": objID, "schoolId": sID}).Decode(&d); err != nil {
		return domain.ClassGroup{}, translate(err, MsgClassGroupNotFound, "")
	}
	return d.toDomain(), nil
}

// UpdateClassGroup grava nome, nameKey, turno e status (FR-47). Nome repetido → Conflict.
func (r *Repo) UpdateClassGroup(ctx context.Context, cg domain.ClassGroup) error {
	d, err := r.groupDoc(cg)
	if err != nil {
		return err
	}
	res, err := r.groups.UpdateOne(ctx, bson.M{"_id": d.ID, "schoolId": d.SchoolID}, bson.M{"$set": bson.M{
		"name": d.Name, "nameKey": d.NameKey, "shift": d.Shift, "status": d.Status, "updatedAt": d.UpdatedAt,
	}})
	if err != nil {
		return translate(err, MsgClassGroupNotFound, MsgClassGroupDup)
	}
	if res.MatchedCount == 0 {
		return errs.NewNotFound(MsgClassGroupNotFound)
	}
	return nil
}

// ClassGroupFilter é a busca de turmas (FR-43).
type ClassGroupFilter struct {
	SchoolID       string
	AcademicYearID string                  // vazio = todos os anos
	Status         domain.ClassGroupStatus // vazio = todos
	IDs            []string                // nil = sem restrição; vazio = nenhuma turma (professor sem turmas)
}

// ListClassGroups devolve as turmas pelo nome (nameKey).
func (r *Repo) ListClassGroups(ctx context.Context, f ClassGroupFilter) ([]domain.ClassGroup, error) {
	if f.IDs != nil && len(f.IDs) == 0 {
		return []domain.ClassGroup{}, nil
	}
	sID, err := lookupID(f.SchoolID, MsgSchoolNotFound)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"schoolId": sID}
	if f.AcademicYearID != "" {
		yID, err := oid("academicYearId", f.AcademicYearID)
		if err != nil {
			return nil, err
		}
		filter["academicYearId"] = yID
	}
	if f.Status != "" {
		filter["status"] = string(f.Status)
	}
	if f.IDs != nil {
		ids, err := oids("id", f.IDs)
		if err != nil {
			return nil, err
		}
		filter["_id"] = bson.M{"$in": ids}
	}
	docs, err := findAll[classGroupDoc](ctx, r.groups, filter, options.Find().SetSort(keys("nameKey", 1, "shift", 1, "_id", 1)))
	if err != nil {
		return nil, err
	}
	out := make([]domain.ClassGroup, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// TeacherFilter é a busca das turmas de um professor (FR-45): disciplinas ativas
// em que ele é o professor.
func teacherFilter(schoolID, teacherUserID string) (bson.M, error) {
	sID, err := lookupID(schoolID, MsgSchoolNotFound)
	if err != nil {
		return nil, err
	}
	tID, err := oid("teacherUserId", teacherUserID)
	if err != nil {
		return nil, err
	}
	return bson.M{"schoolId": sID, "teacherUserId": tID, "isActive": true}, nil
}

// ClassGroupIDsForTeacher devolve as turmas em que o professor dá ao menos uma
// disciplina ativa (FR-45), sem repetição. Usa {schoolId, teacherUserId}.
func (r *Repo) ClassGroupIDsForTeacher(ctx context.Context, schoolID, teacherUserID string) ([]string, error) {
	filter, err := teacherFilter(schoolID, teacherUserID)
	if err != nil {
		return nil, err
	}
	docs, err := findAll[groupSubjectDoc](ctx, r.subjects, filter, options.Find().SetProjection(bson.M{"classGroupId": 1}))
	if err != nil {
		return nil, err
	}
	seen := map[bson.ObjectID]bool{}
	out := []string{}
	for _, d := range docs {
		if !seen[d.ClassGroupID] {
			seen[d.ClassGroupID] = true
			out = append(out, d.ClassGroupID.Hex())
		}
	}
	return out, nil
}

// --- disciplinas da turma ---------------------------------------------------------------

// SubjectsOf devolve as disciplinas (ativas e inativas) das turmas, numa
// consulta só (NF-08). Usa {schoolId, classGroupId}.
func (r *Repo) SubjectsOf(ctx context.Context, schoolID string, classGroupIDs []string) ([]domain.ClassGroupSubject, error) {
	if len(classGroupIDs) == 0 {
		return []domain.ClassGroupSubject{}, nil
	}
	sID, err := lookupID(schoolID, MsgSchoolNotFound)
	if err != nil {
		return nil, err
	}
	ids, err := oids("classGroupId", classGroupIDs)
	if err != nil {
		return nil, err
	}
	docs, err := findAll[groupSubjectDoc](ctx, r.subjects, bson.M{"schoolId": sID, "classGroupId": bson.M{"$in": ids}},
		options.Find().SetSort(keys("classGroupId", 1, "createdAt", 1, "_id", 1)))
	if err != nil {
		return nil, err
	}
	out := make([]domain.ClassGroupSubject, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// SaveSubjects grava os registros do domain.PlanSubjects numa ida ao banco.
// Registro novo é inserido; existente tem professor, carga e isActive
// regravados (o _id e o createdAt não mudam, D-24). Uma corrida que crie a
// mesma disciplina duas vezes na turma → Conflict.
func (r *Repo) SaveSubjects(ctx context.Context, subjects []domain.ClassGroupSubject) error {
	if len(subjects) == 0 {
		return nil
	}
	models := make([]mongo.WriteModel, 0, len(subjects))
	for _, s := range subjects {
		m, err := subjectModel(s)
		if err != nil {
			return err
		}
		models = append(models, m)
	}
	_, err := r.subjects.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(true))
	return translate(err, "", MsgSubjectChanged)
}

func subjectModel(s domain.ClassGroupSubject) (mongo.WriteModel, error) {
	id, err := oidOrNew("id", s.ID)
	if err != nil {
		return nil, err
	}
	schoolID, err := oid("schoolId", s.SchoolID)
	if err != nil {
		return nil, err
	}
	groupID, err := oid("classGroupId", s.ClassGroupID)
	if err != nil {
		return nil, err
	}
	subjectID, err := oid("subjectId", s.SubjectID)
	if err != nil {
		return nil, err
	}
	set := bson.M{"weeklyLessons": s.WeeklyLessons, "isActive": s.IsActive, "updatedAt": s.UpdatedAt}
	update := bson.M{
		"$set": set,
		// schoolId, classGroupId e subjectId entram pela igualdade do filtro.
		"$setOnInsert": bson.M{"createdAt": s.CreatedAt},
	}
	if s.TeacherUserID == "" {
		update["$unset"] = bson.M{"teacherUserId": ""}
	} else {
		teacherID, err := oid("teacherUserId", s.TeacherUserID)
		if err != nil {
			return nil, err
		}
		set["teacherUserId"] = teacherID
	}
	// O filtro leva escola e turma: um _id de outra turma não é sobrescrito, vira
	// inserção com _id repetido e falha.
	return mongo.NewUpdateOneModel().
		SetFilter(bson.M{"_id": id, "schoolId": schoolID, "classGroupId": groupID, "subjectId": subjectID}).
		SetUpdate(update).SetUpsert(true), nil
}
