package mongo

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Mapeamento entre o documento BSON e o tipo de domínio.
//
// A tradução é explícita, e não por tags `bson` no domínio, para que a forma do
// documento possa mudar sem tocar nas regras — e para que o domínio não carregue
// dependência de driver (plan.md D2).

type infoDoc struct {
	Title           string   `bson:"title"`
	Subject         string   `bson:"subject,omitempty"`
	Grade           string   `bson:"grade,omitempty"`
	ClassIDs        []string `bson:"class_ids,omitempty"`
	DurationMinutes int      `bson:"duration_minutes,omitempty"`
}

type refDoc struct {
	Code        string `bson:"code"`
	Description string `bson:"description,omitempty"`
}

type stageDoc struct {
	Name            string   `bson:"name"`
	DurationMinutes int      `bson:"duration_minutes,omitempty"`
	Description     string   `bson:"description,omitempty"`
	TeacherScript   string   `bson:"teacher_script,omitempty"`
	StudentAction   string   `bson:"student_action,omitempty"`
	Skills          []string `bson:"skills,omitempty"`
}

type activityDoc struct {
	Title           string `bson:"title"`
	Description     string `bson:"description,omitempty"`
	DurationMinutes int    `bson:"duration_minutes,omitempty"`
}

type contentDoc struct {
	Objectives   []string      `bson:"objectives,omitempty"`
	Competencies []refDoc      `bson:"competencies,omitempty"`
	Skills       []refDoc      `bson:"skills,omitempty"`
	Syllabus     string        `bson:"syllabus,omitempty"`
	Methodology  string        `bson:"methodology,omitempty"`
	Stages       []stageDoc    `bson:"stages,omitempty"`
	Resources    []string      `bson:"resources,omitempty"`
	Assessment   []string      `bson:"assessment,omitempty"`
	Activities   []activityDoc `bson:"activities,omitempty"`
	Homework     string        `bson:"homework,omitempty"`
	Notes        string        `bson:"notes,omitempty"`
	Annual       *annualDoc    `bson:"annual,omitempty"`
}

// annualDoc é a divisão do ano do plano anual (FR-39).
type annualDoc struct {
	PeriodKind     string            `bson:"period_kind"`
	PeriodNumber   int               `bson:"period_number,omitempty"`
	LessonsPerWeek int               `bson:"lessons_per_week,omitempty"`
	Periods        []annualPeriodDoc `bson:"periods,omitempty"`
}

type annualPeriodDoc struct {
	Name       string          `bson:"name"`
	Start      string          `bson:"start,omitempty"`
	End        string          `bson:"end,omitempty"`
	Units      []annualUnitDoc `bson:"units,omitempty"`
	Assessment []string        `bson:"assessment,omitempty"`
}

type annualUnitDoc struct {
	Title       string   `bson:"title"`
	Contents    []string `bson:"contents,omitempty"`
	Skills      []refDoc `bson:"skills,omitempty"`
	Lessons     int      `bson:"lessons,omitempty"`
	Methodology string   `bson:"methodology,omitempty"`
}

type wizardDoc struct {
	Subject            string          `bson:"subject"`
	Grade              string          `bson:"grade"`
	SchoolStage        string          `bson:"school_stage,omitempty"`
	Theme              string          `bson:"theme"`
	Skills             []refDoc        `bson:"skills,omitempty"`
	KnowledgeObjects   string          `bson:"knowledge_objects,omitempty"`
	LearningObjectives string          `bson:"learning_objectives,omitempty"`
	DurationMinutes    int             `bson:"duration_minutes,omitempty"`
	Methodology        string          `bson:"methodology,omitempty"`
	Language           string          `bson:"language,omitempty"`
	Attachments        []attachmentDoc `bson:"attachments,omitempty"`
	WebSearch          bool            `bson:"web_search,omitempty"`
	// FR-38/FR-45. O PDF do livro nunca é gravado: só o nome do arquivo.
	Kind           string `bson:"kind,omitempty"`
	Base           string `bson:"base,omitempty"`
	BookTitle      string `bson:"book_title,omitempty"`
	BookSummary    string `bson:"book_summary,omitempty"`
	BookFileName   string `bson:"book_file_name,omitempty"`
	PeriodKind     string `bson:"period_kind,omitempty"`
	PeriodNumber   int    `bson:"period_number,omitempty"`
	LessonsPerWeek int    `bson:"lessons_per_week,omitempty"`
}

type attachmentDoc struct {
	Name string `bson:"name"`
	URL  string `bson:"url,omitempty"`
}

type shareDoc struct {
	ID        string    `bson:"id"`
	Target    string    `bson:"target"`
	TargetID  string    `bson:"target_id"`
	Access    string    `bson:"access"`
	SharedBy  string    `bson:"shared_by,omitempty"`
	CreatedAt time.Time `bson:"created_at"`
}

type planDoc struct {
	ID           string `bson:"_id"`
	TenantID     string `bson:"tenant_id"`
	OwnerID      string `bson:"owner_id"`
	Status       string `bson:"status"`
	Origin       string `bson:"origin"`
	SourcePlanID string `bson:"source_plan_id,omitempty"`
	Version      int    `bson:"version"`
	Revision     int    `bson:"revision"`
	Favorite     bool   `bson:"favorite"`
	Year         int    `bson:"year"`
	// Kind ausente nos planos anteriores ao FR-38: vale como aula.
	Kind string `bson:"kind,omitempty"`

	Info    infoDoc    `bson:"info"`
	Content contentDoc `bson:"content"`

	WizardInput *wizardDoc     `bson:"wizard_input,omitempty"`
	AITrack     *aiTrackDoc    `bson:"ai_track,omitempty"`
	Sequence    *sequenceDoc   `bson:"sequence,omitempty"`
	Adaptation  *adaptationDoc `bson:"adaptation,omitempty"`
	Shares      []shareDoc     `bson:"shares,omitempty"`
	SearchTerms []string       `bson:"search_terms,omitempty"`

	PreArchiveStatus string `bson:"pre_archive_status,omitempty"`
	PreTrashStatus   string `bson:"pre_trash_status,omitempty"`

	CreatedAt   time.Time  `bson:"created_at"`
	UpdatedAt   time.Time  `bson:"updated_at"`
	PublishedAt *time.Time `bson:"published_at,omitempty"`
	ArchivedAt  *time.Time `bson:"archived_at,omitempty"`
	TrashedAt   *time.Time `bson:"trashed_at,omitempty"`
	PurgeAfter  *time.Time `bson:"purge_after,omitempty"`

	ReviewComment  string     `bson:"review_comment,omitempty"`
	ReviewDueAt    *time.Time `bson:"review_due_at,omitempty"`
	ReviewedBy     string     `bson:"reviewed_by,omitempty"`
	ReviewedAt     time.Time  `bson:"reviewed_at,omitempty"`
	AwaitingReview bool       `bson:"awaiting_review,omitempty"`
}

type authorDoc struct {
	UserID string `bson:"user_id"`
	Name   string `bson:"name,omitempty"`
	Role   string `bson:"role"`
}

type versionDoc struct {
	ID        string     `bson:"_id"`
	VersionID string     `bson:"version_id"`
	PlanID    string     `bson:"plan_id"`
	TenantID  string     `bson:"tenant_id"`
	Number    int        `bson:"number"`
	Status    string     `bson:"status"`
	Info      infoDoc    `bson:"info"`
	Content   contentDoc `bson:"content"`
	Reason    string     `bson:"reason"`
	Author    authorDoc  `bson:"author"`
	CreatedAt time.Time  `bson:"created_at"`
}

// --------------------------------------------------------- domínio → doc -----

func toPlanDoc(p *lessonplan.Plan) planDoc {
	d := planDoc{
		ID:               p.ID,
		TenantID:         p.TenantID,
		OwnerID:          p.OwnerID,
		Status:           string(p.Status),
		Origin:           string(p.Origin),
		SourcePlanID:     p.SourcePlanID,
		Version:          p.Version,
		Revision:         p.Revision,
		Favorite:         p.Favorite,
		Year:             p.Year,
		Kind:             string(p.Kind),
		Info:             toInfoDoc(p.Info),
		Content:          toContentDoc(p.Content),
		AITrack:          toAITrackDoc(p.AITrack),
		SearchTerms:      p.SearchTerms,
		PreArchiveStatus: string(p.PreArchiveStatus),
		PreTrashStatus:   string(p.PreTrashStatus),
		CreatedAt:        p.CreatedAt,
		UpdatedAt:        p.UpdatedAt,
		PublishedAt:      p.PublishedAt,
		ArchivedAt:       p.ArchivedAt,
		TrashedAt:        p.TrashedAt,
		PurgeAfter:       p.PurgeAfter,
		ReviewComment:    p.ReviewComment,
		ReviewDueAt:      p.ReviewDueAt,
		ReviewedBy:       p.ReviewedBy,
		ReviewedAt:       p.ReviewedAt,
		AwaitingReview:   p.AwaitingReview,
	}
	if a := p.Adaptation; a != nil {
		d.Adaptation = &adaptationDoc{SourcePlanID: a.SourcePlanID, Action: string(a.Action)}
	}
	if q := p.Sequence; q != nil {
		d.Sequence = &sequenceDoc{
			AnnualPlanID: q.AnnualPlanID, PeriodIndex: q.PeriodIndex, UnitIndex: q.UnitIndex,
			UnitTitle: q.UnitTitle, Position: q.Position, Total: q.Total,
		}
	}
	if w := p.WizardInput; w != nil {
		skills := make([]refDoc, 0, len(w.Skills))
		for _, s := range w.Skills {
			skills = append(skills, refDoc{Code: s.Code, Description: s.Description})
		}
		atts := make([]attachmentDoc, 0, len(w.Attachments))
		for _, a := range w.Attachments {
			atts = append(atts, attachmentDoc{Name: a.Name, URL: a.URL})
		}
		d.WizardInput = &wizardDoc{
			Subject:            w.Subject,
			Grade:              w.Grade,
			SchoolStage:        string(w.SchoolStage),
			Theme:              w.Theme,
			Skills:             skills,
			KnowledgeObjects:   w.KnowledgeObjects,
			LearningObjectives: w.LearningObjectives,
			DurationMinutes:    w.DurationMinutes,
			Methodology:        string(w.Methodology),
			Language:           string(w.Language),
			Attachments:        atts,
			WebSearch:          w.WebSearch,
			Kind:               string(w.Kind),
			Base:               string(w.Base),
			BookTitle:          w.BookTitle,
			BookSummary:        w.BookSummary,
			BookFileName:       w.BookFileName,
			PeriodKind:         string(w.PeriodKind),
			PeriodNumber:       w.PeriodNumber,
			LessonsPerWeek:     w.LessonsPerWeek,
		}
	}
	for _, s := range p.Shares {
		d.Shares = append(d.Shares, shareDoc{
			ID: s.ID, Target: string(s.Target), TargetID: s.TargetID,
			Access: string(s.Access), SharedBy: s.SharedBy, CreatedAt: s.CreatedAt,
		})
	}
	return d
}

func toInfoDoc(i lessonplan.Info) infoDoc {
	return infoDoc{
		Title: i.Title, Subject: i.Subject, Grade: i.Grade,
		ClassIDs: i.ClassIDs, DurationMinutes: i.DurationMinutes,
	}
}

func toContentDoc(c lessonplan.Content) contentDoc {
	d := contentDoc{
		Objectives: c.Objectives, Syllabus: c.Syllabus, Methodology: c.Methodology,
		Resources: c.Resources, Assessment: c.Assessment,
		Homework: c.Homework, Notes: c.Notes,
	}
	for _, r := range c.Competencies {
		d.Competencies = append(d.Competencies, refDoc{Code: r.Code, Description: r.Description})
	}
	for _, r := range c.Skills {
		d.Skills = append(d.Skills, refDoc{Code: r.Code, Description: r.Description})
	}
	for _, s := range c.Stages {
		d.Stages = append(d.Stages, stageDoc{
			Name: s.Name, DurationMinutes: s.DurationMinutes, Description: s.Description,
			TeacherScript: s.TeacherScript, StudentAction: s.StudentAction, Skills: s.Skills,
		})
	}
	for _, a := range c.Activities {
		d.Activities = append(d.Activities, activityDoc{
			Title: a.Title, Description: a.Description, DurationMinutes: a.DurationMinutes,
		})
	}
	if a := c.Annual; a != nil {
		ad := &annualDoc{PeriodKind: string(a.PeriodKind), PeriodNumber: a.PeriodNumber, LessonsPerWeek: a.LessonsPerWeek}
		for _, p := range a.Periods {
			pd := annualPeriodDoc{Name: p.Name, Start: p.Start, End: p.End, Assessment: p.Assessment}
			for _, u := range p.Units {
				ud := annualUnitDoc{Title: u.Title, Contents: u.Contents, Lessons: u.Lessons, Methodology: u.Methodology}
				for _, r := range u.Skills {
					ud.Skills = append(ud.Skills, refDoc{Code: r.Code, Description: r.Description})
				}
				pd.Units = append(pd.Units, ud)
			}
			ad.Periods = append(ad.Periods, pd)
		}
		d.Annual = ad
	}
	return d
}

func toVersionDoc(v *lessonplan.Version) versionDoc {
	return versionDoc{
		// _id determinístico torna a inserção idempotente e garante um único
		// snapshot por (plano, número) — ver data-model.md § Concorrência.
		ID:        versionID(v.PlanID, v.Number),
		VersionID: v.ID,
		PlanID:    v.PlanID,
		TenantID:  v.TenantID,
		Number:    v.Number,
		Status:    string(v.Status),
		Info:      toInfoDoc(v.Info),
		Content:   toContentDoc(v.Content),
		Reason:    v.Reason,
		Author: authorDoc{
			UserID: v.Author.UserID, Name: v.Author.Name, Role: string(v.Author.Role),
		},
		CreatedAt: v.CreatedAt,
	}
}

// --------------------------------------------------------- doc → domínio -----

func (d planDoc) toDomain() *lessonplan.Plan {
	p := &lessonplan.Plan{
		ID:               d.ID,
		TenantID:         d.TenantID,
		OwnerID:          d.OwnerID,
		Status:           lessonplan.Status(d.Status),
		Origin:           lessonplan.Origin(d.Origin),
		SourcePlanID:     d.SourcePlanID,
		Version:          d.Version,
		Revision:         d.Revision,
		Favorite:         d.Favorite,
		Year:             d.Year,
		Kind:             lessonplan.Kind(d.Kind).OrLesson(),
		AITrack:          fromAITrackDoc(d.AITrack),
		Info:             d.Info.toDomain(),
		Content:          d.Content.toDomain(),
		SearchTerms:      d.SearchTerms,
		PreArchiveStatus: lessonplan.Status(d.PreArchiveStatus),
		PreTrashStatus:   lessonplan.Status(d.PreTrashStatus),
		CreatedAt:        d.CreatedAt.UTC(),
		UpdatedAt:        d.UpdatedAt.UTC(),
		PublishedAt:      utcPtr(d.PublishedAt),
		ArchivedAt:       utcPtr(d.ArchivedAt),
		TrashedAt:        utcPtr(d.TrashedAt),
		PurgeAfter:       utcPtr(d.PurgeAfter),
		ReviewComment:    d.ReviewComment,
		ReviewDueAt:      utcPtr(d.ReviewDueAt),
		ReviewedBy:       d.ReviewedBy,
		ReviewedAt:       d.ReviewedAt.UTC(),
		AwaitingReview:   d.AwaitingReview,
	}
	if a := d.Adaptation; a != nil {
		p.Adaptation = &lessonplan.AdaptationRef{SourcePlanID: a.SourcePlanID, Action: lessonplan.AIAction(a.Action)}
	}
	if q := d.Sequence; q != nil {
		p.Sequence = &lessonplan.SequenceRef{
			AnnualPlanID: q.AnnualPlanID, PeriodIndex: q.PeriodIndex, UnitIndex: q.UnitIndex,
			UnitTitle: q.UnitTitle, Position: q.Position, Total: q.Total,
		}
	}
	if w := d.WizardInput; w != nil {
		skills := make([]lessonplan.BNCCRef, 0, len(w.Skills))
		for _, s := range w.Skills {
			skills = append(skills, lessonplan.BNCCRef{Code: s.Code, Description: s.Description})
		}
		atts := make([]lessonplan.Attachment, 0, len(w.Attachments))
		for _, a := range w.Attachments {
			atts = append(atts, lessonplan.Attachment{Name: a.Name, URL: a.URL})
		}
		p.WizardInput = &lessonplan.WizardInput{
			Subject:            w.Subject,
			Grade:              w.Grade,
			SchoolStage:        lessonplan.SchoolStage(w.SchoolStage),
			Theme:              w.Theme,
			Skills:             skills,
			KnowledgeObjects:   w.KnowledgeObjects,
			LearningObjectives: w.LearningObjectives,
			DurationMinutes:    w.DurationMinutes,
			Methodology:        lessonplan.Methodology(w.Methodology),
			Language:           lessonplan.Language(w.Language),
			Attachments:        atts,
			WebSearch:          w.WebSearch,
			Kind:               lessonplan.Kind(w.Kind).OrLesson(),
			Base:               lessonplan.Base(w.Base),
			BookTitle:          w.BookTitle,
			BookSummary:        w.BookSummary,
			BookFileName:       w.BookFileName,
			PeriodKind:         lessonplan.PeriodKind(w.PeriodKind),
			PeriodNumber:       w.PeriodNumber,
			LessonsPerWeek:     w.LessonsPerWeek,
		}
		if p.WizardInput.Base == "" {
			p.WizardInput.Base = lessonplan.BaseScratch
		}
	}
	for _, s := range d.Shares {
		p.Shares = append(p.Shares, lessonplan.Share{
			ID: s.ID, Target: lessonplan.ShareTarget(s.Target), TargetID: s.TargetID,
			Access: lessonplan.ShareAccess(s.Access), SharedBy: s.SharedBy,
			CreatedAt: s.CreatedAt.UTC(),
		})
	}
	return p
}

func (d infoDoc) toDomain() lessonplan.Info {
	return lessonplan.Info{
		Title: d.Title, Subject: d.Subject, Grade: d.Grade,
		ClassIDs: d.ClassIDs, DurationMinutes: d.DurationMinutes,
	}
}

func (d contentDoc) toDomain() lessonplan.Content {
	c := lessonplan.Content{
		Objectives: d.Objectives, Syllabus: d.Syllabus, Methodology: d.Methodology,
		Resources: d.Resources, Assessment: d.Assessment,
		Homework: d.Homework, Notes: d.Notes,
	}
	for _, r := range d.Competencies {
		c.Competencies = append(c.Competencies, lessonplan.BNCCRef{Code: r.Code, Description: r.Description})
	}
	for _, r := range d.Skills {
		c.Skills = append(c.Skills, lessonplan.BNCCRef{Code: r.Code, Description: r.Description})
	}
	for _, s := range d.Stages {
		c.Stages = append(c.Stages, lessonplan.Stage{
			Name: s.Name, DurationMinutes: s.DurationMinutes, Description: s.Description,
			TeacherScript: s.TeacherScript, StudentAction: s.StudentAction, Skills: s.Skills,
		})
	}
	for _, a := range d.Activities {
		c.Activities = append(c.Activities, lessonplan.Activity{
			Title: a.Title, Description: a.Description, DurationMinutes: a.DurationMinutes,
		})
	}
	if ad := d.Annual; ad != nil {
		a := &lessonplan.Annual{PeriodKind: lessonplan.PeriodKind(ad.PeriodKind), PeriodNumber: ad.PeriodNumber, LessonsPerWeek: ad.LessonsPerWeek}
		for _, pd := range ad.Periods {
			p := lessonplan.AnnualPeriod{Name: pd.Name, Start: pd.Start, End: pd.End, Assessment: pd.Assessment}
			for _, ud := range pd.Units {
				u := lessonplan.AnnualUnit{Title: ud.Title, Contents: ud.Contents, Lessons: ud.Lessons, Methodology: ud.Methodology}
				for _, r := range ud.Skills {
					u.Skills = append(u.Skills, lessonplan.BNCCRef{Code: r.Code, Description: r.Description})
				}
				p.Units = append(p.Units, u)
			}
			a.Periods = append(a.Periods, p)
		}
		c.Annual = a
	}
	return c
}

func (d versionDoc) toDomain() *lessonplan.Version {
	return &lessonplan.Version{
		ID:       d.VersionID,
		PlanID:   d.PlanID,
		TenantID: d.TenantID,
		Number:   d.Number,
		Status:   lessonplan.Status(d.Status),
		Info:     d.Info.toDomain(),
		Content:  d.Content.toDomain(),
		Reason:   d.Reason,
		Author: lessonplan.Author{
			UserID: d.Author.UserID, Name: d.Author.Name,
			Role: lessonplan.Role(d.Author.Role),
		},
		CreatedAt: d.CreatedAt.UTC(),
	}
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

type sequenceDoc struct {
	AnnualPlanID string `bson:"annual_plan_id"`
	PeriodIndex  int    `bson:"period_index"`
	UnitIndex    int    `bson:"unit_index"`
	UnitTitle    string `bson:"unit_title,omitempty"`
	Position     int    `bson:"position"`
	Total        int    `bson:"total"`
}

type adaptationDoc struct {
	SourcePlanID string `bson:"source_plan_id"`
	Action       string `bson:"action"`
}
