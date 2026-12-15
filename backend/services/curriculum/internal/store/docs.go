package store

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Collections do serviço (§5.1). Só estas, com o prefixo curr_ (AR-05).
const (
	CollGradeLevels   = "curr_grade_levels"
	CollSubjects      = "curr_subjects"
	CollGradeSubjects = "curr_grade_subjects"
	CollBnccSkills    = "curr_bncc_skills"
)

type gradeLevelDoc struct {
	ID             bson.ObjectID `bson:"_id"`
	Code           string        `bson:"code"`
	Name           string        `bson:"name"`
	EducationStage string        `bson:"educationStage"`
	AgeGroup       string        `bson:"ageGroup,omitempty"`
	SortOrder      int           `bson:"sortOrder"`
	IsActive       bool          `bson:"isActive"`
	CreatedAt      time.Time     `bson:"createdAt"`
	UpdatedAt      time.Time     `bson:"updatedAt"`
}

func (d gradeLevelDoc) toDomain() domain.GradeLevel {
	return domain.GradeLevel{
		ID: d.ID.Hex(), Code: d.Code, Name: d.Name, EducationStage: domain.EducationStage(d.EducationStage),
		AgeGroup: d.AgeGroup, SortOrder: d.SortOrder, IsActive: d.IsActive, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

type subjectDoc struct {
	ID        bson.ObjectID `bson:"_id"`
	Code      string        `bson:"code"`
	Name      string        `bson:"name"`
	IsActive  bool          `bson:"isActive"`
	CreatedAt time.Time     `bson:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt"`
}

func (d subjectDoc) toDomain() domain.Subject {
	return domain.Subject{ID: d.ID.Hex(), Code: d.Code, Name: d.Name, IsActive: d.IsActive, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}
}

type gradeSubjectDoc struct {
	ID                   bson.ObjectID `bson:"_id"`
	GradeLevelID         bson.ObjectID `bson:"gradeLevelId"`
	SubjectID            bson.ObjectID `bson:"subjectId"`
	IsMandatory          bool          `bson:"isMandatory"`
	WeeklyLessonsDefault int           `bson:"weeklyLessonsDefault"`
	IsActive             bool          `bson:"isActive"`
	CreatedAt            time.Time     `bson:"createdAt"`
	UpdatedAt            time.Time     `bson:"updatedAt"`
}

func (d gradeSubjectDoc) toDomain() domain.GradeSubject {
	return domain.GradeSubject{
		ID: d.ID.Hex(), GradeLevelID: d.GradeLevelID.Hex(), SubjectID: d.SubjectID.Hex(), IsMandatory: d.IsMandatory,
		WeeklyLessonsDefault: d.WeeklyLessonsDefault, IsActive: d.IsActive, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

type targetDoc struct {
	GradeLevelID bson.ObjectID `bson:"gradeLevelId"`
	SubjectID    bson.ObjectID `bson:"subjectId"`
}

type bnccSkillDoc struct {
	ID            bson.ObjectID `bson:"_id"`
	Code          string        `bson:"code"`
	Stage         string        `bson:"stage"`
	BnccComponent string        `bson:"bnccComponent"`
	AgeGroup      string        `bson:"ageGroup,omitempty"`
	Description   string        `bson:"description"`
	Targets       []targetDoc   `bson:"targets"`
	IsActive      bool          `bson:"isActive"`
	CreatedAt     time.Time     `bson:"createdAt"`
	UpdatedAt     time.Time     `bson:"updatedAt"`
}

func (d bnccSkillDoc) toDomain() domain.BnccSkill {
	targets := make([]domain.Target, len(d.Targets))
	for i, t := range d.Targets {
		targets[i] = domain.Target{GradeLevelID: t.GradeLevelID.Hex(), SubjectID: t.SubjectID.Hex()}
	}
	return domain.BnccSkill{
		ID: d.ID.Hex(), Code: d.Code, Stage: d.Stage, BnccComponent: d.BnccComponent, AgeGroup: d.AgeGroup,
		Description: d.Description, Targets: targets, IsActive: d.IsActive, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

// oid converte um ID hexadecimal. ID mal formado é erro de campo (422): o caso
// de uso já valida antes, isto é a última barreira.
func oid(field, hex string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return bson.ObjectID{}, errs.NewInvalid(field, errs.ReasonInvalid)
	}
	return id, nil
}

// oidOrNew usa o ID informado ou gera um novo quando vazio (seed).
func oidOrNew(field, hex string) (bson.ObjectID, error) {
	if hex == "" {
		return bson.NewObjectID(), nil
	}
	return oid(field, hex)
}

// oids converte uma lista de IDs, descartando duplicados e os mal formados
// (busca por lote: ID inválido simplesmente não é encontrado).
func oids(hexes []string) []bson.ObjectID {
	seen := map[bson.ObjectID]bool{}
	out := make([]bson.ObjectID, 0, len(hexes))
	for _, h := range hexes {
		id, err := bson.ObjectIDFromHex(h)
		if err != nil || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
