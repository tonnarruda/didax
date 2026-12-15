package store

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
)

// Collections do serviço (SPEC-004 §5). Só estas, com o prefixo ai_ (AR-05).
const (
	CollWallets = "ai_wallets"
	CollLedger  = "ai_usage_ledger"
	CollCalls   = "ai_calls"
	CollPlans   = "ai_lesson_plans"
)

// --- carteira -----------------------------------------------------------------------------

type reservationDoc struct {
	OperationID string    `bson:"operationId"`
	Action      string    `bson:"action"`
	Monthly     int       `bson:"monthly"`
	Extra       int       `bson:"extra"`
	Period      string    `bson:"period"`
	At          time.Time `bson:"at"`
}

type walletDoc struct {
	ID               bson.ObjectID    `bson:"_id"`
	SchoolID         bson.ObjectID    `bson:"schoolId"`
	Period           string           `bson:"period"`
	MonthlyAllowance int              `bson:"monthlyAllowance"`
	MonthlyRemaining int              `bson:"monthlyRemaining"`
	ExtraCredits     int              `bson:"extraCredits"`
	Reservations     []reservationDoc `bson:"reservations"`
	Version          int64            `bson:"version"`
	CreatedAt        time.Time        `bson:"createdAt"`
	UpdatedAt        time.Time        `bson:"updatedAt"`
}

func (d walletDoc) toDomain() domain.Wallet {
	w := domain.Wallet{
		ID: d.ID.Hex(), SchoolID: d.SchoolID.Hex(), Period: d.Period, MonthlyAllowance: d.MonthlyAllowance,
		MonthlyRemaining: d.MonthlyRemaining, ExtraCredits: d.ExtraCredits, Version: d.Version,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
	for _, r := range d.Reservations {
		w.Reservations = append(w.Reservations, domain.Reservation{OperationID: r.OperationID, Action: domain.Action(r.Action),
			Monthly: r.Monthly, Extra: r.Extra, Period: r.Period, At: r.At})
	}
	return w
}

func reservationsDoc(rs []domain.Reservation) []reservationDoc {
	out := make([]reservationDoc, 0, len(rs))
	for _, r := range rs {
		out = append(out, reservationDoc{OperationID: r.OperationID, Action: string(r.Action), Monthly: r.Monthly, Extra: r.Extra, Period: r.Period, At: r.At})
	}
	return out
}

// --- ledger -------------------------------------------------------------------------------

type ledgerDoc struct {
	ID                 string        `bson:"_id"`
	SchoolID           bson.ObjectID `bson:"schoolId"`
	UserID             string        `bson:"userId,omitempty"`
	Kind               string        `bson:"kind"`
	Action             string        `bson:"action,omitempty"`
	Credits            int           `bson:"credits"`
	FromMonthly        int           `bson:"fromMonthly"`
	FromExtra          int           `bson:"fromExtra"`
	Period             string        `bson:"period"`
	CreditTableVersion string        `bson:"creditTableVersion,omitempty"`
	LessonPlanID       string        `bson:"lessonPlanId,omitempty"`
	Reason             string        `bson:"reason,omitempty"`
	CreatedAt          time.Time     `bson:"createdAt"`
}

func (d ledgerDoc) toDomain() domain.LedgerEntry {
	return domain.LedgerEntry{
		ID: d.ID, SchoolID: d.SchoolID.Hex(), UserID: d.UserID, Kind: domain.LedgerKind(d.Kind), Action: domain.Action(d.Action),
		Credits: d.Credits, FromMonthly: d.FromMonthly, FromExtra: d.FromExtra, Period: d.Period,
		CreditTableVersion: d.CreditTableVersion, LessonPlanID: d.LessonPlanID, Reason: d.Reason, CreatedAt: d.CreatedAt,
	}
}

// --- chamadas -----------------------------------------------------------------------------

// CallRecord é uma linha de ai_calls (BR-47).
type CallRecord struct {
	SchoolID         string
	UserID           string
	OperationID      string
	Action           domain.Action
	Model            string
	OK               bool
	Partial          bool
	ErrorKind        string
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	CostMicroUSD     int64
	Priced           bool
	DurationMs       int64
	CreatedAt        time.Time
}

type callDoc struct {
	ID               bson.ObjectID `bson:"_id"`
	SchoolID         bson.ObjectID `bson:"schoolId"`
	UserID           string        `bson:"userId"`
	OperationID      string        `bson:"operationId"`
	Action           string        `bson:"action"`
	Model            string        `bson:"model"`
	OK               bool          `bson:"ok"`
	Partial          bool          `bson:"partial"`
	ErrorKind        string        `bson:"errorKind,omitempty"`
	InputTokens      int64         `bson:"inputTokens"`
	OutputTokens     int64         `bson:"outputTokens"`
	CacheReadTokens  int64         `bson:"cacheReadTokens"`
	CacheWriteTokens int64         `bson:"cacheWriteTokens"`
	CostMicroUSD     int64         `bson:"costMicroUSD"`
	Priced           bool          `bson:"priced"`
	DurationMs       int64         `bson:"durationMs"`
	CreatedAt        time.Time     `bson:"createdAt"`
}

// --- planos ---------------------------------------------------------------------------------

type refDoc struct {
	Code        string `bson:"code"`
	Description string `bson:"description"`
}

type stageDoc struct {
	Name            string   `bson:"name"`
	DurationMinutes int      `bson:"durationMinutes"`
	Description     string   `bson:"description"`
	TeacherScript   string   `bson:"teacherScript"`
	StudentAction   string   `bson:"studentAction"`
	Skills          []string `bson:"skills"`
}

type activityDoc struct {
	Title           string `bson:"title"`
	Description     string `bson:"description"`
	DurationMinutes int    `bson:"durationMinutes"`
}

type contentDoc struct {
	Summary      string        `bson:"summary"`
	Objectives   []string      `bson:"objectives"`
	Competencies []refDoc      `bson:"competencies"`
	Skills       []refDoc      `bson:"skills"`
	Syllabus     string        `bson:"syllabus"`
	Methodology  string        `bson:"methodology"`
	Stages       []stageDoc    `bson:"stages"`
	Resources    []string      `bson:"resources"`
	Assessment   []string      `bson:"assessment"`
	Activities   []activityDoc `bson:"activities"`
	Homework     string        `bson:"homework"`
	Notes        string        `bson:"notes"`
}

type unitDoc struct {
	Title       string   `bson:"title"`
	Contents    []string `bson:"contents"`
	Skills      []refDoc `bson:"skills"`
	Lessons     int      `bson:"lessons"`
	Methodology string   `bson:"methodology"`
}

type periodDoc struct {
	Name       string    `bson:"name"`
	Units      []unitDoc `bson:"units"`
	Assessment []string  `bson:"assessment"`
}

type annualDoc struct {
	PeriodKind     string      `bson:"periodKind"`
	PeriodNumber   int         `bson:"periodNumber"`
	LessonsPerWeek int         `bson:"lessonsPerWeek"`
	Periods        []periodDoc `bson:"periods"`
}

type fileRefDoc struct {
	Name        string `bson:"name"`
	ContentType string `bson:"contentType"`
}

type clarificationDoc struct {
	Question string `bson:"question"`
	Answer   string `bson:"answer"`
}

// wizardDoc é o briefing gravado: sem os bytes dos arquivos (FR-64).
type wizardDoc struct {
	ClassGroupID       string             `bson:"classGroupId"`
	SubjectID          string             `bson:"subjectId"`
	Kind               string             `bson:"kind"`
	Base               string             `bson:"base"`
	Theme              string             `bson:"theme"`
	PreferredSkills    []string           `bson:"preferredSkills"`
	KnowledgeObjects   string             `bson:"knowledgeObjects"`
	LearningObjectives string             `bson:"learningObjectives"`
	DurationMinutes    int                `bson:"durationMinutes"`
	Methodology        string             `bson:"methodology"`
	Language           string             `bson:"language"`
	Clarifications     []clarificationDoc `bson:"clarifications"`
	BookSummary        string             `bson:"bookSummary"`
	PeriodKind         string             `bson:"periodKind,omitempty"`
	PeriodNumber       int                `bson:"periodNumber,omitempty"`
	LessonsPerWeek     int                `bson:"lessonsPerWeek,omitempty"`
	BookFile           *fileRefDoc        `bson:"bookFile,omitempty"`
	ReferenceFile      *fileRefDoc        `bson:"referenceFile,omitempty"`
}

type planDoc struct {
	ID              bson.ObjectID `bson:"_id"`
	SchoolID        bson.ObjectID `bson:"schoolId"`
	AcademicYearID  string        `bson:"academicYearId"`
	ClassGroupID    bson.ObjectID `bson:"classGroupId"`
	GradeLevelID    string        `bson:"gradeLevelId"`
	SubjectID       bson.ObjectID `bson:"subjectId"`
	AuthorUserID    bson.ObjectID `bson:"authorUserId"`
	Kind            string        `bson:"kind"`
	Origin          string        `bson:"origin"`
	SourcePlanID    string        `bson:"sourcePlanId,omitempty"`
	Adaptation      string        `bson:"adaptation,omitempty"`
	Title           string        `bson:"title"`
	DurationMinutes int           `bson:"durationMinutes"`
	Wizard          *wizardDoc    `bson:"wizardInput,omitempty"`
	Content         contentDoc    `bson:"content"`
	Annual          *annualDoc    `bson:"annual,omitempty"`
	BnccSkillCodes  []string      `bson:"bnccSkillCodes"`
	BnccRemoved     []string      `bson:"bnccRemoved"`
	OperationID     string        `bson:"operationId,omitempty"`
	IdempotencyKey  string        `bson:"idempotencyKey,omitempty"`
	Version         int           `bson:"version"`
	CreatedAt       time.Time     `bson:"createdAt"`
	UpdatedAt       time.Time     `bson:"updatedAt"`
}

func refsDoc(in []domain.BNCCRef) []refDoc {
	out := make([]refDoc, 0, len(in))
	for _, r := range in {
		out = append(out, refDoc{r.Code, r.Description})
	}
	return out
}

func refsDomain(in []refDoc) []domain.BNCCRef {
	if len(in) == 0 {
		return nil
	}
	out := make([]domain.BNCCRef, 0, len(in))
	for _, r := range in {
		out = append(out, domain.BNCCRef{Code: r.Code, Description: r.Description})
	}
	return out
}

func strs(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func nilIfEmpty(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	return in
}

func contentToDoc(c domain.Content) contentDoc {
	d := contentDoc{Summary: c.Summary, Objectives: strs(c.Objectives), Competencies: refsDoc(c.Competencies), Skills: refsDoc(c.Skills),
		Syllabus: c.Syllabus, Methodology: c.Methodology, Resources: strs(c.Resources), Assessment: strs(c.Assessment),
		Homework: c.Homework, Notes: c.Notes, Stages: []stageDoc{}, Activities: []activityDoc{}}
	for _, s := range c.Stages {
		d.Stages = append(d.Stages, stageDoc{s.Name, s.DurationMinutes, s.Description, s.TeacherScript, s.StudentAction, strs(s.Skills)})
	}
	for _, a := range c.Activities {
		d.Activities = append(d.Activities, activityDoc{a.Title, a.Description, a.DurationMinutes})
	}
	return d
}

func contentToDomain(d contentDoc) domain.Content {
	c := domain.Content{Summary: d.Summary, Objectives: nilIfEmpty(d.Objectives), Competencies: refsDomain(d.Competencies), Skills: refsDomain(d.Skills),
		Syllabus: d.Syllabus, Methodology: d.Methodology, Resources: nilIfEmpty(d.Resources), Assessment: nilIfEmpty(d.Assessment),
		Homework: d.Homework, Notes: d.Notes}
	for _, s := range d.Stages {
		c.Stages = append(c.Stages, domain.Stage{Name: s.Name, DurationMinutes: s.DurationMinutes, Description: s.Description,
			TeacherScript: s.TeacherScript, StudentAction: s.StudentAction, Skills: nilIfEmpty(s.Skills)})
	}
	for _, a := range d.Activities {
		c.Activities = append(c.Activities, domain.Activity{Title: a.Title, Description: a.Description, DurationMinutes: a.DurationMinutes})
	}
	return c
}

func annualToDoc(a *domain.Annual) *annualDoc {
	if a == nil {
		return nil
	}
	d := &annualDoc{PeriodKind: string(a.PeriodKind), PeriodNumber: a.PeriodNumber, LessonsPerWeek: a.LessonsPerWeek, Periods: []periodDoc{}}
	for _, p := range a.Periods {
		pd := periodDoc{Name: p.Name, Assessment: strs(p.Assessment), Units: []unitDoc{}}
		for _, u := range p.Units {
			pd.Units = append(pd.Units, unitDoc{u.Title, strs(u.Contents), refsDoc(u.Skills), u.Lessons, u.Methodology})
		}
		d.Periods = append(d.Periods, pd)
	}
	return d
}

func annualToDomain(d *annualDoc) *domain.Annual {
	if d == nil {
		return nil
	}
	a := &domain.Annual{PeriodKind: domain.PeriodKind(d.PeriodKind), PeriodNumber: d.PeriodNumber, LessonsPerWeek: d.LessonsPerWeek}
	for _, p := range d.Periods {
		dp := domain.AnnualPeriod{Name: p.Name, Assessment: nilIfEmpty(p.Assessment)}
		for _, u := range p.Units {
			dp.Units = append(dp.Units, domain.AnnualUnit{Title: u.Title, Contents: nilIfEmpty(u.Contents), Skills: refsDomain(u.Skills), Lessons: u.Lessons, Methodology: u.Methodology})
		}
		a.Periods = append(a.Periods, dp)
	}
	return a
}

func wizardToDoc(b *domain.Briefing) *wizardDoc {
	if b == nil {
		return nil
	}
	// fileRefDoc só tem nome e tipo: os bytes dos arquivos não têm onde ser gravados (FR-64).
	s := *b
	d := &wizardDoc{ClassGroupID: s.ClassGroupID, SubjectID: s.SubjectID, Kind: string(s.Kind), Base: string(s.Base), Theme: s.Theme,
		PreferredSkills: strs(s.PreferredSkills), KnowledgeObjects: s.KnowledgeObjects, LearningObjectives: s.LearningObjectives,
		DurationMinutes: s.DurationMinutes, Methodology: string(s.Methodology), Language: string(s.Language), BookSummary: s.BookSummary,
		PeriodKind: string(s.PeriodKind), PeriodNumber: s.PeriodNumber, LessonsPerWeek: s.LessonsPerWeek, Clarifications: []clarificationDoc{}}
	for _, c := range s.Clarifications {
		d.Clarifications = append(d.Clarifications, clarificationDoc{c.Question, c.Answer})
	}
	if s.BookFile != nil {
		d.BookFile = &fileRefDoc{s.BookFile.Name, s.BookFile.ContentType}
	}
	if s.ReferenceFile != nil {
		d.ReferenceFile = &fileRefDoc{s.ReferenceFile.Name, s.ReferenceFile.ContentType}
	}
	return d
}

func wizardToDomain(d *wizardDoc) *domain.Briefing {
	if d == nil {
		return nil
	}
	b := &domain.Briefing{ClassGroupID: d.ClassGroupID, SubjectID: d.SubjectID, Kind: domain.Kind(d.Kind), Base: domain.Base(d.Base),
		Theme: d.Theme, PreferredSkills: nilIfEmpty(d.PreferredSkills), KnowledgeObjects: d.KnowledgeObjects, LearningObjectives: d.LearningObjectives,
		DurationMinutes: d.DurationMinutes, Methodology: domain.Methodology(d.Methodology), Language: domain.Language(d.Language),
		BookSummary: d.BookSummary, PeriodKind: domain.PeriodKind(d.PeriodKind), PeriodNumber: d.PeriodNumber, LessonsPerWeek: d.LessonsPerWeek}
	for _, c := range d.Clarifications {
		b.Clarifications = append(b.Clarifications, domain.Clarification{Question: c.Question, Answer: c.Answer})
	}
	if d.BookFile != nil {
		b.BookFile = &domain.File{Name: d.BookFile.Name, ContentType: d.BookFile.ContentType}
	}
	if d.ReferenceFile != nil {
		b.ReferenceFile = &domain.File{Name: d.ReferenceFile.Name, ContentType: d.ReferenceFile.ContentType}
	}
	return b
}

func (d planDoc) toDomain() domain.Plan {
	return domain.Plan{
		ID: d.ID.Hex(), SchoolID: d.SchoolID.Hex(), AcademicYearID: d.AcademicYearID, ClassGroupID: d.ClassGroupID.Hex(),
		GradeLevelID: d.GradeLevelID, SubjectID: d.SubjectID.Hex(), AuthorUserID: d.AuthorUserID.Hex(), Kind: domain.Kind(d.Kind),
		Origin: domain.Origin(d.Origin), SourcePlanID: d.SourcePlanID, Adaptation: d.Adaptation, Title: d.Title,
		DurationMinutes: d.DurationMinutes, Wizard: wizardToDomain(d.Wizard), Content: contentToDomain(d.Content),
		Annual: annualToDomain(d.Annual), BnccRemoved: nilIfEmpty(d.BnccRemoved), OperationID: d.OperationID,
		IdempotencyKey: d.IdempotencyKey, Version: d.Version, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}
