package lessonplan

import (
	"github.com/tonnarruda/didax/backend/internal/domain/aiquality"
	"strings"
	"time"
)

// Share é um compartilhamento concedido sobre o plano — FR-27.
type Share struct {
	ID        string
	Target    ShareTarget
	TargetID  string
	Access    ShareAccess
	SharedBy  string
	CreatedAt time.Time
}

// Plan é o agregado raiz do módulo.
type Plan struct {
	ID           string
	TenantID     string
	OwnerID      string
	Status       Status
	Origin       Origin
	SourcePlanID string

	// Version é o número do último snapshot gravado (FR-14). Só avança quando
	// há snapshot, portanto o histórico não tem lacunas: existem exatamente as
	// versões 1..Version. É o número que o cliente vê e envia como
	// expected_version.
	Version int

	// Revision avança a cada escrita persistida, inclusive as que não geram
	// snapshot (favoritar, publicar, arquivar). É o token do lock otimista, e
	// existe separado de Version justamente para que favoritar um plano não
	// abra uma lacuna na numeração do histórico.
	Revision int

	Favorite bool
	Year     int

	// Kind é aula (padrão) ou anual (FR-38). Não muda depois da criação.
	Kind Kind

	Info    Info
	Content Content

	// WizardInput é preservado quando o plano nasceu de IA (FR-04), para que a
	// geração possa ser reproduzida ou auditada.
	WizardInput *WizardInput

	// BNCCRemoved são os códigos que a IA citou e não existem no catálogo
	// (P2.5). Só informa a resposta da operação; não é gravado.
	BNCCRemoved []string

	// Adaptation liga a versão adaptada ao plano original (P3.3). Nil no
	// original e nos planos comuns.
	Adaptation *AdaptationRef

	// AITrack acompanha o plano gerado pela IA (F2-10): impressões das
	// unidades geradas e, na primeira publicação, quantas mudaram. Nil no
	// plano manual, na cópia e no gerado antes desse acompanhamento.
	AITrack *aiquality.Track

	// Sequence liga a aula à unidade do plano anual de onde ela saiu (P1.2).
	// Nil para planos criados avulsos. Não passa para cópias (Duplicate).
	Sequence *SequenceRef

	Shares      []Share
	SearchTerms []string

	// PreArchiveStatus e PreTrashStatus guardam o estado de origem para que
	// desarquivar e restaurar devolvam ao estado anterior (ST-03, ST-04).
	PreArchiveStatus Status
	PreTrashStatus   Status

	CreatedAt   time.Time
	UpdatedAt   time.Time
	PublishedAt *time.Time
	ArchivedAt  *time.Time
	TrashedAt   *time.Time
	PurgeAfter  *time.Time

	// Revisão pedagógica do coordenador (fila de aprovação e devolutiva).
	ReviewComment  string
	ReviewDueAt    *time.Time
	ReviewedBy     string
	ReviewedAt     time.Time
	AwaitingReview bool
}

// Snapshot é o par informações + conteúdo, unidade de versionamento (FR-14).
type Snapshot struct {
	Info    Info
	Content Content
}

// NewPlan cria um plano em rascunho (ST-01), validando informações e conteúdo.
func NewPlan(id string, actor Actor, origin Origin, info Info, content Content, now time.Time) (*Plan, error) {
	if !origin.Valid() {
		return nil, Invalid("origem inválida", FieldError{Field: "origin", Reason: "invalid"})
	}
	if err := info.Validate(); err != nil {
		return nil, err
	}
	if err := content.Validate(); err != nil {
		return nil, err
	}
	p := &Plan{
		ID:        id,
		TenantID:  actor.TenantID,
		OwnerID:   actor.UserID,
		Status:    StatusDraft,
		Origin:    origin,
		Version:   0, // a primeira versão é gravada pelo caso de uso
		Revision:  0,
		Year:      now.Year(),
		Kind:      kindOf(content),
		Info:      info.Clone(),
		Content:   content.Clone(),
		CreatedAt: now,
		UpdatedAt: now,
	}
	p.refreshSearchTerms()
	return p, nil
}

// -------------------------------------------------------------- transições --

// EnsureMutable devolve erro quando o plano não aceita alteração de conteúdo —
// ST-05 (lixeira) e ST-06 (arquivado).
func (p *Plan) EnsureMutable() error {
	switch p.Status {
	case StatusTrashed:
		return Conflict("plano na lixeira não pode ser alterado; restaure-o antes")
	case StatusArchived:
		return Conflict("plano arquivado é somente leitura; desarquive-o antes")
	}
	return nil
}

// Publish move o plano para publicado — ST-02.
func (p *Plan) Publish(now time.Time) error {
	switch p.Status {
	case StatusPublished:
		return Conflict("plano já está publicado")
	case StatusArchived:
		return Conflict("plano arquivado não pode ser publicado; desarquive-o antes")
	case StatusTrashed:
		return Conflict("plano na lixeira não pode ser publicado; restaure-o antes")
	}
	p.Status = StatusPublished
	p.PublishedAt = &now
	p.UpdatedAt = now
	p.AwaitingReview = false
	// Só a primeira publicação conta (republicar não reescreve, F2-10).
	p.AITrack.Published(PlanUnits(p.Content), now)
	return nil
}

// Archive arquiva o plano, guardando o estado de origem — ST-03.
func (p *Plan) Archive(now time.Time) error {
	switch p.Status {
	case StatusArchived:
		return Conflict("plano já está arquivado")
	case StatusTrashed:
		return Conflict("plano na lixeira não pode ser arquivado; restaure-o antes")
	}
	p.PreArchiveStatus = p.Status
	p.Status = StatusArchived
	p.ArchivedAt = &now
	p.UpdatedAt = now
	return nil
}

// Unarchive devolve o plano ao estado que tinha antes de ser arquivado — ST-03.
func (p *Plan) Unarchive(now time.Time) error {
	if p.Status != StatusArchived {
		return Conflict("plano não está arquivado")
	}
	p.Status = p.PreArchiveStatus
	if !p.Status.Valid() || p.Status == StatusArchived || p.Status == StatusTrashed {
		p.Status = StatusDraft
	}
	p.PreArchiveStatus = ""
	p.ArchivedAt = nil
	p.UpdatedAt = now
	return nil
}

// Trash envia o plano para a lixeira e agenda a purga — ST-04, BR-07.
func (p *Plan) Trash(now time.Time, ttl time.Duration) error {
	if p.Status == StatusTrashed {
		return Conflict("plano já está na lixeira")
	}
	p.PreTrashStatus = p.Status
	p.Status = StatusTrashed
	p.TrashedAt = &now
	purge := now.Add(ttl)
	p.PurgeAfter = &purge
	p.UpdatedAt = now
	return nil
}

// Restore devolve o plano da lixeira ao estado de origem — ST-04.
//
// Restaurar um plano que estava arquivado devolve-o a arquivado. Se ele for
// então desarquivado, cai em rascunho: o estado pré-arquivamento foi
// sobrescrito ao ir para a lixeira. É um canto raro e sem perda de conteúdo.
func (p *Plan) Restore(now time.Time) error {
	if p.Status != StatusTrashed {
		return Conflict("plano não está na lixeira")
	}
	p.Status = p.PreTrashStatus
	if !p.Status.Valid() || p.Status == StatusTrashed {
		p.Status = StatusDraft
	}
	p.PreTrashStatus = ""
	p.TrashedAt = nil
	p.PurgeAfter = nil
	p.UpdatedAt = now
	return nil
}

// EnsurePurgeable devolve erro quando o plano não pode ser excluído em
// definitivo — FR-37.
//
// Só o que está na lixeira é purgável. Exigir os dois passos (excluir, depois
// excluir de vez) é deliberado: apagar conteúdo em definitivo é irreversível, e
// um único clique errado não deveria bastar.
func (p *Plan) EnsurePurgeable() error {
	if p.Status != StatusTrashed {
		return Conflict("só planos na lixeira podem ser excluídos em definitivo; mova-o para a lixeira antes")
	}
	return nil
}

// PurgeDue informa se o plano já passou do prazo de retenção na lixeira — FR-25.
func (p *Plan) PurgeDue(now time.Time) bool {
	return p.Status == StatusTrashed && p.PurgeAfter != nil && !now.Before(*p.PurgeAfter)
}

// ----------------------------------------------------------------- edição ---

// InfoPatch é a atualização parcial das informações gerais. Campo nil = não
// enviado, portanto inalterado (FR-13).
type InfoPatch struct {
	Title           *string
	Subject         *string
	Grade           *string
	ClassIDs        *[]string
	DurationMinutes *int
}

// ContentPatch é a atualização parcial do conteúdo — FR-13.
type ContentPatch struct {
	Objectives   *[]string
	Competencies *[]BNCCRef
	Skills       *[]BNCCRef
	Syllabus     *string
	Methodology  *string
	Stages       *[]Stage
	Resources    *[]string
	Assessment   *[]string
	Activities   *[]Activity
	Homework     *string
	Notes        *string

	// Annual substitui a divisão do ano inteira (o editor envia o plano anual
	// completo a cada salvamento). Só vale para plano anual (FR-41).
	Annual *Annual
}

// Patch é a atualização parcial do plano.
type Patch struct {
	Info     *InfoPatch
	Content  *ContentPatch
	Year     *int
	Favorite *bool
}

// Empty informa se o patch não altera nada.
func (p Patch) Empty() bool {
	return p.Info == nil && p.Content == nil && p.Year == nil && p.Favorite == nil
}

// Apply aplica o patch, validando o resultado. Devolve se houve mudança de
// informações ou conteúdo — só essa mudança gera versão (FR-14); favoritar não
// versiona, porque é preferência do usuário e não do documento.
func (p *Plan) Apply(patch Patch, now time.Time) (versioned bool, err error) {
	if patch.Empty() {
		return false, nil
	}

	info, content := p.Info.Clone(), p.Content.Clone()

	if ip := patch.Info; ip != nil {
		if ip.Title != nil {
			info.Title = *ip.Title
		}
		if ip.Subject != nil {
			info.Subject = *ip.Subject
		}
		if ip.Grade != nil {
			info.Grade = *ip.Grade
		}
		if ip.ClassIDs != nil {
			info.ClassIDs = cloneStrings(*ip.ClassIDs)
		}
		if ip.DurationMinutes != nil {
			info.DurationMinutes = *ip.DurationMinutes
		}
	}

	if cp := patch.Content; cp != nil {
		if cp.Objectives != nil {
			content.Objectives = cloneStrings(*cp.Objectives)
		}
		if cp.Competencies != nil {
			content.Competencies = cloneRefs(*cp.Competencies)
		}
		if cp.Skills != nil {
			content.Skills = cloneRefs(*cp.Skills)
		}
		if cp.Syllabus != nil {
			content.Syllabus = *cp.Syllabus
		}
		if cp.Methodology != nil {
			content.Methodology = *cp.Methodology
		}
		if cp.Stages != nil {
			content.Stages = cloneStages(*cp.Stages)
		}
		if cp.Resources != nil {
			content.Resources = cloneStrings(*cp.Resources)
		}
		if cp.Assessment != nil {
			content.Assessment = cloneStrings(*cp.Assessment)
		}
		if cp.Activities != nil {
			content.Activities = cloneActivities(*cp.Activities)
		}
		if cp.Homework != nil {
			content.Homework = *cp.Homework
		}
		if cp.Notes != nil {
			content.Notes = *cp.Notes
		}
		if cp.Annual != nil {
			if p.Kind.OrLesson() != KindAnnual {
				return false, Invalid("plano de aula não tem divisão anual",
					FieldError{Field: "content.annual", Reason: "not_annual"})
			}
			prev := content.Annual
			content.Annual = cp.Annual.Clone()
			// O alcance (ano inteiro ou um período) nasce na geração e não muda
			// no editor: um cliente que não conhece o campo não o apaga.
			if prev != nil {
				content.Annual.PeriodNumber = prev.PeriodNumber
			}
		}
	}

	if err := info.Validate(); err != nil {
		return false, err
	}
	if err := content.Validate(); err != nil {
		return false, err
	}

	versioned = !sameSnapshot(Snapshot{p.Info, p.Content}, Snapshot{info, content})
	p.Info, p.Content = info, content

	if patch.Year != nil {
		if *patch.Year < 1900 || *patch.Year > 2200 {
			return false, Invalid("ano letivo inválido",
				FieldError{Field: "year", Reason: "out_of_range"})
		}
		p.Year = *patch.Year
	}
	if patch.Favorite != nil {
		p.Favorite = *patch.Favorite
	}

	p.UpdatedAt = now
	if versioned {
		p.refreshSearchTerms()
	}
	return versioned, nil
}

// SetFavorite marca ou desmarca o plano como favorito — FR-22.
func (p *Plan) SetFavorite(v bool, now time.Time) {
	p.Favorite = v
	p.UpdatedAt = now
}

// ---------------------------------------------------------------- versões ----

// Snapshot devolve uma cópia independente do estado versionável.
func (p *Plan) Snapshot() Snapshot {
	return Snapshot{Info: p.Info.Clone(), Content: p.Content.Clone()}
}

// ApplySnapshot substitui informações e conteúdo pelo snapshot — FR-16.
func (p *Plan) ApplySnapshot(s Snapshot, now time.Time) {
	p.Info = s.Info.Clone()
	p.Content = s.Content.Clone()
	p.UpdatedAt = now
	p.refreshSearchTerms()
}

// ApplyContent substitui apenas o conteúdo, validando — usado pelas ações de IA
// (FR-31, FR-32), que devolvem o conteúdo completo (plan.md D6).
func (p *Plan) ApplyContent(c Content, now time.Time) error {
	if kindOf(c) != p.Kind.OrLesson() {
		return Invalid("a resposta mudou o tipo do plano",
			FieldError{Field: "content.annual", Reason: "kind_mismatch"})
	}
	if err := c.Validate(); err != nil {
		return err
	}
	p.Content = c.Clone()
	p.UpdatedAt = now
	p.refreshSearchTerms()
	return nil
}

// -------------------------------------------------------- compartilhamento ---

// AddShare concede um compartilhamento, substituindo um anterior de mesmo alvo
// para que o nível de acesso seja idempotente em vez de acumular duplicatas.
func (p *Plan) AddShare(s Share, now time.Time) error {
	var v validation
	v.require(s.Target.Valid(), "target", "invalid")
	v.require(s.Access.Valid(), "access", "invalid")
	if s.Target == ShareTargetSchool && strings.TrimSpace(s.TargetID) == "" {
		// Compartilhar com a escola sem informar o alvo assume o tenant.
		s.TargetID = p.TenantID
	}
	v.require(strings.TrimSpace(s.TargetID) != "", "target_id", "required")
	if s.Target == ShareTargetUser && s.TargetID == p.OwnerID {
		v.add("target_id", "is_owner")
	}
	if err := v.result("compartilhamento inválido"); err != nil {
		return err
	}

	s.CreatedAt = now
	for i := range p.Shares {
		if p.Shares[i].Target == s.Target && p.Shares[i].TargetID == s.TargetID {
			s.ID = p.Shares[i].ID
			p.Shares[i] = s
			p.UpdatedAt = now
			return nil
		}
	}
	p.Shares = append(p.Shares, s)
	p.UpdatedAt = now
	return nil
}

// RemoveShare revoga um compartilhamento — FR-28.
func (p *Plan) RemoveShare(shareID string, now time.Time) error {
	for i := range p.Shares {
		if p.Shares[i].ID == shareID {
			p.Shares = append(p.Shares[:i], p.Shares[i+1:]...)
			p.UpdatedAt = now
			return nil
		}
	}
	return NotFound("compartilhamento não encontrado")
}

// ------------------------------------------------------------------ cópia ----

// Duplicate devolve um novo plano a partir deste — FR-03.
//
// O ator passa a ser o dono, o histórico não é copiado (o novo plano começa do
// zero) e os compartilhamentos não são herdados, porque quem recebeu acesso ao
// original não escolheu ter acesso à cópia de outra pessoa.
func (p *Plan) Duplicate(newID string, actor Actor, now time.Time) *Plan {
	dup := &Plan{
		ID:           newID,
		TenantID:     actor.TenantID,
		OwnerID:      actor.UserID,
		Status:       StatusDraft,
		Origin:       OriginDuplicate,
		SourcePlanID: p.ID,
		Version:      0,
		Revision:     0,
		Year:         now.Year(),
		Kind:         p.Kind,
		Info:         p.Info.Clone(),
		Content:      p.Content.Clone(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if p.WizardInput != nil {
		w := *p.WizardInput
		w.Skills = cloneSkills(p.WizardInput.Skills)
		w.Attachments = cloneAttachments(p.WizardInput.Attachments)
		dup.WizardInput = &w
	}
	dup.Info.Title = copyTitle(p.Info.Title)
	dup.refreshSearchTerms()
	return dup
}

func copyTitle(t string) string {
	const suffix = " (cópia)"
	if len([]rune(t))+len([]rune(suffix)) > maxTitleLen {
		return t
	}
	return t + suffix
}

// ----------------------------------------------------------------- interno ---

func (p *Plan) refreshSearchTerms() {
	theme := ""
	if p.WizardInput != nil {
		theme = p.WizardInput.Theme
	}
	p.SearchTerms = SearchTerms(p.Info, p.Content, theme)
}

func sameSnapshot(a, b Snapshot) bool {
	return len(DiffSnapshots(a, b)) == 0
}

// kindOf deduz o tipo pelo conteúdo: com divisão anual, é plano anual.
func kindOf(c Content) Kind {
	if c.Annual != nil {
		return KindAnnual
	}
	return KindLesson
}

// SequenceRef aponta para a unidade do plano anual que originou a aula.
type SequenceRef struct {
	AnnualPlanID string
	PeriodIndex  int
	UnitIndex    int
	UnitTitle    string
	// Position é a ordem da aula na sequência, de 1 a Total.
	Position int
	Total    int
}

// AdaptationRef aponta o plano original de uma versão adaptada (P3.3).
type AdaptationRef struct {
	SourcePlanID string
	Action       AIAction
}

// AdaptationLabel é o público da adaptação, para título e tela.
func AdaptationLabel(a AIAction) string {
	switch a {
	case ActionAdaptASD:
		return "TEA"
	case ActionAdaptADHD:
		return "TDAH"
	case ActionAdaptLowLiteracy:
		return "baixa alfabetização"
	}
	return string(a)
}

// IsAdaptation diz se a ação de IA gera versão adaptada.
func IsAdaptation(a AIAction) bool {
	return a == ActionAdaptASD || a == ActionAdaptADHD || a == ActionAdaptLowLiteracy
}
