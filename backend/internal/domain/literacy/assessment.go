package literacy

import (
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Resultado da correção (SPEC-023 Entregas H e I, PRD §14.3). Guarda a
// resposta original da IA (imutável) e a versão que o professor publica. A
// nota sai sempre da rubrica (RB-07), nunca da IA (PRD §16.4).

// ReviewStatus é o estado da revisão docente.
type ReviewStatus string

const (
	ReviewPending   ReviewStatus = "pending_review"
	ReviewPublished ReviewStatus = "published"
)

// Limiares de atenção (AV-08).
const LowConfidence = 0.6

// Evidence é um trecho literal do texto com o comentário.
type Evidence struct {
	Quote   string
	Comment string
}

// CriterionResult é o resultado de um critério.
type CriterionResult struct {
	Key        string
	Name       string
	LevelCode  string
	LevelLabel string
	// Points são os pontos do nível na rubrica (0 a 200 na matriz ENEM).
	Points        int
	Evidence      []Evidence
	Justification string
	Feedback      string
	Confidence    float64
	Insufficient  bool
}

// Evaluation é um conjunto de critérios e o feedback geral.
type Evaluation struct {
	Criteria        []CriterionResult
	Strengths       []string
	Difficulties    []string
	NextSteps       []string
	RewriteGuidance string
	OffTopic        bool
	OffGenre        bool
}

// ModelMetadata é a rastreabilidade da IA (RN-008).
type ModelMetadata struct {
	Provider   string
	Model      string
	PromptName string
	PromptHash string
	TraceID    string
}

// Revision é uma correção feita depois de publicar (RV-03): nunca sobrescreve
// em silêncio.
type Revision struct {
	At              time.Time
	By              string
	Reason          string
	ChangedCriteria []string
	ScoreBefore     float64
	ScoreAfter      float64
}

// AssessmentResult é a correção de uma versão.
type AssessmentResult struct {
	ID            string
	TenantID      string
	ActivityID    string
	SubmissionID  string
	VersionID     string
	VersionNumber int
	StudentID     string
	RubricID      string
	RubricVersion int
	AI            Evaluation // resposta original da IA, imutável
	Final         Evaluation // o que o professor publica
	Score         float64
	Mastery       string
	// EnemTotal é a pontuação estimada de 0 a 1.000 na matriz ENEM (EN-02);
	// nil nas outras rubricas.
	EnemTotal *int
	// NeedsAttention sobe a correção na fila (AV-08).
	NeedsAttention   bool
	AttentionReasons []string
	TeacherComment   string
	// Manual marca a correção feita pelo professor, sem IA (D-19). AI fica igual
	// a Final e ela não entra na concordância professor × IA.
	Manual       bool
	ReviewStatus ReviewStatus
	ReviewedBy   string
	PublishedAt  *time.Time
	Revisions    []Revision
	Model        ModelMetadata
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// InvalidEvaluation é a resposta da IA que não passou na validação (AV-05).
type InvalidEvaluation struct{ Reason string }

func (e *InvalidEvaluation) Error() string { return "correção inválida: " + e.Reason }

// normalizeQuote compara trechos sem ligar para espaços, aspas tipográficas
// e caixa, para não recusar citação boa por formatação.
func normalizeQuote(s string) string {
	r := strings.NewReplacer("“", `"`, "”", `"`, "‘", "'", "’", "'", "«", `"`, "»", `"`, "…", "...")
	s = r.Replace(strings.ToLower(s))
	var b strings.Builder
	space := false
	for _, c := range s {
		if unicode.IsSpace(c) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(c)
	}
	return b.String()
}

// QuoteInText diz se o trecho aparece literalmente no texto (AV-05c).
func QuoteInText(quote, text string) bool {
	q := strings.Trim(normalizeQuote(quote), ` "'.`)
	return q != "" && strings.Contains(normalizeQuote(text), q)
}

// BuildEvaluation valida a resposta da IA contra a rubrica e o texto
// avaliado (AV-05): todo critério respondido, sem critério a mais, nível que
// existe, confiança entre 0 e 1 e toda citação presente no texto.
func BuildEvaluation(r *Rubric, text string, in Evaluation) (Evaluation, error) {
	byKey := map[string]CriterionResult{}
	for _, c := range in.Criteria {
		if _, dup := byKey[c.Key]; dup {
			return Evaluation{}, &InvalidEvaluation{"critério repetido: " + c.Key}
		}
		if _, ok := r.Criterion(c.Key); !ok {
			return Evaluation{}, &InvalidEvaluation{"critério que não é da rubrica: " + c.Key}
		}
		byKey[c.Key] = c
	}
	out := in
	out.Criteria = make([]CriterionResult, 0, len(r.Criteria))
	for _, rc := range r.Criteria {
		c, ok := byKey[rc.Key]
		if !ok {
			return Evaluation{}, &InvalidEvaluation{"faltou o critério " + rc.Key}
		}
		idx := slices.IndexFunc(rc.Levels, func(l Level) bool { return l.Code == c.LevelCode })
		if idx < 0 {
			return Evaluation{}, &InvalidEvaluation{"nível inexistente no critério " + rc.Key}
		}
		if c.Confidence < 0 || c.Confidence > 1 {
			return Evaluation{}, &InvalidEvaluation{"confiança fora de 0 a 1 no critério " + rc.Key}
		}
		for _, e := range c.Evidence {
			if !QuoteInText(e.Quote, text) {
				return Evaluation{}, &InvalidEvaluation{"citação que não está no texto, critério " + rc.Key}
			}
		}
		c.Name, c.LevelLabel, c.Points = rc.Name, rc.Levels[idx].Label, rc.Levels[idx].Points
		out.Criteria = append(out.Criteria, c)
	}
	return out, nil
}

// chosenLevels é o nível de cada critério, para a nota.
func (e Evaluation) chosenLevels() map[string]string {
	m := make(map[string]string, len(e.Criteria))
	for _, c := range e.Criteria {
		m[c.Key] = c.LevelCode
	}
	return m
}

// NewAssessment monta o resultado a partir da avaliação validada.
func NewAssessment(id string, sub *Submission, v *Version, r *Rubric, ev Evaluation, meta ModelMetadata, now time.Time) (*AssessmentResult, error) {
	score, mastery, err := r.Score(ev.chosenLevels())
	if err != nil {
		return nil, err
	}
	a := &AssessmentResult{ID: id, TenantID: sub.TenantID, ActivityID: sub.ActivityID, SubmissionID: sub.ID, VersionID: v.ID,
		VersionNumber: v.Number, StudentID: sub.StudentID, RubricID: r.RubricID, RubricVersion: r.Version, AI: ev, Final: cloneEvaluation(ev),
		Score: score, Mastery: mastery, ReviewStatus: ReviewPending, Model: meta, CreatedAt: now, UpdatedAt: now}
	if err := a.computeEnem(r); err != nil {
		return nil, err
	}
	a.flagAttention(sub)
	return a, nil
}

// NewManualAssessment é a correção feita pelo professor sem IA (D-19): mesma
// rubrica versionada, mesma nota calculada aqui, sem evidências obrigatórias.
func NewManualAssessment(id string, sub *Submission, v *Version, r *Rubric, ev Evaluation, teacherID string, now time.Time) (*AssessmentResult, error) {
	a, err := NewAssessment(id, sub, v, r, ev, ModelMetadata{Provider: "professor", Model: "manual", TraceID: teacherID}, now)
	if err != nil {
		return nil, err
	}
	a.Manual = true
	a.NeedsAttention, a.AttentionReasons = false, nil
	return a, nil
}

// ReplaceManually troca a correção ainda não publicada pela que o professor
// preencheu sem usar a sugestão da IA (D-19). A resposta original da IA (AI)
// fica guardada para a rastreabilidade (RN-008); a final passa a ser a dele.
func (a *AssessmentResult) ReplaceManually(r *Rubric, ev Evaluation, now time.Time) error {
	if a.ReviewStatus == ReviewPublished {
		return lessonplan.Conflict("a correção já foi publicada: use a revisão com motivo")
	}
	if r.RubricID != a.RubricID || r.Version != a.RubricVersion {
		return lessonplan.Internal("rubrica diferente da usada na correção", nil)
	}
	score, mastery, err := r.Score(ev.chosenLevels())
	if err != nil {
		return err
	}
	a.Final, a.Score, a.Mastery, a.Manual = cloneEvaluation(ev), score, mastery, true
	a.NeedsAttention, a.AttentionReasons, a.UpdatedAt = false, nil, now
	return a.computeEnem(r)
}

func (a *AssessmentResult) computeEnem(r *Rubric) error {
	if !r.IsENEM() {
		a.EnemTotal = nil
		return nil
	}
	t, err := r.EnemTotal(a.Final.chosenLevels())
	if err != nil {
		return err
	}
	a.EnemTotal = &t
	return nil
}

func (a *AssessmentResult) flagAttention(sub *Submission) {
	var reasons []string
	for _, c := range a.AI.Criteria {
		if c.Insufficient {
			reasons = append(reasons, "informação insuficiente em "+c.Name)
		} else if c.Confidence < LowConfidence {
			reasons = append(reasons, "baixa confiança em "+c.Name)
		}
	}
	if a.AI.OffTopic {
		reasons = append(reasons, "pode ter fugido do tema")
	}
	if a.AI.OffGenre {
		reasons = append(reasons, "pode não seguir o gênero pedido")
	}
	if sub != nil && sub.NeedsReview {
		reasons = append(reasons, "transcrição muito editada na validação")
	}
	a.AttentionReasons = reasons
	a.NeedsAttention = len(reasons) > 0
}

func cloneEvaluation(e Evaluation) Evaluation {
	out := e
	out.Criteria = make([]CriterionResult, len(e.Criteria))
	for i, c := range e.Criteria {
		c.Evidence = append([]Evidence(nil), c.Evidence...)
		out.Criteria[i] = c
	}
	out.Strengths = append([]string(nil), e.Strengths...)
	out.Difficulties = append([]string(nil), e.Difficulties...)
	out.NextSteps = append([]string(nil), e.NextSteps...)
	return out
}

// CriterionEdit é a mudança do professor num critério (RV-03).
type CriterionEdit struct {
	Key           string
	LevelCode     string
	Feedback      *string
	Justification *string
	// KeepEvidence lista os índices das evidências que ficam (nil = todas).
	KeepEvidence []int
}

// ReviewInput é a revisão do professor.
type ReviewInput struct {
	Criteria        []CriterionEdit
	Strengths       []string
	Difficulties    []string
	NextSteps       []string
	RewriteGuidance *string
	TeacherComment  *string
}

func (a *AssessmentResult) applyEdits(r *Rubric, in ReviewInput) error {
	if r.RubricID != a.RubricID || r.Version != a.RubricVersion {
		return lessonplan.Internal("rubrica diferente da usada na correção", nil)
	}
	for _, e := range in.Criteria {
		i := slices.IndexFunc(a.Final.Criteria, func(c CriterionResult) bool { return c.Key == e.Key })
		rc, ok := r.Criterion(e.Key)
		if i < 0 || !ok {
			return lessonplan.Invalid("critério inexistente", lessonplan.FieldError{Field: e.Key, Reason: "unknown"})
		}
		c := &a.Final.Criteria[i]
		if e.LevelCode != "" {
			li := slices.IndexFunc(rc.Levels, func(l Level) bool { return l.Code == e.LevelCode })
			if li < 0 {
				return lessonplan.Invalid("nível inexistente", lessonplan.FieldError{Field: e.Key, Reason: "invalid_level"})
			}
			c.LevelCode, c.LevelLabel, c.Points = e.LevelCode, rc.Levels[li].Label, rc.Levels[li].Points
		}
		if e.Feedback != nil {
			c.Feedback = strings.TrimSpace(*e.Feedback)
		}
		if e.Justification != nil {
			c.Justification = strings.TrimSpace(*e.Justification)
		}
		if e.KeepEvidence != nil {
			kept := []Evidence{}
			for _, k := range e.KeepEvidence {
				if k >= 0 && k < len(c.Evidence) {
					kept = append(kept, c.Evidence[k])
				}
			}
			c.Evidence = kept
		}
	}
	if in.Strengths != nil {
		a.Final.Strengths = in.Strengths
	}
	if in.Difficulties != nil {
		a.Final.Difficulties = in.Difficulties
	}
	if in.NextSteps != nil {
		a.Final.NextSteps = in.NextSteps
	}
	if in.RewriteGuidance != nil {
		a.Final.RewriteGuidance = strings.TrimSpace(*in.RewriteGuidance)
	}
	if in.TeacherComment != nil {
		a.TeacherComment = strings.TrimSpace(*in.TeacherComment)
	}
	score, mastery, err := r.Score(a.Final.chosenLevels())
	if err != nil {
		return err
	}
	a.Score, a.Mastery = score, mastery
	return a.computeEnem(r)
}

// Review aplica a revisão antes de publicar (RV-03). A nota é recalculada.
func (a *AssessmentResult) Review(r *Rubric, in ReviewInput, by string, now time.Time) error {
	if a.ReviewStatus == ReviewPublished {
		return lessonplan.Conflict("correção já publicada: use a revisão com motivo")
	}
	if err := a.applyEdits(r, in); err != nil {
		return err
	}
	a.ReviewedBy, a.UpdatedAt = by, now
	return nil
}

// Publish libera a correção ao aluno (RN-010). Final.
func (a *AssessmentResult) Publish(by string, now time.Time) error {
	if a.ReviewStatus == ReviewPublished {
		return lessonplan.Conflict("correção já publicada")
	}
	a.ReviewStatus, a.ReviewedBy, a.PublishedAt, a.UpdatedAt = ReviewPublished, by, &now, now
	return nil
}

// Revise corrige uma correção publicada, com motivo e registro (RV-03).
func (a *AssessmentResult) Revise(r *Rubric, in ReviewInput, reason, by string, now time.Time) error {
	if a.ReviewStatus != ReviewPublished {
		return lessonplan.Conflict("só correção publicada recebe revisão com motivo")
	}
	if strings.TrimSpace(reason) == "" {
		return lessonplan.Invalid("diga o motivo da revisão", lessonplan.FieldError{Field: "reason", Reason: "required"})
	}
	before := a.Score
	prev := a.Final.chosenLevels()
	if err := a.applyEdits(r, in); err != nil {
		return err
	}
	var changed []string
	for k, v := range a.Final.chosenLevels() {
		if prev[k] != v {
			changed = append(changed, k)
		}
	}
	slices.Sort(changed)
	a.Revisions = append(a.Revisions, Revision{At: now, By: by, Reason: strings.TrimSpace(reason), ChangedCriteria: changed, ScoreBefore: before, ScoreAfter: a.Score})
	a.UpdatedAt = now
	return nil
}

// ChangedFromAI lista os critérios em que o nível publicado difere do
// sugerido pela IA (auditoria e concordância, RV-04, OB-03).
func (a *AssessmentResult) ChangedFromAI() []string {
	ai := a.AI.chosenLevels()
	var out []string
	for _, c := range a.Final.Criteria {
		if ai[c.Key] != c.LevelCode {
			out = append(out, c.Key)
		}
	}
	return out
}

// AgreementStats é a concordância entre o nível sugerido pela IA e o publicado
// pelo professor, por critério (OB-03). Publicar sem mexer conta como
// concordância: a taxa é um teto, não prova de revisão.
type AgreementStats struct {
	Results     int
	Revised     int // correções em que o professor mudou ao menos um critério
	Criteria    int
	Agreed      int
	Rate        float64 // Agreed / Criteria (0 quando não há dados)
	ByCriterion map[string]CriterionAgreement
}

// CriterionAgreement é a concordância de um critério.
type CriterionAgreement struct {
	Name   string
	Total  int
	Agreed int
}

// Agreement calcula a concordância sobre as correções publicadas.
func Agreement(results []*AssessmentResult) AgreementStats {
	st := AgreementStats{ByCriterion: map[string]CriterionAgreement{}}
	for _, r := range results {
		if r == nil || r.ReviewStatus != ReviewPublished || r.Manual {
			continue
		}
		st.Results++
		changed := map[string]bool{}
		for _, k := range r.ChangedFromAI() {
			changed[k] = true
		}
		if len(changed) > 0 {
			st.Revised++
		}
		for _, c := range r.Final.Criteria {
			ca := st.ByCriterion[c.Key]
			ca.Name = c.Name
			ca.Total++
			st.Criteria++
			if !changed[c.Key] {
				ca.Agreed++
				st.Agreed++
			}
			st.ByCriterion[c.Key] = ca
		}
	}
	if st.Criteria > 0 {
		st.Rate = float64(st.Agreed) / float64(st.Criteria)
	}
	return st
}
