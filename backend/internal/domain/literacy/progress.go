package literacy

import (
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Inteligência pedagógica e evolução (SPEC-023 Fase 4, PRD §8). O perfil e os
// indicadores são calculados a partir das correções e leituras publicadas,
// nunca guardados à parte (PRD §14.6: reconstruíveis). Só as intervenções são
// gravadas (D-13).

// CriterionStat é o desempenho num critério de escrita ao longo do tempo.
type CriterionStat struct {
	Key     string
	Name    string
	Count   int
	AvgRank float64 // 0 (menor nível) a 1 (maior)
	Level   string  // um dos quatro níveis (PRD §8.2)
	Trend   float64 // posição da última menos a da primeira (−1 a 1)
}

// WritingPoint é uma correção publicada, resumida para a evolução.
type WritingPoint struct {
	ResultID    string
	ActivityID  string
	Title       string
	Score       float64
	Mastery     string
	PublishedAt time.Time
}

// ReadingPoint é uma leitura publicada, resumida (parte do texto).
type ReadingPoint struct {
	AttemptID   string
	Title       string
	WCPM        float64
	Accuracy    float64
	Prosody     string
	Profile     ReaderProfile
	PublishedAt time.Time
}

// StudentProfile é o perfil de aprendizagem consolidado (PRD §8.1, RF-031).
type StudentProfile struct {
	StudentID       string
	Name            string
	Grade           Grade
	Writing         []WritingPoint
	Criteria        []CriterionStat
	WritingLevel    string
	Reading         []ReadingPoint
	Enem            []EnemPoint
	Difficulties    []string
	Recommendations []Recommendation
	Interventions   []*Intervention
}

// rankOf é a posição relativa do nível no critério da rubrica (0 a 1).
func rankOf(r *Rubric, key, code string) (float64, bool) {
	c, ok := r.Criterion(key)
	if !ok || len(c.Levels) < 2 {
		return 0, false
	}
	for i, l := range c.Levels {
		if l.Code == code {
			return float64(i) / float64(len(c.Levels)-1), true
		}
	}
	return 0, false
}

// ResultWithRubric é uma correção publicada com a rubrica que a corrigiu.
type ResultWithRubric struct {
	Result *AssessmentResult
	Rubric *Rubric
	Title  string
}

// CriteriaStats agrega o desempenho por critério (chave do critério) das
// correções, da mais antiga para a mais nova. A matriz ENEM fica de fora: ela
// tem a própria evolução.
func CriteriaStats(rs []ResultWithRubric) []CriterionStat {
	type acc struct {
		name  string
		ranks []float64
	}
	by := map[string]*acc{}
	var order []string
	for _, x := range rs {
		if x.Rubric == nil || x.Rubric.IsENEM() {
			continue
		}
		for _, c := range x.Result.Final.Criteria {
			rk, ok := rankOf(x.Rubric, c.Key, c.LevelCode)
			if !ok {
				continue
			}
			a := by[c.Key]
			if a == nil {
				a = &acc{name: c.Name}
				by[c.Key] = a
				order = append(order, c.Key)
			}
			a.ranks = append(a.ranks, rk)
		}
	}
	out := make([]CriterionStat, 0, len(order))
	for _, k := range order {
		a := by[k]
		sum := 0.0
		for _, v := range a.ranks {
			sum += v
		}
		avg := sum / float64(len(a.ranks))
		out = append(out, CriterionStat{Key: k, Name: a.name, Count: len(a.ranks), AvgRank: math.Round(avg*100) / 100,
			Level: masteryFor(avg), Trend: math.Round((a.ranks[len(a.ranks)-1]-a.ranks[0])*100) / 100})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].AvgRank < out[j].AvgRank })
	return out
}

// writingRecCatalog: o que propor quando um critério de escrita está fraco.
var writingRecCatalog = map[string]recTemplate{
	"adequacao_proposta":   {"Compreensão da proposta", "Antes de escrever, sublinhe na proposta o tema, o gênero e o que deve aparecer no texto; confira a lista ao terminar.", "Atender ao tema e ao gênero pedidos."},
	"estrutura":            {"Organização do texto", "Monte um roteiro com as partes do gênero (começo, meio e fim, ou introdução, desenvolvimento e conclusão) e um parágrafo por ideia.", "Organizar o texto nas partes do gênero."},
	"coerencia":            {"Coerência", "Releia o texto em voz alta e marque onde a ideia muda de repente; reescreva esses trechos ligando uma ideia à outra.", "Encadear as ideias sem saltos nem contradições."},
	"coesao":               {"Coesão", "Troque repetições por pronomes e sinônimos e use palavras de ligação (então, porém, além disso) entre frases e parágrafos.", "Ligar frases e parágrafos com recursos variados."},
	"vocabulario":          {"Vocabulário", "Escolha três palavras repetidas no texto e procure substitutas mais precisas; leia um texto do mesmo gênero anotando palavras novas.", "Ampliar o vocabulário adequado ao gênero."},
	"ortografia_gramatica": {"Ortografia e gramática", "Revise o texto procurando um tipo de erro por vez (acentuação, depois concordância, depois pontuação).", "Reduzir desvios de ortografia e gramática."},
	"pontuacao":            {"Pontuação", "Leia o texto em voz alta e coloque ponto onde a voz para e vírgula onde faz uma pausa curta.", "Usar a pontuação para organizar as frases."},
	"escrita_palavras":     {"Escrita de palavras", "Faça ditado de palavras do texto com o professor e compare com a escrita correta, sílaba por sílaba.", "Escrever as palavras com a relação certa entre letras e sons."},
	"argumentacao":         {"Argumentação", "Escreva a sua opinião em uma frase e liste dois motivos com um exemplo para cada um antes de começar o texto.", "Sustentar um ponto de vista com argumentos."},
	"repertorio":           {"Repertório", "Procure uma informação confiável (lei, dado oficial, obra) ligada ao tema e explique no texto por que ela ajuda o seu argumento.", "Usar referências pertinentes ao tema."},
	"autoria":              {"Autoria", "Depois de ler os textos de apoio, feche-os e escreva o seu texto com as suas palavras e um exemplo seu.", "Escrever com marcas próprias, sem copiar os textos de apoio."},
}

// WritingRecommendations propõe atividades para os dois critérios mais fracos
// (nível médio abaixo de "adequado"), com habilidade, evidência,
// justificativa, atividade e objetivo (PRD §8.3).
func WritingRecommendations(stats []CriterionStat) []Recommendation {
	out := []Recommendation{}
	for _, s := range stats {
		if len(out) == 2 || s.AvgRank >= 0.5 {
			break
		}
		t, ok := writingRecCatalog[s.Key]
		if !ok {
			continue
		}
		out = append(out, Recommendation{Competency: s.Key, Skill: t.skill,
			Evidence:      s.Name + ": nível médio " + strings.ToLower(MasteryLabels[s.Level]) + " em " + itoa(s.Count) + " correção(ões) publicada(s).",
			Justification: s.Name + " está entre os critérios de menor desempenho do aluno.", Activity: t.activity, Goal: t.goal})
	}
	return out
}

// ReadingRecommendations propõe atividade de leitura quando a precisão ou a
// velocidade da última leitura ficaram baixas. A velocidade sozinha nunca
// decide (PRD §5.5): só entra junto com a precisão.
func ReadingRecommendations(points []ReadingPoint) []Recommendation {
	if len(points) == 0 {
		return []Recommendation{}
	}
	last := points[len(points)-1]
	if last.Accuracy >= 0.9 {
		return []Recommendation{}
	}
	return []Recommendation{{Competency: "leitura", Skill: "Precisão na leitura em voz alta",
		Evidence:      "Precisão de " + itoa(int(last.Accuracy*100+0.5)) + "% na última leitura (" + last.Title + ").",
		Justification: "Muitas palavras trocadas ou puladas atrapalham a compreensão do texto.",
		Activity:      "Leitura repetida: o aluno lê o mesmo trecho curto três vezes em dias seguidos, com o professor apontando as palavras trocadas.",
		Goal:          "Ler com mais precisão antes de buscar mais velocidade."}}
}

// ------------------------------------------------------- intervenção ----

// InterventionStatus é o estado da intervenção (RF-036).
type InterventionStatus string

const (
	InterventionPlanned   InterventionStatus = "planejada"
	InterventionOngoing   InterventionStatus = "em_andamento"
	InterventionDone      InterventionStatus = "concluida"
	InterventionCancelled InterventionStatus = "cancelada"
)

// InterventionEvent é uma mudança registrada na intervenção.
type InterventionEvent struct {
	At     time.Time
	By     string
	Status InterventionStatus
	Note   string
}

// Intervention é uma recomendação aceita (ou criada) pelo professor. Nada é
// aplicado sozinho: a intervenção só existe quando o professor decide (RN-019).
type Intervention struct {
	ID       string
	TenantID string
	// StudentIDs são os alunos da intervenção: um só ou um grupo da mesma
	// turma com a mesma dificuldade.
	StudentIDs []string
	ClassID    string
	Recommendation
	Origin  string // "recomendacao" ou "manual"
	Status  InterventionStatus
	History []InterventionEvent
	// ActivityIDs são as atividades (redação ou leitura) aplicadas para a
	// intervenção; o "depois" de cada aluno sai delas.
	ActivityIDs []string
	// Baseline é o nível de cada aluno no critério da intervenção quando ela
	// foi criada (o "antes"). Aluno sem avaliação anterior fica de fora.
	Baseline map[string]Snapshot
	// Concluded são os alunos para quem o professor já concluiu (D-23): o
	// grupo pode avançar em ritmos diferentes.
	Concluded []string
	CreatedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewIntervention cria a intervenção a partir da recomendação (editada ou não).
func NewIntervention(id, tenantID string, studentIDs []string, classID, by, origin string, rec Recommendation, now time.Time) (*Intervention, error) {
	var ids []string
	for _, s := range studentIDs {
		if s = strings.TrimSpace(s); s != "" && !slices.Contains(ids, s) {
			ids = append(ids, s)
		}
	}
	if len(ids) == 0 {
		return nil, lessonplan.Invalid("escolha ao menos um aluno", lessonplan.FieldError{Field: "student_ids", Reason: "required"})
	}
	rec.Skill, rec.Activity, rec.Goal = strings.TrimSpace(rec.Skill), strings.TrimSpace(rec.Activity), strings.TrimSpace(rec.Goal)
	if rec.Skill == "" || rec.Activity == "" {
		return nil, lessonplan.Invalid("informe a habilidade e a atividade", lessonplan.FieldError{Field: "activity", Reason: "required"})
	}
	if origin != "manual" {
		origin = "recomendacao"
	}
	return &Intervention{ID: id, TenantID: tenantID, StudentIDs: ids, ClassID: classID, Recommendation: rec, Origin: origin,
		Status: InterventionPlanned, History: []InterventionEvent{{At: now, By: by, Status: InterventionPlanned, Note: "criada"}},
		CreatedBy: by, CreatedAt: now, UpdatedAt: now}, nil
}

// Snapshot é o nível de um aluno no critério da intervenção num momento:
// Rank de 0 a 1 (posição do nível na escala, ou a precisão da leitura) e o
// rótulo para a tela.
type Snapshot struct {
	Rank       float64
	Label      string
	ActivityID string
	At         time.Time
}

// Closed diz se a intervenção não muda mais.
func (i *Intervention) Closed() bool {
	return i.Status == InterventionDone || i.Status == InterventionCancelled
}

// IsConcluded diz se o professor já concluiu a intervenção para o aluno.
func (i *Intervention) IsConcluded(studentID string) bool {
	return i.Status == InterventionDone || slices.Contains(i.Concluded, studentID)
}

// OpenStudents são os alunos ainda em acompanhamento.
func (i *Intervention) OpenStudents() []string {
	var out []string
	for _, id := range i.StudentIDs {
		if !i.IsConcluded(id) {
			out = append(out, id)
		}
	}
	return out
}

// LinkActivity vincula uma atividade aplicada para a intervenção. Publicada,
// a intervenção planejada passa a "em andamento" (D-23).
func (i *Intervention) LinkActivity(activityID, title, by string, published bool, now time.Time) error {
	if i.Closed() {
		return lessonplan.Conflict("intervenção encerrada")
	}
	if !slices.Contains(i.ActivityIDs, activityID) {
		i.ActivityIDs = append(i.ActivityIDs, activityID)
	}
	if published {
		return i.Start(title, by, now)
	}
	i.UpdatedAt = now
	i.History = append(i.History, InterventionEvent{At: now, By: by, Status: i.Status, Note: "atividade vinculada: " + title})
	return nil
}

// Start marca a intervenção em andamento quando a atividade vinculada é
// publicada. Já em andamento, só registra a atividade.
func (i *Intervention) Start(title, by string, now time.Time) error {
	if i.Closed() {
		return nil
	}
	note := "atividade aplicada: " + title
	if i.Status == InterventionPlanned {
		return i.SetStatus(InterventionOngoing, note, by, now)
	}
	i.UpdatedAt = now
	i.History = append(i.History, InterventionEvent{At: now, By: by, Status: i.Status, Note: note})
	return nil
}

// ConcludeFor conclui a intervenção para alguns alunos (os que avançaram).
// Com todos concluídos, a intervenção inteira fica concluída.
func (i *Intervention) ConcludeFor(studentIDs []string, by string, now time.Time) error {
	if i.Closed() {
		return lessonplan.Conflict("intervenção encerrada")
	}
	var add []string
	for _, id := range studentIDs {
		if !i.Has(id) {
			return lessonplan.Invalid("aluno fora da intervenção", lessonplan.FieldError{Field: "student_ids", Reason: "invalid"})
		}
		if !slices.Contains(i.Concluded, id) && !slices.Contains(add, id) {
			add = append(add, id)
		}
	}
	if len(add) == 0 {
		return lessonplan.Invalid("escolha ao menos um aluno em acompanhamento", lessonplan.FieldError{Field: "student_ids", Reason: "required"})
	}
	i.Concluded = append(i.Concluded, add...)
	if len(i.OpenStudents()) == 0 {
		return i.SetStatus(InterventionDone, "concluída para todos os alunos", by, now)
	}
	i.UpdatedAt = now
	n := itoa(len(add))
	i.History = append(i.History, InterventionEvent{At: now, By: by, Status: i.Status, Note: "concluída para " + n + " aluno(s); os outros seguem em acompanhamento"})
	return nil
}

// Improved diz se o aluno avançou no critério da intervenção: subiu de nível
// em relação ao "antes" (na leitura, 5 pontos de precisão ou chegou a 90%).
// Sem "antes", vale chegar ao adequado (ou 90% de precisão).
func Improved(competency string, before *Snapshot, after Snapshot) bool {
	if competency == "leitura" {
		return after.Rank >= 0.9 || (before != nil && after.Rank >= before.Rank+0.05)
	}
	if before == nil {
		return after.Rank >= 0.6
	}
	return after.Rank > before.Rank+1e-9
}

// Has diz se o aluno está na intervenção.
func (i *Intervention) Has(studentID string) bool { return slices.Contains(i.StudentIDs, studentID) }

// SetStatus muda o estado com registro.
func (i *Intervention) SetStatus(st InterventionStatus, note, by string, now time.Time) error {
	switch st {
	case InterventionPlanned, InterventionOngoing, InterventionDone, InterventionCancelled:
	default:
		return lessonplan.Invalid("situação inválida", lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	if i.Status == InterventionDone || i.Status == InterventionCancelled {
		return lessonplan.Conflict("intervenção encerrada")
	}
	i.Status, i.UpdatedAt = st, now
	i.History = append(i.History, InterventionEvent{At: now, By: by, Status: st, Note: strings.TrimSpace(note)})
	return nil
}

// ------------------------------------------------- indicadores da turma ----

// ClassIndicators são os indicadores coletivos (PRD §8.5, RF-035).
type ClassIndicators struct {
	ClassID             string
	Students            int
	Participating       int            // com ao menos uma correção ou leitura publicada
	LevelDistribution   map[string]int // nível da última produção de cada aluno
	Criteria            []CriterionStat
	ReadingAvgWCPM      float64
	ReadingStudents     int // alunos com leitura publicada (base de ReadingAvgWCPM)
	ReadingAvgAccuracy  float64
	ProfileDistribution map[ReaderProfile]int
	EnemAvg             map[string]float64 // c1..c5 e "total"
	EnemCount           int                // alunos com redação ENEM corrigida (base de EnemAvg)
	Monthly             []MonthPoint
	NeedsAttention      []AttentionItem
}

// MonthPoint é a média do mês (evolução temporal).
type MonthPoint struct {
	Month       string // AAAA-MM
	AvgScore    float64
	AvgWCPM     float64
	Productions int
	Readings    int
}

// AttentionItem é um aluno que precisa de acompanhamento, com o motivo.
type AttentionItem struct {
	StudentID string
	Name      string
	Reasons   []string
}

// NeedsAttention diz se o perfil pede acompanhamento: última produção no nível
// inicial, dois critérios fracos ou precisão de leitura baixa. Ausência de
// avaliação não é baixo desempenho (RN-014).
func (p *StudentProfile) NeedsAttention() []string {
	var out []string
	if n := len(p.Writing); n > 0 && p.Writing[n-1].Mastery == LevelInicial {
		out = append(out, "última produção no nível inicial")
	}
	weak := 0
	for _, c := range p.Criteria {
		if c.AvgRank < 0.25 {
			weak++
		}
	}
	if weak >= 2 {
		out = append(out, itoa(weak)+" critérios de escrita no nível inicial")
	}
	if n := len(p.Reading); n > 0 && p.Reading[n-1].Accuracy < 0.8 {
		out = append(out, "precisão de leitura abaixo de 80%")
	}
	return out
}

// ---------------------------------------- intervenção a partir de um resultado ----

// EvidenceQuotePrefix antecede o trecho da redação citado na evidência; a
// anonimização corta a partir dele.
const EvidenceQuotePrefix = " Trecho: “"

// SuggestFromResult propõe a intervenção a partir de uma correção: o critério
// de nível mais baixo (no empate, o primeiro da rubrica), com o trecho citado
// como evidência e a atividade do mesmo catálogo das recomendações, para que a
// recomendação equivalente saia da lista quando a intervenção existir.
// ok=false quando nenhum critério ficou abaixo do esperado.
func SuggestFromResult(r *Rubric, ev Evaluation) (Recommendation, bool) {
	best, bestRank := -1, 2.0
	for i, c := range ev.Criteria {
		rc, ok := r.Criterion(c.Key)
		if !ok || len(rc.Levels) < 2 {
			continue
		}
		idx := slices.IndexFunc(rc.Levels, func(l Level) bool { return l.Code == c.LevelCode })
		rank := float64(idx) / float64(len(rc.Levels)-1)
		if idx >= 0 && rank < bestRank {
			best, bestRank = i, rank
		}
	}
	// "Adequado" (ou 160 no ENEM) já não pede intervenção.
	if best < 0 || bestRank >= 0.6 {
		return Recommendation{}, false
	}
	c := ev.Criteria[best]
	t, ok := writingRecCatalog[c.Key]
	if !ok {
		t, ok = recCatalog[c.Key]
	}
	if !ok {
		t = recTemplate{c.Name, "Reescrita orientada do trecho, com o professor apontando o que mudar.", "Avançar um nível em " + strings.ToLower(c.Name) + "."}
	}
	evidence := c.Name + ": " + strings.ToLower(c.LevelLabel) + "."
	if len(c.Evidence) > 0 && c.Evidence[0].Quote != "" {
		evidence += EvidenceQuotePrefix + c.Evidence[0].Quote + "”."
	}
	return Recommendation{Competency: c.Key, Skill: t.skill, Evidence: evidence,
		Justification: c.Name + " foi o critério de menor nível nesta correção.", Activity: t.activity, Goal: t.goal}, true
}

// SuggestFromReading propõe a intervenção a partir de uma leitura: precisão
// baixa primeiro (é o que atrapalha a compreensão; a velocidade sozinha nunca
// decide, PRD §5.5), depois a expressividade. ok=false se a leitura está boa.
func SuggestFromReading(m ReadingMetrics, title string) (Recommendation, bool) {
	ev := "Na leitura de “" + title + "”: " + itoa(int(m.WCPM+0.5)) + " palavras corretas por minuto, " + itoa(int(m.Accuracy*100+0.5)) +
		"% de precisão, expressividade " + m.Prosody.Label + "."
	switch {
	case m.Accuracy < 0.9:
		return Recommendation{Competency: "leitura", Skill: "Precisão na leitura em voz alta", Evidence: ev,
			Justification: "Muitas palavras trocadas ou puladas atrapalham a compreensão do texto.",
			Activity:      "Leitura repetida: o aluno lê o mesmo trecho curto três vezes em dias seguidos, com o professor apontando as palavras trocadas.",
			Goal:          "Ler com mais precisão antes de buscar mais velocidade."}, true
	case m.Prosody.Label == "baixa" || m.Prosody.Label == "media":
		return Recommendation{Competency: "leitura_expressividade", Skill: "Expressividade na leitura", Evidence: ev,
			Justification: "A leitura sem pausas na pontuação ou com pausas no meio da frase dificulta entender o texto.",
			Activity:      "Leitura em eco: o professor lê uma frase respeitando a pontuação e o aluno repete; depois, leitura dramatizada de um diálogo.",
			Goal:          "Fazer as pausas da pontuação e ler as frases de uma vez."}, true
	}
	return Recommendation{}, false
}
