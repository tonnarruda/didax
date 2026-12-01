package httpapi

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Tipos de transporte. Existem separados do domínio para que a forma do JSON
// público possa evoluir sem arrastar o domínio — e para que renomear um campo
// interno não quebre o app do professor.

// ------------------------------------------------------------------ entrada --

type infoRequest struct {
	Title           *string   `json:"title"`
	Subject         *string   `json:"subject"`
	Grade           *string   `json:"grade"`
	ClassIDs        *[]string `json:"class_ids"`
	DurationMinutes *int      `json:"duration_minutes"`
}

type refRequest struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type stageRequest struct {
	Name            string   `json:"name"`
	DurationMinutes int      `json:"duration_minutes"`
	Description     string   `json:"description"`
	TeacherScript   string   `json:"teacher_script"`
	StudentAction   string   `json:"student_action"`
	Skills          []string `json:"skills"`
}

type activityRequest struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"duration_minutes"`
}

type contentRequest struct {
	Objectives   *[]string          `json:"objectives"`
	Competencies *[]refRequest      `json:"competencies"`
	Skills       *[]refRequest      `json:"skills"`
	Syllabus     *string            `json:"syllabus"`
	Methodology  *string            `json:"methodology"`
	Stages       *[]stageRequest    `json:"stages"`
	Resources    *[]string          `json:"resources"`
	Assessment   *[]string          `json:"assessment"`
	Activities   *[]activityRequest `json:"activities"`
	Homework     *string            `json:"homework"`
	Notes        *string            `json:"notes"`
	Annual       *annualDTO         `json:"annual"` // só plano anual (FR-41)
}

type createRequest struct {
	Info    infoRequest     `json:"info"`
	Content *contentRequest `json:"content"`
}

// toInput monta o payload de criação. Campos ausentes ficam com o zero value,
// que é o comportamento de FR-01: o plano pode nascer quase vazio.
func (r createRequest) toInput() plans.CreateInput {
	in := plans.CreateInput{Info: lessonplan.Info{}}
	applyInfo(&in.Info, r.Info)
	if r.Content != nil {
		applyContent(&in.Content, *r.Content)
	}
	return in
}

type updateRequest struct {
	ExpectedVersion int             `json:"expected_version"`
	Info            *infoRequest    `json:"info"`
	Content         *contentRequest `json:"content"`
	Year            *int            `json:"year"`
}

func (r updateRequest) toInput() plans.UpdateInput {
	patch := lessonplan.Patch{Year: r.Year}
	if r.Info != nil {
		patch.Info = &lessonplan.InfoPatch{
			Title:           r.Info.Title,
			Subject:         r.Info.Subject,
			Grade:           r.Info.Grade,
			ClassIDs:        r.Info.ClassIDs,
			DurationMinutes: r.Info.DurationMinutes,
		}
	}
	if r.Content != nil {
		patch.Content = toContentPatch(*r.Content)
	}
	return plans.UpdateInput{ExpectedVersion: r.ExpectedVersion, Patch: patch}
}

type generateRequest struct {
	Subject            string              `json:"subject"`
	Grade              string              `json:"grade"`
	SchoolStage        string              `json:"school_stage"`
	Theme              string              `json:"theme"`
	Skills             []refRequest        `json:"skills"`
	KnowledgeObjects   string              `json:"knowledge_objects"`
	LearningObjectives string              `json:"learning_objectives"`
	DurationMinutes    int                 `json:"duration_minutes"`
	Methodology        string              `json:"methodology"`
	Language           string              `json:"language"`
	Attachments        []attachmentRequest `json:"attachments"`
	WebSearch          bool                `json:"web_search"`
	ClassIDs           []string            `json:"class_ids"`
	// FR-38/FR-45. O PDF do livro não vem no JSON: vem na parte "book_file"
	// do multipart (ver generate).
	Kind           string `json:"kind"`
	Base           string `json:"base"`
	BookTitle      string `json:"book_title"`
	BookSummary    string `json:"book_summary"`
	PeriodKind     string `json:"period_kind"`
	PeriodNumber   int    `json:"period_number"`
	LessonsPerWeek int    `json:"lessons_per_week"`
}

type attachmentRequest struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

func (r generateRequest) toWizard() lessonplan.WizardInput {
	atts := make([]lessonplan.Attachment, 0, len(r.Attachments))
	for _, a := range r.Attachments {
		atts = append(atts, lessonplan.Attachment{Name: a.Name, URL: a.URL})
	}
	return lessonplan.WizardInput{
		Subject:            r.Subject,
		Grade:              r.Grade,
		SchoolStage:        lessonplan.SchoolStage(r.SchoolStage),
		Theme:              r.Theme,
		Skills:             toRefs(r.Skills),
		KnowledgeObjects:   r.KnowledgeObjects,
		LearningObjectives: r.LearningObjectives,
		DurationMinutes:    r.DurationMinutes,
		Methodology:        lessonplan.Methodology(r.Methodology),
		Language:           lessonplan.Language(r.Language),
		Attachments:        atts,
		WebSearch:          r.WebSearch,
		ClassIDs:           r.ClassIDs,
		Kind:               lessonplan.Kind(r.Kind),
		Base:               lessonplan.Base(r.Base),
		BookTitle:          r.BookTitle,
		BookSummary:        r.BookSummary,
		PeriodKind:         lessonplan.PeriodKind(r.PeriodKind),
		PeriodNumber:       r.PeriodNumber,
		LessonsPerWeek:     r.LessonsPerWeek,
	}
}

type shareRequest struct {
	Target   string `json:"target"`
	TargetID string `json:"target_id"`
	Access   string `json:"access"`
}

func (r shareRequest) toInput() plans.ShareInput {
	return plans.ShareInput{
		Target:   lessonplan.ShareTarget(r.Target),
		TargetID: r.TargetID,
		Access:   lessonplan.ShareAccess(r.Access),
	}
}

type aiRequest struct {
	ExpectedVersion int    `json:"expected_version"`
	Section         string `json:"section"`
	Instruction     string `json:"instruction"`
}

// ---------------------------------------------------- conversão de entrada ---

func applyInfo(dst *lessonplan.Info, src infoRequest) {
	if src.Title != nil {
		dst.Title = *src.Title
	}
	if src.Subject != nil {
		dst.Subject = *src.Subject
	}
	if src.Grade != nil {
		dst.Grade = *src.Grade
	}
	if src.ClassIDs != nil {
		dst.ClassIDs = *src.ClassIDs
	}
	if src.DurationMinutes != nil {
		dst.DurationMinutes = *src.DurationMinutes
	}
}

func applyContent(dst *lessonplan.Content, src contentRequest) {
	if src.Objectives != nil {
		dst.Objectives = *src.Objectives
	}
	if src.Competencies != nil {
		dst.Competencies = toRefs(*src.Competencies)
	}
	if src.Skills != nil {
		dst.Skills = toRefs(*src.Skills)
	}
	if src.Syllabus != nil {
		dst.Syllabus = *src.Syllabus
	}
	if src.Methodology != nil {
		dst.Methodology = *src.Methodology
	}
	if src.Stages != nil {
		dst.Stages = toStages(*src.Stages)
	}
	if src.Resources != nil {
		dst.Resources = *src.Resources
	}
	if src.Assessment != nil {
		dst.Assessment = *src.Assessment
	}
	if src.Activities != nil {
		dst.Activities = toActivities(*src.Activities)
	}
	if src.Homework != nil {
		dst.Homework = *src.Homework
	}
	if src.Notes != nil {
		dst.Notes = *src.Notes
	}
	if src.Annual != nil {
		dst.Annual = src.Annual.toDomain()
	}
}

func toContentPatch(src contentRequest) *lessonplan.ContentPatch {
	p := &lessonplan.ContentPatch{
		Objectives:  src.Objectives,
		Syllabus:    src.Syllabus,
		Methodology: src.Methodology,
		Resources:   src.Resources,
		Assessment:  src.Assessment,
		Homework:    src.Homework,
		Notes:       src.Notes,
	}
	if src.Competencies != nil {
		refs := toRefs(*src.Competencies)
		p.Competencies = &refs
	}
	if src.Skills != nil {
		refs := toRefs(*src.Skills)
		p.Skills = &refs
	}
	if src.Stages != nil {
		stages := toStages(*src.Stages)
		p.Stages = &stages
	}
	if src.Activities != nil {
		acts := toActivities(*src.Activities)
		p.Activities = &acts
	}
	if src.Annual != nil {
		p.Annual = src.Annual.toDomain()
	}
	return p
}

func toRefs(in []refRequest) []lessonplan.BNCCRef {
	out := make([]lessonplan.BNCCRef, 0, len(in))
	for _, r := range in {
		out = append(out, lessonplan.BNCCRef{Code: r.Code, Description: r.Description})
	}
	return out
}

func toStages(in []stageRequest) []lessonplan.Stage {
	out := make([]lessonplan.Stage, 0, len(in))
	for _, s := range in {
		out = append(out, lessonplan.Stage{
			Name: s.Name, DurationMinutes: s.DurationMinutes, Description: s.Description,
			TeacherScript: s.TeacherScript, StudentAction: s.StudentAction, Skills: s.Skills,
		})
	}
	return out
}

func toActivities(in []activityRequest) []lessonplan.Activity {
	out := make([]lessonplan.Activity, 0, len(in))
	for _, a := range in {
		out = append(out, lessonplan.Activity{
			Title: a.Title, Description: a.Description, DurationMinutes: a.DurationMinutes,
		})
	}
	return out
}

// ------------------------------------------------------------------- saída ---

type infoResponse struct {
	Title           string   `json:"title"`
	Subject         string   `json:"subject"`
	Grade           string   `json:"grade"`
	ClassIDs        []string `json:"class_ids"`
	DurationMinutes int      `json:"duration_minutes"`
}

type refResponse struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type stageResponse struct {
	Name            string   `json:"name"`
	DurationMinutes int      `json:"duration_minutes"`
	Description     string   `json:"description"`
	TeacherScript   string   `json:"teacher_script"`
	StudentAction   string   `json:"student_action"`
	Skills          []string `json:"skills"`
}

type activityResponse struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"duration_minutes"`
}

type contentResponse struct {
	Objectives   []string           `json:"objectives"`
	Competencies []refResponse      `json:"competencies"`
	Skills       []refResponse      `json:"skills"`
	Syllabus     string             `json:"syllabus"`
	Methodology  string             `json:"methodology"`
	Stages       []stageResponse    `json:"stages"`
	Resources    []string           `json:"resources"`
	Assessment   []string           `json:"assessment"`
	Activities   []activityResponse `json:"activities"`
	Homework     string             `json:"homework"`
	Notes        string             `json:"notes"`
	Annual       *annualDTO         `json:"annual,omitempty"`
}

type wizardResponse struct {
	Subject            string               `json:"subject"`
	Grade              string               `json:"grade"`
	SchoolStage        string               `json:"school_stage,omitempty"`
	Theme              string               `json:"theme"`
	Skills             []refResponse        `json:"skills"`
	KnowledgeObjects   string               `json:"knowledge_objects,omitempty"`
	LearningObjectives string               `json:"learning_objectives,omitempty"`
	DurationMinutes    int                  `json:"duration_minutes"`
	Methodology        string               `json:"methodology,omitempty"`
	Language           string               `json:"language"`
	Attachments        []attachmentResponse `json:"attachments"`
	WebSearch          bool                 `json:"web_search"`
	Kind               string               `json:"kind"`
	Base               string               `json:"base"`
	BookTitle          string               `json:"book_title,omitempty"`
	BookSummary        string               `json:"book_summary,omitempty"`
	BookFileName       string               `json:"book_file_name,omitempty"`
	PeriodKind         string               `json:"period_kind,omitempty"`
	PeriodNumber       int                  `json:"period_number,omitempty"`
	LessonsPerWeek     int                  `json:"lessons_per_week,omitempty"`
}

type attachmentResponse struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

type shareResponse struct {
	ID        string    `json:"id"`
	Target    string    `json:"target"`
	TargetID  string    `json:"target_id"`
	Access    string    `json:"access"`
	SharedBy  string    `json:"shared_by"`
	CreatedAt time.Time `json:"created_at"`
}

type planResponse struct {
	ID           string `json:"id"`
	OwnerID      string `json:"owner_id"`
	Status       string `json:"status"`
	Origin       string `json:"origin"`
	SourcePlanID string `json:"source_plan_id,omitempty"`
	Version      int    `json:"version"`
	Favorite     bool   `json:"favorite"`
	Year         int    `json:"year"`
	Kind         string `json:"kind"`

	Info    infoResponse    `json:"info"`
	Content contentResponse `json:"content"`

	WizardInput *wizardResponse   `json:"wizard_input,omitempty"`
	Sequence    *sequenceResponse `json:"sequence,omitempty"`
	// Adaptation: versão adaptada de outro plano (P3.3).
	Adaptation *adaptationResponse `json:"adaptation,omitempty"`
	// BNCCRemoved: códigos que a IA citou e não existem na BNCC (P2.5).
	BNCCRemoved []string        `json:"bncc_removed,omitempty"`
	Shares      []shareResponse `json:"shares"`

	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	ArchivedAt  *time.Time `json:"archived_at,omitempty"`
	TrashedAt   *time.Time `json:"trashed_at,omitempty"`
	PurgeAfter  *time.Time `json:"purge_after,omitempty"`

	ReviewComment  string     `json:"review_comment,omitempty"`
	ReviewDueAt    *time.Time `json:"review_due_at,omitempty"`
	ReviewedBy     string     `json:"reviewed_by,omitempty"`
	ReviewedAt     *time.Time `json:"reviewed_at,omitempty"`
	AwaitingReview bool       `json:"awaiting_review"`
}

func newPlanResponse(p *lessonplan.Plan) planResponse {
	out := planResponse{
		ID:           p.ID,
		OwnerID:      p.OwnerID,
		Status:       string(p.Status),
		Origin:       string(p.Origin),
		SourcePlanID: p.SourcePlanID,
		Version:      p.Version,
		Favorite:     p.Favorite,
		Year:         p.Year,
		Kind:         string(p.Kind.OrLesson()),
		Info: infoResponse{
			Title:           p.Info.Title,
			Subject:         p.Info.Subject,
			Grade:           p.Info.Grade,
			ClassIDs:        nonNil(p.Info.ClassIDs),
			DurationMinutes: p.Info.DurationMinutes,
		},
		Content:        newContentResponse(p.Content),
		Shares:         newShareResponses(p.Shares),
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
		PublishedAt:    p.PublishedAt,
		ArchivedAt:     p.ArchivedAt,
		TrashedAt:      p.TrashedAt,
		PurgeAfter:     p.PurgeAfter,
		ReviewComment:  p.ReviewComment,
		ReviewDueAt:    p.ReviewDueAt,
		ReviewedBy:     p.ReviewedBy,
		AwaitingReview: p.AwaitingReview,
	}
	if !p.ReviewedAt.IsZero() {
		t := p.ReviewedAt
		out.ReviewedAt = &t
	}
	out.BNCCRemoved = p.BNCCRemoved
	if a := p.Adaptation; a != nil {
		out.Adaptation = &adaptationResponse{SourcePlanID: a.SourcePlanID, Action: string(a.Action), Label: lessonplan.AdaptationLabel(a.Action)}
	}
	if q := p.Sequence; q != nil {
		out.Sequence = &sequenceResponse{
			AnnualPlanID: q.AnnualPlanID, PeriodIndex: q.PeriodIndex, UnitIndex: q.UnitIndex,
			UnitTitle: q.UnitTitle, Position: q.Position, Total: q.Total,
		}
	}
	if w := p.WizardInput; w != nil {
		skills := make([]refResponse, 0, len(w.Skills))
		for _, s := range w.Skills {
			skills = append(skills, refResponse{Code: s.Code, Description: s.Description})
		}
		atts := make([]attachmentResponse, 0, len(w.Attachments))
		for _, a := range w.Attachments {
			atts = append(atts, attachmentResponse{Name: a.Name, URL: a.URL})
		}
		out.WizardInput = &wizardResponse{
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
			Kind:               string(w.Kind.OrLesson()),
			Base:               string(w.Base),
			BookTitle:          w.BookTitle,
			BookSummary:        w.BookSummary,
			BookFileName:       w.BookFileName,
			PeriodKind:         string(w.PeriodKind),
			PeriodNumber:       w.PeriodNumber,
			LessonsPerWeek:     w.LessonsPerWeek,
		}
		if out.WizardInput.Base == "" {
			out.WizardInput.Base = string(lessonplan.BaseScratch)
		}
	}
	return out
}

func newContentResponse(c lessonplan.Content) contentResponse {
	out := contentResponse{
		Objectives:   nonNil(c.Objectives),
		Competencies: make([]refResponse, 0, len(c.Competencies)),
		Skills:       make([]refResponse, 0, len(c.Skills)),
		Syllabus:     c.Syllabus,
		Methodology:  c.Methodology,
		Stages:       make([]stageResponse, 0, len(c.Stages)),
		Resources:    nonNil(c.Resources),
		Assessment:   nonNil(c.Assessment),
		Activities:   make([]activityResponse, 0, len(c.Activities)),
		Homework:     c.Homework,
		Notes:        c.Notes,
	}
	for _, r := range c.Competencies {
		out.Competencies = append(out.Competencies, refResponse{Code: r.Code, Description: r.Description})
	}
	for _, r := range c.Skills {
		out.Skills = append(out.Skills, refResponse{Code: r.Code, Description: r.Description})
	}
	for _, s := range c.Stages {
		out.Stages = append(out.Stages, stageResponse{
			Name: s.Name, DurationMinutes: s.DurationMinutes, Description: s.Description,
			TeacherScript: s.TeacherScript, StudentAction: s.StudentAction, Skills: nonNil(s.Skills),
		})
	}
	for _, a := range c.Activities {
		out.Activities = append(out.Activities, activityResponse{
			Title: a.Title, Description: a.Description, DurationMinutes: a.DurationMinutes,
		})
	}
	out.Annual = newAnnualDTO(c.Annual)
	return out
}

func newShareResponses(in []lessonplan.Share) []shareResponse {
	out := make([]shareResponse, 0, len(in))
	for _, s := range in {
		out = append(out, shareResponse{
			ID: s.ID, Target: string(s.Target), TargetID: s.TargetID,
			Access: string(s.Access), SharedBy: s.SharedBy, CreatedAt: s.CreatedAt,
		})
	}
	return out
}

// nonNil troca nil por lista vazia: o cliente recebe [] em vez de null, o que
// evita um `if` em cada consumidor do JSON.
func nonNil(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

type listResponse struct {
	Items      []planResponse `json:"items"`
	Total      int64          `json:"total"`
	NextCursor string         `json:"next_cursor,omitempty"`
}

type versionSummary struct {
	Number    int            `json:"number"`
	Status    string         `json:"status"`
	Reason    string         `json:"reason"`
	Author    authorResponse `json:"author"`
	CreatedAt time.Time      `json:"created_at"`
}

type authorResponse struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Role   string `json:"role"`
}

type versionResponse struct {
	Number    int             `json:"number"`
	Status    string          `json:"status"`
	Reason    string          `json:"reason"`
	Author    authorResponse  `json:"author"`
	Info      infoResponse    `json:"info"`
	Content   contentResponse `json:"content"`
	CreatedAt time.Time       `json:"created_at"`
}

func newAuthorResponse(a lessonplan.Author) authorResponse {
	return authorResponse{UserID: a.UserID, Name: a.Name, Role: string(a.Role)}
}

func newVersionSummary(v *lessonplan.Version) versionSummary {
	return versionSummary{
		Number: v.Number, Status: string(v.Status), Reason: v.Reason,
		Author: newAuthorResponse(v.Author), CreatedAt: v.CreatedAt,
	}
}

func newVersionResponse(v *lessonplan.Version) versionResponse {
	return versionResponse{
		Number: v.Number, Status: string(v.Status), Reason: v.Reason,
		Author: newAuthorResponse(v.Author),
		Info: infoResponse{
			Title: v.Info.Title, Subject: v.Info.Subject, Grade: v.Info.Grade,
			ClassIDs: nonNil(v.Info.ClassIDs), DurationMinutes: v.Info.DurationMinutes,
		},
		Content:   newContentResponse(v.Content),
		CreatedAt: v.CreatedAt,
	}
}

type changeResponse struct {
	Field  string `json:"field"`
	Before any    `json:"before"`
	After  any    `json:"after"`
}

type diffResponse struct {
	From    int              `json:"from"`
	To      int              `json:"to"`
	Changes []changeResponse `json:"changes"`
}

func newDiffResponse(d plans.VersionDiff) diffResponse {
	out := diffResponse{From: d.From, To: d.To, Changes: make([]changeResponse, 0, len(d.Changes))}
	for _, c := range d.Changes {
		out.Changes = append(out.Changes, changeResponse{Field: c.Field, Before: c.Before, After: c.After})
	}
	return out
}

type onboardingResponse struct {
	FirstAccess    bool  `json:"first_access"`
	OwnedPlanCount int64 `json:"owned_plan_count"`
}

type handoffSeedResponse struct {
	SourcePlanID    string        `json:"source_plan_id"`
	Title           string        `json:"title"`
	Subject         string        `json:"subject"`
	Grade           string        `json:"grade"`
	DurationMinutes int           `json:"duration_minutes"`
	Objectives      []string      `json:"objectives"`
	Competencies    []refResponse `json:"competencies"`
	Skills          []refResponse `json:"skills"`
	Outline         []string      `json:"outline"`
	Syllabus        string        `json:"syllabus"`
}

type handoffResponse struct {
	Module string              `json:"module"`
	Seed   handoffSeedResponse `json:"seed"`
}

type aiHandoffBody struct {
	Handoff handoffResponse `json:"handoff"`
}

type aiPlanBody struct {
	Plan    planResponse `json:"plan"`
	Summary string       `json:"summary"`
}

func newHandoffResponse(h *lessonplan.Handoff) handoffResponse {
	comps := make([]refResponse, 0, len(h.Seed.Competencies))
	for _, r := range h.Seed.Competencies {
		comps = append(comps, refResponse{Code: r.Code, Description: r.Description})
	}
	skills := make([]refResponse, 0, len(h.Seed.Skills))
	for _, r := range h.Seed.Skills {
		skills = append(skills, refResponse{Code: r.Code, Description: r.Description})
	}
	return handoffResponse{
		Module: h.Module,
		Seed: handoffSeedResponse{
			SourcePlanID:    h.Seed.SourcePlanID,
			Title:           h.Seed.Title,
			Subject:         h.Seed.Subject,
			Grade:           h.Seed.Grade,
			DurationMinutes: h.Seed.DurationMinutes,
			Objectives:      nonNil(h.Seed.Objectives),
			Competencies:    comps,
			Skills:          skills,
			Outline:         nonNil(h.Seed.Outline),
			Syllabus:        h.Seed.Syllabus,
		},
	}
}

type sequenceResponse struct {
	AnnualPlanID string `json:"annual_plan_id"`
	PeriodIndex  int    `json:"period_index"`
	UnitIndex    int    `json:"unit_index"`
	UnitTitle    string `json:"unit_title,omitempty"`
	Position     int    `json:"position"`
	Total        int    `json:"total"`
}

type adaptationResponse struct {
	SourcePlanID string `json:"source_plan_id"`
	Action       string `json:"action"`
	Label        string `json:"label"`
}
