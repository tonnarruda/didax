package mongo

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	// CollSettings é a coleção de preferências.
	CollSettings = "settings"
	// CollCalendarEvents é a coleção de eventos.
	CollCalendarEvents = "calendar_events"
	// CollAttendanceSessions é a coleção de frequências.
	CollAttendanceSessions = "attendance_sessions"
)

type settingsDoc struct {
	UserID       string    `bson:"user_id"`
	TenantID     string    `bson:"tenant_id"`
	DisplayName  string    `bson:"display_name"`
	Locale       string    `bson:"locale"`
	QuickActions []string  `bson:"quick_actions"`
	NotifyEvents bool      `bson:"notify_events"`
	NotifyGrades bool      `bson:"notify_grades"`
	UpdatedAt    time.Time `bson:"updated_at"`
}

type eventDoc struct {
	ID        string        `bson:"_id"`
	TenantID  string        `bson:"tenant_id"`
	OwnerID   string        `bson:"owner_id"`
	Title     string        `bson:"title"`
	Kind      calevent.Kind `bson:"kind"`
	StartsAt  time.Time     `bson:"starts_at"`
	EndsAt    time.Time     `bson:"ends_at"`
	ClassID   string        `bson:"class_id,omitempty"`
	RefType   string        `bson:"ref_type,omitempty"`
	RefID     string        `bson:"ref_id,omitempty"`
	Record    *recordDoc    `bson:"record,omitempty"`
	CreatedAt time.Time     `bson:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at"`
}

type recordDoc struct {
	Outcome    string    `bson:"outcome"`
	Carryover  string    `bson:"carryover,omitempty"`
	Notes      string    `bson:"notes,omitempty"`
	RecordedBy string    `bson:"recorded_by"`
	RecordedAt time.Time `bson:"recorded_at"`
}

type attendanceDoc struct {
	ID        string    `bson:"_id"`
	TenantID  string    `bson:"tenant_id"`
	ClassID   string    `bson:"class_id"`
	Subject   string    `bson:"subject"`
	OwnerID   string    `bson:"owner_id"`
	Date      string    `bson:"date"`
	Marks     []markDoc `bson:"marks"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}

type markDoc struct {
	StudentID string `bson:"student_id"`
	Present   bool   `bson:"present"`
}

// GetSettings busca as preferências de um usuário.
func (r *Repo) GetSettings(ctx context.Context, tenantID, userID string) (*domainsettings.Settings, error) {
	var doc settingsDoc
	err := r.settings.FindOne(ctx, bson.M{"tenant_id": tenantID, "user_id": userID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("configurações não encontradas")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar configurações", err)
	}
	return &domainsettings.Settings{
		UserID: doc.UserID, TenantID: doc.TenantID, DisplayName: doc.DisplayName,
		Locale: doc.Locale, QuickActions: doc.QuickActions, NotifyEvents: doc.NotifyEvents,
		NotifyGrades: doc.NotifyGrades, UpdatedAt: doc.UpdatedAt,
	}, nil
}

// DisplayName devolve o nome de exibição que o usuário escolheu, ou "" quando
// ele segue o nome cadastrado no backoffice.
func (r *Repo) DisplayName(ctx context.Context, tenantID, userID string) (string, error) {
	var doc settingsDoc
	err := r.settings.FindOne(ctx, bson.M{"tenant_id": tenantID, "user_id": userID},
		options.FindOne().SetProjection(bson.M{"display_name": 1})).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return "", nil
	}
	if err != nil {
		return "", lessonplan.Internal("falha ao buscar nome de exibição", err)
	}
	return strings.TrimSpace(doc.DisplayName), nil
}

// DisplayNames devolve os nomes de exibição não vazios da escola, por usuário.
func (r *Repo) DisplayNames(ctx context.Context, tenantID string) (map[string]string, error) {
	cur, err := r.settings.Find(ctx, bson.M{"tenant_id": tenantID, "display_name": bson.M{"$nin": bson.A{"", nil}}},
		options.Find().SetProjection(bson.M{"user_id": 1, "display_name": 1}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar nomes de exibição", err)
	}
	defer cur.Close(ctx)
	out := map[string]string{}
	for cur.Next(ctx) {
		var doc settingsDoc
		if err := cur.Decode(&doc); err != nil {
			return nil, lessonplan.Internal("falha ao ler nome de exibição", err)
		}
		if n := strings.TrimSpace(doc.DisplayName); n != "" {
			out[doc.UserID] = n
		}
	}
	return out, cur.Err()
}

var _ ports.DisplayNameDirectory = (*Repo)(nil)

// ClearCopiedDisplayNames esvazia o nome de exibição que é só cópia do nome
// cadastrado (configurações criadas antes do padrão seguir o cadastro).
// Idempotente; devolve quantas configurações mudaram.
func (r *Repo) ClearCopiedDisplayNames(ctx context.Context) (int, error) {
	ctx = CrossTenant(ctx, "migração de dados no boot, todas as escolas")
	cur, err := r.settings.Find(ctx, bson.M{"display_name": bson.M{"$nin": bson.A{"", nil}}},
		options.Find().SetProjection(bson.M{"user_id": 1, "tenant_id": 1, "display_name": 1}))
	if err != nil {
		return 0, err
	}
	defer cur.Close(ctx)
	var docs []settingsDoc
	if err := cur.All(ctx, &docs); err != nil {
		return 0, err
	}
	n := 0
	for _, d := range docs {
		var u struct {
			Name string `bson:"name"`
		}
		err := r.users.FindOne(ctx, bson.M{"_id": d.UserID}, options.FindOne().SetProjection(bson.M{"name": 1})).Decode(&u)
		if errors.Is(err, mongo.ErrNoDocuments) {
			continue
		}
		if err != nil {
			return n, err
		}
		if strings.TrimSpace(u.Name) != strings.TrimSpace(d.DisplayName) {
			continue
		}
		res, err := r.settings.UpdateOne(ctx,
			bson.M{"tenant_id": d.TenantID, "user_id": d.UserID, "display_name": d.DisplayName},
			bson.M{"$set": bson.M{"display_name": ""}})
		if err != nil {
			return n, err
		}
		n += int(res.ModifiedCount)
	}
	return n, nil
}

// UpsertSettings cria ou substitui as preferências.
func (r *Repo) UpsertSettings(ctx context.Context, settings *domainsettings.Settings) error {
	doc := settingsDoc{
		UserID: settings.UserID, TenantID: settings.TenantID, DisplayName: settings.DisplayName,
		Locale: settings.Locale, QuickActions: settings.QuickActions, NotifyEvents: settings.NotifyEvents,
		NotifyGrades: settings.NotifyGrades, UpdatedAt: settings.UpdatedAt,
	}
	_, err := r.settings.ReplaceOne(ctx,
		bson.M{"tenant_id": settings.TenantID, "user_id": settings.UserID},
		doc, options.Replace().SetUpsert(true))
	if err != nil {
		return lessonplan.Internal("falha ao gravar configurações", err)
	}
	return nil
}

// InsertCalendarEvent grava um evento.
func (r *Repo) InsertCalendarEvent(ctx context.Context, event *calevent.Event) error {
	_, err := r.events.InsertOne(ctx, toEventDoc(event))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("evento já existe")
	}
	if err != nil {
		return lessonplan.Internal("falha ao gravar evento", err)
	}
	return nil
}

// FindCalendarEventByID busca um evento.
func (r *Repo) FindCalendarEventByID(ctx context.Context, tenantID, id string) (*calevent.Event, error) {
	var doc eventDoc
	err := r.events.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("evento não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar evento", err)
	}
	return fromEventDoc(doc), nil
}

// ListCalendarEvents lista eventos que intersectam um intervalo.
func (r *Repo) ListCalendarEvents(ctx context.Context, tenantID, ownerID string, from, to time.Time) ([]*calevent.Event, error) {
	return r.findEvents(ctx, bson.M{
		"tenant_id": tenantID, "owner_id": ownerID,
		"starts_at": bson.M{"$lt": to}, "ends_at": bson.M{"$gt": from},
	})
}

// ListClassCalendarEvents lista os eventos das turmas que intersectam o intervalo.
func (r *Repo) ListClassCalendarEvents(ctx context.Context, tenantID string, classIDs []string, from, to time.Time) ([]*calevent.Event, error) {
	if len(classIDs) == 0 {
		return []*calevent.Event{}, nil
	}
	return r.findEvents(ctx, bson.M{
		"tenant_id": tenantID, "class_id": bson.M{"$in": classIDs},
		"starts_at": bson.M{"$lt": to}, "ends_at": bson.M{"$gt": from},
	})
}

// ListCalendarEventsByRef lista os eventos que apontam para os registros dados.
func (r *Repo) ListCalendarEventsByRef(ctx context.Context, tenantID, refType string, refIDs []string) ([]*calevent.Event, error) {
	if len(refIDs) == 0 {
		return []*calevent.Event{}, nil
	}
	return r.findEvents(ctx, bson.M{
		"tenant_id": tenantID, "ref_type": refType, "ref_id": bson.M{"$in": refIDs},
	})
}

func (r *Repo) findEvents(ctx context.Context, filter bson.M) ([]*calevent.Event, error) {
	cur, err := r.events.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "starts_at", Value: 1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar eventos", err)
	}
	defer cur.Close(ctx)
	out := make([]*calevent.Event, 0)
	for cur.Next(ctx) {
		var doc eventDoc
		if err := cur.Decode(&doc); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar evento", err)
		}
		out = append(out, fromEventDoc(doc))
	}
	if err := cur.Err(); err != nil {
		return nil, lessonplan.Internal("falha ao percorrer eventos", err)
	}
	return out, nil
}

// UpdateCalendarEvent substitui um evento.
func (r *Repo) UpdateCalendarEvent(ctx context.Context, event *calevent.Event) error {
	res, err := r.events.ReplaceOne(ctx, bson.M{"_id": event.ID, "tenant_id": event.TenantID}, toEventDoc(event))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar evento", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("evento não encontrado")
	}
	return nil
}

// DeleteCalendarEvent remove um evento.
func (r *Repo) DeleteCalendarEvent(ctx context.Context, tenantID, id string) error {
	res, err := r.events.DeleteOne(ctx, bson.M{"_id": id, "tenant_id": tenantID})
	if err != nil {
		return lessonplan.Internal("falha ao remover evento", err)
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("evento não encontrado")
	}
	return nil
}

// UpsertAttendance cria ou substitui a frequência por turma e data.
func (r *Repo) UpsertAttendance(ctx context.Context, session *attendance.AttendanceSession) error {
	doc := toAttendanceDoc(session)
	_, err := r.attendance.UpdateOne(ctx,
		bson.M{"tenant_id": session.TenantID, "class_id": session.ClassID, "subject": session.Subject, "date": session.Date},
		bson.M{
			"$set": bson.M{
				"tenant_id": doc.TenantID, "class_id": doc.ClassID, "subject": doc.Subject, "owner_id": doc.OwnerID,
				"date": doc.Date, "marks": doc.Marks, "updated_at": doc.UpdatedAt,
			},
			"$setOnInsert": bson.M{"_id": doc.ID, "created_at": doc.CreatedAt},
		},
		options.Update().SetUpsert(true))
	if err != nil {
		return lessonplan.Internal("falha ao gravar frequência", err)
	}
	return nil
}

// ListAttendance lista as frequências da turma.
func (r *Repo) ListAttendance(ctx context.Context, tenantID, classID string) ([]*attendance.AttendanceSession, error) {
	cur, err := r.attendance.Find(ctx,
		bson.M{"tenant_id": tenantID, "class_id": classID},
		options.Find().SetSort(bson.D{{Key: "date", Value: -1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar frequências", err)
	}
	defer cur.Close(ctx)
	out := make([]*attendance.AttendanceSession, 0)
	for cur.Next(ctx) {
		var doc attendanceDoc
		if err := cur.Decode(&doc); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar frequência", err)
		}
		out = append(out, fromAttendanceDoc(doc))
	}
	if err := cur.Err(); err != nil {
		return nil, lessonplan.Internal("falha ao percorrer frequências", err)
	}
	return out, nil
}

func toEventDoc(event *calevent.Event) eventDoc {
	d := eventDoc{
		ID: event.ID, TenantID: event.TenantID, OwnerID: event.OwnerID,
		Title: event.Title, Kind: event.Kind, StartsAt: event.StartsAt, EndsAt: event.EndsAt,
		ClassID: event.ClassID, RefType: event.RefType, RefID: event.RefID,
		CreatedAt: event.CreatedAt, UpdatedAt: event.UpdatedAt,
	}
	if r := event.Record; r != nil {
		d.Record = &recordDoc{Outcome: string(r.Outcome), Carryover: r.Carryover, Notes: r.Notes, RecordedBy: r.RecordedBy, RecordedAt: r.RecordedAt}
	}
	return d
}

func fromEventDoc(doc eventDoc) *calevent.Event {
	ev := &calevent.Event{
		ID: doc.ID, TenantID: doc.TenantID, OwnerID: doc.OwnerID,
		Title: doc.Title, Kind: doc.Kind, StartsAt: doc.StartsAt, EndsAt: doc.EndsAt,
		ClassID: doc.ClassID, RefType: doc.RefType, RefID: doc.RefID,
		CreatedAt: doc.CreatedAt, UpdatedAt: doc.UpdatedAt,
	}
	if r := doc.Record; r != nil {
		ev.Record = &calevent.LessonRecord{Outcome: calevent.Outcome(r.Outcome), Carryover: r.Carryover, Notes: r.Notes, RecordedBy: r.RecordedBy, RecordedAt: r.RecordedAt.UTC()}
	}
	return ev
}

func toAttendanceDoc(session *attendance.AttendanceSession) attendanceDoc {
	marks := make([]markDoc, 0, len(session.Marks))
	for _, mark := range session.Marks {
		marks = append(marks, markDoc{StudentID: mark.StudentID, Present: mark.Present})
	}
	return attendanceDoc{
		ID: session.ID, TenantID: session.TenantID, ClassID: session.ClassID, Subject: session.Subject,
		OwnerID: session.OwnerID, Date: session.Date, Marks: marks,
		CreatedAt: session.CreatedAt, UpdatedAt: session.UpdatedAt,
	}
}

func fromAttendanceDoc(doc attendanceDoc) *attendance.AttendanceSession {
	marks := make([]attendance.Mark, 0, len(doc.Marks))
	for _, mark := range doc.Marks {
		marks = append(marks, attendance.Mark{StudentID: mark.StudentID, Present: mark.Present})
	}
	return &attendance.AttendanceSession{
		ID: doc.ID, TenantID: doc.TenantID, ClassID: doc.ClassID, Subject: doc.Subject,
		OwnerID: doc.OwnerID, Date: doc.Date, Marks: marks,
		CreatedAt: doc.CreatedAt, UpdatedAt: doc.UpdatedAt,
	}
}

// RelinkAttendanceStudent troca oldID por newID nas marcações da turma com
// update pontual, sem regravar o array de marcações.
func (r *Repo) RelinkAttendanceStudent(ctx context.Context, tenantID, classID, oldID, newID string, now time.Time) error {
	base := bson.M{"tenant_id": tenantID, "class_id": classID}
	// 1) Sessões que já têm newID: a marcação antiga sai.
	withBoth := bson.M{"tenant_id": tenantID, "class_id": classID,
		"marks.student_id": bson.M{"$all": bson.A{oldID, newID}}}
	if _, err := r.attendance.UpdateMany(ctx, withBoth, bson.M{
		"$pull": bson.M{"marks": bson.M{"student_id": oldID}},
		"$set":  bson.M{"updated_at": now},
	}); err != nil {
		return lessonplan.Internal("falha ao vincular frequência do aluno", err)
	}
	// 2) As demais: renomeia. O domínio não grava o mesmo aluno duas vezes na
	// sessão, então o operador posicional ($) acerta a única marcação.
	base["marks.student_id"] = oldID
	if _, err := r.attendance.UpdateMany(ctx, base, bson.M{
		"$set": bson.M{"marks.$.student_id": newID, "updated_at": now},
	}); err != nil {
		return lessonplan.Internal("falha ao vincular frequência do aluno", err)
	}
	return nil
}
