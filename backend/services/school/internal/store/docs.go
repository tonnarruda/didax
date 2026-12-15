package store

import (
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Collections do serviço (SPEC-003 §5). Só estas, com o prefixo sch_ (AR-05).
const (
	CollSchools       = "sch_schools"
	CollAcademicYears = "sch_academic_years"
	CollClassGroups   = "sch_class_groups"
	CollGroupSubjects = "sch_class_group_subjects"
)

// Datas zeradas não são gravadas (omitempty usa IsZero) e voltam zeradas.

// outboxDoc é um evento do outbox embutido na escola (BR-36). pending existe
// (true) só enquanto o evento não foi publicado: o índice parcial
// {"outbox.pending":1} cobre só as escolas com algo a publicar. O Mongo não
// aceita índice parcial com $exists:false, por isso não dá para indexar
// "publishedAt ausente" direto.
type outboxDoc struct {
	EventID     string    `bson:"eventId"`
	Type        string    `bson:"type"`
	Payload     string    `bson:"payload"` // JSON do evento, como foi publicado
	CreatedAt   time.Time `bson:"createdAt"`
	PublishedAt time.Time `bson:"publishedAt,omitempty"`
	Pending     bool      `bson:"pending,omitempty"`
	Attempts    int       `bson:"attempts"`
	LastError   string    `bson:"lastError,omitempty"`
}

type schoolDoc struct {
	ID   bson.ObjectID `bson:"_id"`
	Name string        `bson:"name"`
	// SearchName é o nome minúsculo e sem acento: o $regex não usa collation,
	// e a busca do backoffice precisa achar "Colégio" digitando "colegio" (FR-36).
	SearchName string      `bson:"searchName"`
	Document   string      `bson:"document,omitempty"` // ausente sem CNPJ: o índice único é parcial (só string)
	Status     string      `bson:"status"`
	Outbox     []outboxDoc `bson:"outbox"`
	CreatedBy  string      `bson:"createdBy"`
	CreatedAt  time.Time   `bson:"createdAt"`
	UpdatedAt  time.Time   `bson:"updatedAt"`
}

func (d schoolDoc) toDomain() domain.School {
	return domain.School{
		ID: d.ID.Hex(), Name: d.Name, Document: d.Document, Status: domain.SchoolStatus(d.Status),
		CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

type academicYearDoc struct {
	ID        bson.ObjectID `bson:"_id"`
	SchoolID  bson.ObjectID `bson:"schoolId"`
	Year      int           `bson:"year"`
	Status    string        `bson:"status"`
	CreatedAt time.Time     `bson:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt"`
}

func (d academicYearDoc) toDomain() domain.AcademicYear {
	return domain.AcademicYear{
		ID: d.ID.Hex(), SchoolID: d.SchoolID.Hex(), Year: d.Year, Status: domain.YearStatus(d.Status),
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

type classGroupDoc struct {
	ID             bson.ObjectID `bson:"_id"`
	SchoolID       bson.ObjectID `bson:"schoolId"`
	AcademicYearID bson.ObjectID `bson:"academicYearId"`
	GradeLevelID   bson.ObjectID `bson:"gradeLevelId"`
	Name           string        `bson:"name"`
	NameKey        string        `bson:"nameKey"`
	Shift          string        `bson:"shift"`
	Status         string        `bson:"status"`
	CreatedAt      time.Time     `bson:"createdAt"`
	UpdatedAt      time.Time     `bson:"updatedAt"`
}

func (d classGroupDoc) toDomain() domain.ClassGroup {
	return domain.ClassGroup{
		ID: d.ID.Hex(), SchoolID: d.SchoolID.Hex(), AcademicYearID: d.AcademicYearID.Hex(), GradeLevelID: d.GradeLevelID.Hex(),
		Name: d.Name, NameKey: d.NameKey, Shift: domain.Shift(d.Shift), Status: domain.ClassGroupStatus(d.Status),
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

type groupSubjectDoc struct {
	ID            bson.ObjectID  `bson:"_id"`
	SchoolID      bson.ObjectID  `bson:"schoolId"`
	ClassGroupID  bson.ObjectID  `bson:"classGroupId"`
	SubjectID     bson.ObjectID  `bson:"subjectId"`
	TeacherUserID *bson.ObjectID `bson:"teacherUserId,omitempty"`
	WeeklyLessons int            `bson:"weeklyLessons"`
	IsActive      bool           `bson:"isActive"`
	CreatedAt     time.Time      `bson:"createdAt"`
	UpdatedAt     time.Time      `bson:"updatedAt"`
}

func (d groupSubjectDoc) toDomain() domain.ClassGroupSubject {
	s := domain.ClassGroupSubject{
		ID: d.ID.Hex(), SchoolID: d.SchoolID.Hex(), ClassGroupID: d.ClassGroupID.Hex(), SubjectID: d.SubjectID.Hex(),
		WeeklyLessons: d.WeeklyLessons, IsActive: d.IsActive, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
	if d.TeacherUserID != nil {
		s.TeacherUserID = d.TeacherUserID.Hex()
	}
	return s
}

// oid converte um ID do corpo do pedido; mal formado é erro de campo (422).
func oid(field, hex string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return bson.ObjectID{}, errs.NewInvalid(field, errs.ReasonInvalid)
	}
	return id, nil
}

// oidOrNew usa o ID informado ou gera um novo quando vazio.
func oidOrNew(field, hex string) (bson.ObjectID, error) {
	if hex == "" {
		return bson.NewObjectID(), nil
	}
	return oid(field, hex)
}

// lookupID converte o ID de uma busca: mal formado é o mesmo que inexistente
// (404), para não revelar nada além de "não achei".
func lookupID(hex, message string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return bson.ObjectID{}, errs.NewNotFound(message)
	}
	return id, nil
}

func oids(field string, hexes []string) ([]bson.ObjectID, error) {
	out := make([]bson.ObjectID, 0, len(hexes))
	for _, h := range hexes {
		id, err := oid(field, h)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// searchKey é o texto minúsculo, sem acento e com espaços reduzidos, para busca.
func searchKey(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, strings.ToLower(s))
	if err != nil {
		out = strings.ToLower(s)
	}
	return strings.Join(strings.Fields(out), " ")
}
