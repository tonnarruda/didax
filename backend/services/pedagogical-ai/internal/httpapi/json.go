package httpapi

import (
	"time"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/app"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
)

// --- conteúdo do plano (entrada e saída) ---------------------------------------------------

// RefJSON é uma competência ou habilidade BNCC.
type RefJSON struct {
	Code        string `json:"code"`
	Description string `json:"description,omitempty"`
}

// StageJSON é uma etapa da aula.
type StageJSON struct {
	Name            string   `json:"name"`
	DurationMinutes int      `json:"durationMinutes"`
	Description     string   `json:"description,omitempty"`
	TeacherScript   string   `json:"teacherScript,omitempty"`
	StudentAction   string   `json:"studentAction,omitempty"`
	Skills          []string `json:"skills"`
}

// ActivityJSON é uma atividade proposta.
type ActivityJSON struct {
	Title           string `json:"title"`
	Description     string `json:"description,omitempty"`
	DurationMinutes int    `json:"durationMinutes"`
}

// ContentJSON é o conteúdo do plano (§5).
type ContentJSON struct {
	Summary      string         `json:"summary"`
	Objectives   []string       `json:"objectives"`
	Competencies []RefJSON      `json:"competencies"`
	Skills       []RefJSON      `json:"skills"`
	Syllabus     string         `json:"syllabus"`
	Methodology  string         `json:"methodology"`
	Stages       []StageJSON    `json:"stages"`
	Resources    []string       `json:"resources"`
	Assessment   []string       `json:"assessment"`
	Activities   []ActivityJSON `json:"activities"`
	Homework     string         `json:"homework"`
	Notes        string         `json:"notes"`
}

// UnitJSON é uma unidade do plano anual.
type UnitJSON struct {
	Title       string    `json:"title"`
	Contents    []string  `json:"contents"`
	Skills      []RefJSON `json:"skills"`
	Lessons     int       `json:"lessons"`
	Methodology string    `json:"methodology,omitempty"`
}

// PeriodJSON é um período do plano anual.
type PeriodJSON struct {
	Name       string     `json:"name"`
	Units      []UnitJSON `json:"units"`
	Assessment []string   `json:"assessment"`
}

// AnnualJSON é a divisão do ano.
type AnnualJSON struct {
	PeriodKind     string       `json:"periodKind"`
	PeriodNumber   int          `json:"periodNumber"`
	LessonsPerWeek int          `json:"lessonsPerWeek"`
	Periods        []PeriodJSON `json:"periods"`
}

func strs(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func refsJSON(in []domain.BNCCRef) []RefJSON {
	out := make([]RefJSON, len(in))
	for i, r := range in {
		out[i] = RefJSON(r)
	}
	return out
}

func refsDomain(in []RefJSON) []domain.BNCCRef {
	if in == nil {
		return nil
	}
	out := make([]domain.BNCCRef, len(in))
	for i, r := range in {
		out[i] = domain.BNCCRef(r)
	}
	return out
}

func contentJSON(c domain.Content) ContentJSON {
	out := ContentJSON{Summary: c.Summary, Objectives: strs(c.Objectives), Competencies: refsJSON(c.Competencies),
		Skills: refsJSON(c.Skills), Syllabus: c.Syllabus, Methodology: c.Methodology, Resources: strs(c.Resources),
		Assessment: strs(c.Assessment), Homework: c.Homework, Notes: c.Notes,
		Stages: make([]StageJSON, len(c.Stages)), Activities: make([]ActivityJSON, len(c.Activities))}
	for i, s := range c.Stages {
		out.Stages[i] = StageJSON{Name: s.Name, DurationMinutes: s.DurationMinutes, Description: s.Description,
			TeacherScript: s.TeacherScript, StudentAction: s.StudentAction, Skills: strs(s.Skills)}
	}
	for i, a := range c.Activities {
		out.Activities[i] = ActivityJSON(a)
	}
	return out
}

func (c ContentJSON) domain() domain.Content {
	out := domain.Content{Summary: c.Summary, Objectives: c.Objectives, Competencies: refsDomain(c.Competencies),
		Skills: refsDomain(c.Skills), Syllabus: c.Syllabus, Methodology: c.Methodology, Resources: c.Resources,
		Assessment: c.Assessment, Homework: c.Homework, Notes: c.Notes}
	for _, s := range c.Stages {
		out.Stages = append(out.Stages, domain.Stage{Name: s.Name, DurationMinutes: s.DurationMinutes, Description: s.Description,
			TeacherScript: s.TeacherScript, StudentAction: s.StudentAction, Skills: s.Skills})
	}
	for _, a := range c.Activities {
		out.Activities = append(out.Activities, domain.Activity(a))
	}
	return out
}

func annualJSON(a *domain.Annual) *AnnualJSON {
	if a == nil {
		return nil
	}
	out := &AnnualJSON{PeriodKind: string(a.PeriodKind), PeriodNumber: a.PeriodNumber, LessonsPerWeek: a.LessonsPerWeek,
		Periods: make([]PeriodJSON, len(a.Periods))}
	for i, p := range a.Periods {
		pj := PeriodJSON{Name: p.Name, Assessment: strs(p.Assessment), Units: make([]UnitJSON, len(p.Units))}
		for j, u := range p.Units {
			pj.Units[j] = UnitJSON{Title: u.Title, Contents: strs(u.Contents), Skills: refsJSON(u.Skills), Lessons: u.Lessons, Methodology: u.Methodology}
		}
		out.Periods[i] = pj
	}
	return out
}

func (a *AnnualJSON) domain() *domain.Annual {
	if a == nil {
		return nil
	}
	out := &domain.Annual{PeriodKind: domain.PeriodKind(a.PeriodKind), PeriodNumber: a.PeriodNumber, LessonsPerWeek: a.LessonsPerWeek}
	for _, p := range a.Periods {
		dp := domain.AnnualPeriod{Name: p.Name, Assessment: p.Assessment}
		for _, u := range p.Units {
			dp.Units = append(dp.Units, domain.AnnualUnit{Title: u.Title, Contents: u.Contents, Skills: refsDomain(u.Skills), Lessons: u.Lessons, Methodology: u.Methodology})
		}
		out.Periods = append(out.Periods, dp)
	}
	return out
}

// --- briefing -----------------------------------------------------------------------------

// ClarificationJSON é uma resposta do esclarecimento.
type ClarificationJSON struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// BriefingJSON é o wizardInput (FR-63), igual na entrada e na saída.
type BriefingJSON struct {
	ClassGroupID       string              `json:"classGroupId"`
	SubjectID          string              `json:"subjectId"`
	Kind               string              `json:"kind,omitempty"`
	Base               string              `json:"base,omitempty"`
	Theme              string              `json:"theme,omitempty"`
	PreferredSkills    []string            `json:"preferredSkills,omitempty"`
	KnowledgeObjects   string              `json:"knowledgeObjects,omitempty"`
	LearningObjectives string              `json:"learningObjectives,omitempty"`
	DurationMinutes    int                 `json:"durationMinutes,omitempty"`
	Methodology        string              `json:"methodology,omitempty"`
	Language           string              `json:"language,omitempty"`
	Clarifications     []ClarificationJSON `json:"clarifications,omitempty"`
	BookSummary        string              `json:"bookSummary,omitempty"`
	PeriodKind         string              `json:"periodKind,omitempty"`
	PeriodNumber       int                 `json:"periodNumber,omitempty"`
	LessonsPerWeek     int                 `json:"lessonsPerWeek,omitempty"`
}

// FileJSON é um arquivo do briefing gravado: só nome e tipo (FR-64).
type FileJSON struct {
	Name        string `json:"name"`
	ContentType string `json:"contentType"`
}

// StoredBriefingJSON é o wizardInput gravado no plano.
type StoredBriefingJSON struct {
	BriefingJSON
	BookFile      *FileJSON `json:"bookFile,omitempty"`
	ReferenceFile *FileJSON `json:"referenceFile,omitempty"`
}

func (b BriefingJSON) domain() domain.Briefing {
	out := domain.Briefing{ClassGroupID: b.ClassGroupID, SubjectID: b.SubjectID, Kind: domain.Kind(b.Kind),
		Base: domain.Base(b.Base), Theme: b.Theme, PreferredSkills: b.PreferredSkills, KnowledgeObjects: b.KnowledgeObjects,
		LearningObjectives: b.LearningObjectives, DurationMinutes: b.DurationMinutes, Methodology: domain.Methodology(b.Methodology),
		Language: domain.Language(b.Language), BookSummary: b.BookSummary, PeriodKind: domain.PeriodKind(b.PeriodKind),
		PeriodNumber: b.PeriodNumber, LessonsPerWeek: b.LessonsPerWeek}
	for _, c := range b.Clarifications {
		out.Clarifications = append(out.Clarifications, domain.Clarification(c))
	}
	return out
}

func fileJSON(f *domain.File) *FileJSON {
	if f == nil {
		return nil
	}
	return &FileJSON{Name: f.Name, ContentType: f.ContentType}
}

func briefingJSON(b *domain.Briefing) *StoredBriefingJSON {
	if b == nil {
		return nil
	}
	out := &StoredBriefingJSON{BriefingJSON: BriefingJSON{ClassGroupID: b.ClassGroupID, SubjectID: b.SubjectID,
		Kind: string(b.Kind), Base: string(b.Base), Theme: b.Theme, PreferredSkills: b.PreferredSkills,
		KnowledgeObjects: b.KnowledgeObjects, LearningObjectives: b.LearningObjectives, DurationMinutes: b.DurationMinutes,
		Methodology: string(b.Methodology), Language: string(b.Language), BookSummary: b.BookSummary,
		PeriodKind: string(b.PeriodKind), PeriodNumber: b.PeriodNumber, LessonsPerWeek: b.LessonsPerWeek},
		BookFile: fileJSON(b.BookFile), ReferenceFile: fileJSON(b.ReferenceFile)}
	for _, c := range b.Clarifications {
		out.Clarifications = append(out.Clarifications, ClarificationJSON(c))
	}
	return out
}

// --- plano ----------------------------------------------------------------------------------

// PlanJSON é o plano na API. content e annual ficam fora da listagem (FR-75).
type PlanJSON struct {
	ID              string              `json:"id"`
	AcademicYearID  string              `json:"academicYearId"`
	ClassGroupID    string              `json:"classGroupId"`
	GradeLevelID    string              `json:"gradeLevelId"`
	SubjectID       string              `json:"subjectId"`
	AuthorUserID    string              `json:"authorUserId"`
	AuthorName      string              `json:"authorName,omitempty"`
	Kind            string              `json:"kind"`
	Origin          string              `json:"origin"`
	SourcePlanID    string              `json:"sourcePlanId,omitempty"`
	Adaptation      string              `json:"adaptation,omitempty"`
	Title           string              `json:"title"`
	DurationMinutes int                 `json:"durationMinutes"`
	WizardInput     *StoredBriefingJSON `json:"wizardInput,omitempty"`
	Content         *ContentJSON        `json:"content,omitempty"`
	Annual          *AnnualJSON         `json:"annual,omitempty"`
	BnccSkillCodes  []string            `json:"bnccSkillCodes"`
	BnccRemoved     []string            `json:"bnccRemoved"`
	Version         int                 `json:"version"`
	CreatedAt       time.Time           `json:"createdAt"`
	UpdatedAt       time.Time           `json:"updatedAt"`
}

func planJSON(p domain.Plan, full bool) PlanJSON {
	out := PlanJSON{ID: p.ID, AcademicYearID: p.AcademicYearID, ClassGroupID: p.ClassGroupID, GradeLevelID: p.GradeLevelID,
		SubjectID: p.SubjectID, AuthorUserID: p.AuthorUserID, Kind: string(p.Kind), Origin: string(p.Origin),
		SourcePlanID: p.SourcePlanID, Adaptation: p.Adaptation, Title: p.Title, DurationMinutes: p.DurationMinutes,
		BnccSkillCodes: strs(p.SkillCodes()), BnccRemoved: strs(p.BnccRemoved), Version: p.Version,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}
	if full {
		c := contentJSON(p.Content)
		out.Content, out.Annual, out.WizardInput = &c, annualJSON(p.Annual), briefingJSON(p.Wizard)
	}
	return out
}

// PlanResultJSON é a resposta das ações cobradas (FR-68, FR-71, FR-73).
type PlanResultJSON struct {
	Plan        PlanJSON `json:"plan"`
	Summary     string   `json:"summary,omitempty"`
	CreditsUsed int      `json:"creditsUsed"`
	Available   int      `json:"available"`
	BnccRemoved []string `json:"bnccRemoved"`
}

func planResultJSON(r app.PlanResult, summary string) PlanResultJSON {
	return PlanResultJSON{Plan: planJSON(r.Plan, true), Summary: summary, CreditsUsed: r.CreditsUsed,
		Available: r.Available, BnccRemoved: strs(r.BnccRemoved)}
}

// PlanPageJSON é uma página da listagem.
type PlanPageJSON struct {
	Items      []PlanJSON `json:"items"`
	NextCursor string     `json:"nextCursor,omitempty"`
}

func planPageJSON(p app.PlanPage) PlanPageJSON {
	out := PlanPageJSON{Items: make([]PlanJSON, len(p.Items)), NextCursor: p.NextCursor}
	for i, it := range p.Items {
		out.Items[i] = planJSON(it.Plan, false)
		out.Items[i].AuthorName = it.AuthorName
	}
	return out
}

// --- esclarecimento, habilidades, carteira ---------------------------------------------------

// QuestionJSON é uma pergunta do esclarecimento.
type QuestionJSON struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

// ClarifyJSON é a resposta da FR-66.
type ClarifyJSON struct {
	Questions   []QuestionJSON `json:"questions"`
	CreditsUsed int            `json:"creditsUsed"`
	Available   int            `json:"available"`
}

func clarifyJSON(r app.ClarifyResult) ClarifyJSON {
	out := ClarifyJSON{Questions: make([]QuestionJSON, len(r.Questions)), CreditsUsed: r.CreditsUsed, Available: r.Available}
	for i, q := range r.Questions {
		out.Questions[i] = QuestionJSON{Question: q.Question, Options: strs(q.Options)}
	}
	return out
}

// SkillJSON é uma habilidade da busca (FR-67).
type SkillJSON struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

func skillsJSON(in []prompts.Skill) []SkillJSON {
	out := make([]SkillJSON, len(in))
	for i, s := range in {
		out[i] = SkillJSON(s)
	}
	return out
}

// LedgerJSON é um movimento da carteira.
type LedgerJSON struct {
	ID                 string    `json:"id"`
	Kind               string    `json:"kind"`
	Action             string    `json:"action,omitempty"`
	Credits            int       `json:"credits"`
	FromMonthly        int       `json:"fromMonthly"`
	FromExtra          int       `json:"fromExtra"`
	Period             string    `json:"period"`
	CreditTableVersion string    `json:"creditTableVersion,omitempty"`
	LessonPlanID       string    `json:"lessonPlanId,omitempty"`
	UserID             string    `json:"userId,omitempty"`
	Reason             string    `json:"reason,omitempty"`
	CreatedAt          time.Time `json:"createdAt"`
}

// WalletJSON é a carteira completa (FR-59 para admin e coordenador, FR-60).
type WalletJSON struct {
	Period           string       `json:"period"`
	MonthlyAllowance int          `json:"monthlyAllowance"`
	MonthlyRemaining int          `json:"monthlyRemaining"`
	ExtraCredits     int          `json:"extraCredits"`
	Available        int          `json:"available"`
	Reserved         int          `json:"reserved"`
	Ledger           []LedgerJSON `json:"ledger"`
}

// TeacherWalletJSON é a carteira do professor (FR-59).
type TeacherWalletJSON struct {
	Period    string `json:"period"`
	Available int    `json:"available"`
}

// BackofficeWalletJSON é a carteira no backoffice (FR-60): custo do mês em US$.
type BackofficeWalletJSON struct {
	WalletJSON
	MonthCostUSD  float64 `json:"monthCostUsd"`
	UnpricedCalls int     `json:"unpricedCalls"`
}

func walletJSON(v app.WalletView) WalletJSON {
	out := WalletJSON{Period: v.Period, MonthlyAllowance: v.MonthlyAllowance, MonthlyRemaining: v.MonthlyRemaining,
		ExtraCredits: v.ExtraCredits, Available: v.Available, Reserved: v.Reserved, Ledger: make([]LedgerJSON, len(v.Ledger))}
	for i, e := range v.Ledger {
		out.Ledger[i] = LedgerJSON{ID: e.ID, Kind: string(e.Kind), Action: string(e.Action), Credits: e.Credits,
			FromMonthly: e.FromMonthly, FromExtra: e.FromExtra, Period: e.Period, CreditTableVersion: e.CreditTableVersion,
			LessonPlanID: e.LessonPlanID, UserID: e.UserID, Reason: e.Reason, CreatedAt: e.CreatedAt}
	}
	return out
}
