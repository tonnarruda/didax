package literacy

import (
	"math"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Fluência Leitora (SPEC-023 Fase 3, PRD §5). A IA de fala transcreve com o
// tempo de cada palavra; daqui para frente é conta: alinhamento com o texto
// de referência, palavras corretas por minuto, precisão e perfil de leitor
// (D-03). A expressividade é estimada pelos tempos (D-12).

// ReadingKind é o tipo da avaliação de leitura.
type ReadingKind string

const (
	ReadingSimple ReadingKind = "leitura"        // texto (+ compreensão)
	ReadingTest   ReadingKind = "teste_fluencia" // palavras, pseudopalavras e texto (perfil CAEd, 2º ano)
)

// ReadingPart é uma parte gravada.
type ReadingPart string

const (
	PartText        ReadingPart = "texto"
	PartWords       ReadingPart = "palavras"
	PartPseudowords ReadingPart = "pseudopalavras"
)

// Limites da leitura.
const (
	// TestPartSeconds é o tempo de cada parte do teste de fluência (CAEd: 60 s).
	TestPartSeconds     = 60
	MaxRecordingSeconds = 90
	MinReadingWords     = 5
	MaxReadingTextField = 200 // título, autor e fonte
	// LowRecognition marca palavra de reconhecimento duvidoso (PRD §5.5).
	LowRecognition = 0.5
)

// ReadingText é um texto da biblioteca de leitura (PRD §5.2). TenantID vazio = DIDAX.
type ReadingText struct {
	ID          string
	TenantID    string
	Title       string
	Content     string
	Author      string
	Source      string
	Genre       Genre
	Grade       Grade
	Difficulty  string
	SkillCodes  []string
	WordCount   int
	Provisional bool
	CreatedBy   string
	CreatedAt   time.Time
	ArchivedAt  *time.Time
}

// ReadingTextInput é o que a escola informa.
type ReadingTextInput struct {
	Title, Content, Author, Source, Difficulty string
	Genre                                      Genre
	Grade                                      Grade
	SkillCodes                                 []string
}

// NewReadingText cria um texto da escola.
func NewReadingText(id, tenantID, by string, in ReadingTextInput, now time.Time) (*ReadingText, error) {
	t := &ReadingText{ID: id, TenantID: tenantID, CreatedBy: by, CreatedAt: now}
	if err := t.set(in); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *ReadingText) set(in ReadingTextInput) error {
	n := *t
	n.Title, n.Content, n.Author, n.Source = strings.TrimSpace(in.Title), strings.TrimSpace(in.Content), strings.TrimSpace(in.Author), strings.TrimSpace(in.Source)
	n.Genre, n.Grade, n.Difficulty, n.SkillCodes = in.Genre, in.Grade, in.Difficulty, dedupeUpper(in.SkillCodes)
	n.WordCount = WordCount(n.Content)
	var fields []lessonplan.FieldError
	add := func(f, r string) { fields = append(fields, lessonplan.FieldError{Field: f, Reason: r}) }
	if n.Title == "" {
		add("title", "required")
	}
	for f, v := range map[string]string{"title": n.Title, "author": n.Author, "source": n.Source} {
		if utf8.RuneCountInString(v) > MaxReadingTextField {
			add(f, "too_long")
		}
	}
	if n.WordCount < MinReadingWords || len(n.Content) > MaxContentLen {
		add("content", "invalid")
	}
	if !n.Grade.Valid() {
		add("grade", "invalid")
	}
	if n.Genre != "" && !n.Genre.Valid() { // vazio: não informado
		add("genre", "invalid")
	}
	if !slices.Contains([]string{"", "facil", "media", "dificil"}, n.Difficulty) { // vazia: não informada
		add("difficulty", "invalid")
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("texto inválido", fields...)
	}
	*t = n
	return nil
}

// Update edita o texto da escola. Depois de usado numa avaliação, o conteúdo
// não muda: leituras de conteúdos diferentes apareceriam no relatório como
// releitura do mesmo texto. O resto muda só para as próximas avaliações, que
// guardam uma cópia.
func (t *ReadingText) Update(in ReadingTextInput, used bool) error {
	if t.ArchivedAt != nil {
		return lessonplan.Conflict("Reative o texto antes de editar.")
	}
	if used && strings.TrimSpace(in.Content) != t.Content {
		return lessonplan.Conflict("Este texto já foi usado numa avaliação e o conteúdo não pode mudar. Cadastre um texto novo e arquive este.")
	}
	return t.set(in)
}

// Archive tira o texto da escolha de novas avaliações; as publicadas seguem.
func (t *ReadingText) Archive(now time.Time) {
	if t.ArchivedAt == nil {
		t.ArchivedAt = &now
	}
}

// Restore devolve o texto à biblioteca.
func (t *ReadingText) Restore() { t.ArchivedAt = nil }

// Global diz se o texto é DIDAX.
func (t *ReadingText) Global() bool { return t.TenantID == "" }

// ReadingQuestion é uma questão de compreensão (PRD §5.4, RF-029).
type ReadingQuestion struct {
	ID      string
	Kind    string // mcq ou short
	Prompt  string
	Choices []string
	Answer  int // índice certo na múltipla escolha
}

// ReadingActivityInput é o que o professor configura.
type ReadingActivityInput struct {
	TextID      string
	Kind        ReadingKind
	ClassIDs    []string
	DueAt       *time.Time
	Words       []string
	Pseudowords []string
	Questions   []ReadingQuestion
	// InterventionID vincula a leitura a uma intervenção (D-23).
	InterventionID string
}

// ReadingActivity é uma avaliação de leitura publicada para turmas.
type ReadingActivity struct {
	ID       string
	TenantID string
	AuthorID string
	ReadingActivityInput
	Text        ReadingText // cópia congelada
	Status      ActivityStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	PublishedAt *time.Time
}

// NewReadingActivity monta e já valida a avaliação (rascunho).
func NewReadingActivity(id, tenantID, authorID string, text *ReadingText, in ReadingActivityInput, now time.Time) (*ReadingActivity, error) {
	if text == nil {
		return nil, lessonplan.Invalid("escolha o texto", lessonplan.FieldError{Field: "text_id", Reason: "required"})
	}
	if text.ArchivedAt != nil {
		return nil, lessonplan.Invalid("Este texto foi arquivado. Escolha outro.", lessonplan.FieldError{Field: "text_id", Reason: "archived"})
	}
	in.TextID = text.ID
	in.ClassIDs = dedupe(in.ClassIDs)
	if in.Kind == "" {
		in.Kind = ReadingSimple
	}
	var fields []lessonplan.FieldError
	add := func(f, r string) { fields = append(fields, lessonplan.FieldError{Field: f, Reason: r}) }
	if len(in.ClassIDs) == 0 {
		add("class_ids", "required")
	}
	switch in.Kind {
	case ReadingSimple:
	case ReadingTest:
		in.Words, in.Pseudowords = cleanList(in.Words), cleanList(in.Pseudowords)
		if len(in.Words) < 10 || len(in.Pseudowords) < 6 {
			add("words", "test_lists_too_short")
		}
	default:
		add("kind", "invalid")
	}
	for i, q := range in.Questions {
		if strings.TrimSpace(q.Prompt) == "" || (q.Kind != "mcq" && q.Kind != "short") ||
			(q.Kind == "mcq" && (len(q.Choices) < 2 || q.Answer < 0 || q.Answer >= len(q.Choices))) {
			add("questions["+itoa(i)+"]", "invalid")
		}
	}
	if len(fields) > 0 {
		return nil, lessonplan.Invalid("avaliação de leitura inválida", fields...)
	}
	return &ReadingActivity{ID: id, TenantID: tenantID, AuthorID: authorID, ReadingActivityInput: in, Text: *text, Status: ActivityDraft,
		CreatedAt: now, UpdatedAt: now}, nil
}

func cleanList(xs []string) []string {
	out := []string{}
	for _, x := range xs {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// Parts são as partes que o aluno grava.
func (a *ReadingActivity) Parts() []ReadingPart {
	if a.Kind == ReadingTest {
		return []ReadingPart{PartWords, PartPseudowords, PartText}
	}
	return []ReadingPart{PartText}
}

// Reference é o que o aluno deve ler na parte.
func (a *ReadingActivity) Reference(p ReadingPart) string {
	switch p {
	case PartWords:
		return strings.Join(a.Words, " ")
	case PartPseudowords:
		return strings.Join(a.Pseudowords, " ")
	}
	return a.Text.Content
}

// TimedPart diz se a parte conta só os primeiros 60 s (teste de fluência).
func (a *ReadingActivity) TimedPart() bool { return a.Kind == ReadingTest }

// Publish libera a avaliação.
func (a *ReadingActivity) Publish(now time.Time) error {
	if a.Status != ActivityDraft {
		return lessonplan.Conflict("a avaliação já foi publicada")
	}
	a.Status, a.PublishedAt, a.UpdatedAt = ActivityPublished, &now, now
	return nil
}

// ------------------------------------------------------- alinhamento ----

// RecognizedWord é uma palavra reconhecida, com o tempo em segundos.
type RecognizedWord struct {
	Text       string
	Start      float64
	End        float64
	Confidence float64
}

// AlignOp é o resultado de cada posição do alinhamento.
type AlignOp string

const (
	OpCorrect      AlignOp = "correta"
	OpSubstitution AlignOp = "substituicao"
	OpOmission     AlignOp = "omissao"
	OpInsertion    AlignOp = "adicao"
	// Ditas a mais, mas que não são erro de leitura:
	OpRepetition     AlignOp = "repeticao"
	OpSelfCorrection AlignOp = "autocorrecao" // tentativa seguida da palavra certa
)

// AlignedWord liga uma palavra de referência à palavra lida.
type AlignedWord struct {
	Op         AlignOp
	Ref        string // vazio na adição
	Read       string // vazio na omissão
	Start      float64
	End        float64
	LowRec     bool // reconhecimento duvidoso: pode ser falha do reconhecedor, não erro de leitura
	Confidence float64
	Hesitation bool // lida depois de pausa longa no meio da frase (MarkHesitations)
	Accent     bool // igual à referência, menos no acento ou na cedilha: o professor confere
}

// TokenizeReference separa o texto de referência em palavras, mantendo a
// pontuação colada (para a pausa) e ignorando o que não tem letra nem número.
func TokenizeReference(s string) []string {
	var out []string
	for _, w := range strings.Fields(s) {
		if strings.IndexFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) >= 0 {
			out = append(out, w)
		}
	}
	return out
}

// foldWord compara palavras sem caixa, acento e pontuação.
func foldWord(w string) string {
	f := fold(w)
	return strings.TrimFunc(f, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

// ReadingAnalysisVersion identifica a regra de medição. Sobe quando muda
// qualquer cálculo que altere o resultado. A versão 1, sem registro na
// leitura, ignorava os acentos; a 2 contava repetição e autocorreção como
// adição e não tinha índice de confiança.
const ReadingAnalysisVersion = "3"

// spokenWord é a palavra sem caixa e pontuação, com os acentos que mudam o
// som. A crase e o circunflexo de plural (tem/têm, contém/contêm) não mudam a
// leitura em voz alta e não podem virar dúvida.
func spokenWord(w string) string {
	f := strings.TrimFunc(norm.NFC.String(strings.ToLower(w)), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	f = strings.ReplaceAll(f, "à", "a")
	switch {
	case f == "têm" || f == "vêm":
		return strings.Replace(f, "ê", "e", 1)
	case strings.HasSuffix(f, "êm"):
		return strings.TrimSuffix(f, "êm") + "ém"
	}
	return f
}

// SpokenWord é a forma usada para dizer se duas palavras soam igual.
func SpokenWord(w string) string { return spokenWord(w) }

// accentReason some quando o professor resolve as dúvidas.
const accentReason = "há palavras com diferença só de acento ou cedilha, contadas como corretas: ouça e corrija a palavra se o aluno errou"

// accentCost desempata o alinhamento a favor da palavra com o acento certo.
const accentCost = 0.1

// Align alinha a referência com o que foi lido, por distância de edição de
// palavras (PRD §5.5: comparar com o texto de referência). A troca entre
// palavras parecidas custa menos, para parear "pescava" com "pecava" e não
// com a palavra vizinha. O alinhamento é feito de trás para frente e
// invertido no fim, para que omissões e acréscimos em empate fiquem no fim do
// texto (onde a leitura parou), não no começo.
func Align(reference []string, read []RecognizedWord) []AlignedWord {
	n, m := len(reference), len(read)
	type word struct{ plain, spoken string }
	ref := make([]word, n)
	for i, w := range reference {
		ref[n-1-i] = word{foldWord(w), spokenWord(w)}
	}
	got := make([]word, m)
	for j, w := range read {
		got[m-1-j] = word{foldWord(w.Text), spokenWord(w.Text)}
	}
	cost := func(a, b word) float64 {
		switch {
		case a.spoken == b.spoken:
			return 0
		case a.plain == b.plain:
			return accentCost
		}
		return 1 + 0.5*(1-similarity(a.plain, b.plain))
	}
	dp := make([][]float64, n+1)
	for i := range dp {
		dp[i] = make([]float64, m+1)
		dp[i][0] = float64(i)
	}
	for j := 0; j <= m; j++ {
		dp[0][j] = float64(j)
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			dp[i][j] = math.Min(dp[i-1][j-1]+cost(ref[i-1], got[j-1]), math.Min(dp[i-1][j]+1, dp[i][j-1]+1))
		}
	}
	const eps = 1e-9
	var out []AlignedWord
	i, j := n, m
	for i > 0 || j > 0 {
		// Índices nas listas originais (que não estão invertidas).
		ri, rj := n-i, m-j
		switch {
		case i > 0 && j > 0 && math.Abs(dp[i][j]-(dp[i-1][j-1]+cost(ref[i-1], got[j-1]))) < eps:
			w := read[rj]
			op := OpSubstitution
			if ref[i-1].plain == got[j-1].plain {
				op = OpCorrect
			}
			out = append(out, AlignedWord{Op: op, Ref: reference[ri], Read: w.Text, Start: w.Start, End: w.End, Confidence: w.Confidence, LowRec: w.Confidence < LowRecognition,
				Accent: op == OpCorrect && ref[i-1].spoken != got[j-1].spoken})
			i, j = i-1, j-1
		case i > 0 && math.Abs(dp[i][j]-(dp[i-1][j]+1)) < eps:
			out = append(out, AlignedWord{Op: OpOmission, Ref: reference[ri]})
			i--
		default:
			w := read[rj]
			out = append(out, AlignedWord{Op: OpInsertion, Read: w.Text, Start: w.Start, End: w.End, Confidence: w.Confidence, LowRec: w.Confidence < LowRecognition})
			j--
		}
	}
	classifyInsertions(out)
	return out
}

// similarity é 1 − distância de edição por caractere / maior tamanho.
func similarity(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 && len(rb) == 0 {
		return 1
	}
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			cur[j] = min(prev[j-1]+c, prev[j]+1, cur[j-1]+1)
		}
		prev, cur = cur, prev
	}
	return 1 - float64(prev[len(rb)])/float64(max(len(ra), len(rb)))
}

// ReadingMetrics são os indicadores de uma parte (PRD §5.4).
type ReadingMetrics struct {
	TotalWords      int // palavras da referência alcançadas
	Correct         int
	Omissions       int
	Substitutions   int
	Insertions      int
	Unrecognized    int
	Repetitions     int
	SelfCorrections int
	Confidence      *ReadingConfidence // nil sem reconhecimento automático
	AccentDoubts    int                // contadas em Correct até o professor conferir
	DurationSeconds float64
	WCPM            float64 // palavras corretas por minuto
	Accuracy        float64 // 0..1
	Prosody         ProsodyEstimate
	NeedsReview     bool
	ReviewReasons   []string
}

// ProsodyEstimate é a expressividade estimada pelos tempos (D-12).
type ProsodyEstimate struct {
	Score             float64 // 0..1
	Label             string  // baixa, media, boa
	PunctuationPauses float64 // fração das pontuações respeitadas com pausa
	LongMidPauses     int     // pausas longas no meio da frase
	Adjusted          bool    // Label definido pelo professor
}

// Measure calcula os indicadores de uma parte. timed=true conta só os
// primeiros 60 s (teste de fluência). As omissões depois do último ponto
// alcançado não contam: o aluno pode não terminar o texto no tempo.
func Measure(reference []string, read []RecognizedWord, timed bool, audioSeconds float64) ReadingMetrics {
	read = withinTime(read, timed)
	al := reached(Align(reference, read))
	var m ReadingMetrics
	m.tally(al)
	if len(read) > 0 {
		m.DurationSeconds = read[len(read)-1].End - read[0].Start
	}
	if m.DurationSeconds <= 0 {
		m.DurationSeconds = audioSeconds
	}
	if timed && m.DurationSeconds > TestPartSeconds {
		m.DurationSeconds = TestPartSeconds
	}
	m.rates()
	m.Prosody = estimateProsody(al)
	conf := assessConfidence(al)
	m.Confidence = &conf
	switch {
	case len(read) == 0:
		m.NeedsReview, m.ReviewReasons = true, append(m.ReviewReasons, "nenhuma palavra reconhecida: confira a gravação")
	case audioSeconds > 0 && audioSeconds < 3:
		m.NeedsReview, m.ReviewReasons = true, append(m.ReviewReasons, "gravação curta demais")
	}
	if m.TotalWords > 0 && float64(m.Unrecognized)/float64(m.TotalWords) > 0.15 {
		m.NeedsReview, m.ReviewReasons = true, append(m.ReviewReasons, "muitas palavras com reconhecimento duvidoso")
	}
	if m.AccentDoubts > 0 {
		m.NeedsReview, m.ReviewReasons = true, append(m.ReviewReasons, accentReason)
	}
	return m
}

// estimateProsody: pausa de pelo menos 0,25 s depois de pontuação conta como
// respeitada; pausa de mais de 0,8 s no meio da frase é pausa longa.
func estimateProsody(al []AlignedWord) ProsodyEstimate {
	var punct, respected, mid, gaps int
	for k := 0; k+1 < len(al); k++ {
		a, b := al[k], al[k+1]
		if a.Read == "" || b.Read == "" {
			continue
		}
		gap := b.Start - a.End
		gaps++
		if strings.ContainsAny(a.Ref, ".,;:!?") {
			punct++
			if gap >= 0.25 {
				respected++
			}
		} else if midPhrasePause(a, b) {
			mid++
		}
	}
	p := ProsodyEstimate{LongMidPauses: mid}
	if gaps == 0 {
		p.Label = "indefinida"
		return p
	}
	pr := 1.0
	if punct > 0 {
		pr = float64(respected) / float64(punct)
	}
	p.PunctuationPauses = math.Round(pr*100) / 100
	midRate := float64(mid) / float64(gaps)
	p.Score = math.Round((0.5*pr+0.5*math.Max(0, 1-midRate*4))*100) / 100
	switch {
	case p.Score >= 0.75:
		p.Label = "boa"
	case p.Score >= 0.45:
		p.Label = "media"
	default:
		p.Label = "baixa"
	}
	return p
}

// ------------------------------------------------------ perfil CAEd ----

// ReaderProfile é o perfil de leitor (D-04).
type ReaderProfile string

const (
	PreReader1     ReaderProfile = "pre_leitor_1"
	PreReader2     ReaderProfile = "pre_leitor_2"
	PreReader3     ReaderProfile = "pre_leitor_3"
	PreReader4     ReaderProfile = "pre_leitor_4"
	ReaderBeginner ReaderProfile = "leitor_iniciante"
	ReaderFluent   ReaderProfile = "leitor_fluente"
)

// ProfileLabels são os rótulos dos perfis.
var ProfileLabels = map[ReaderProfile]string{
	PreReader1: "Pré-leitor 1", PreReader2: "Pré-leitor 2", PreReader3: "Pré-leitor 3", PreReader4: "Pré-leitor 4",
	ReaderBeginner: "Leitor iniciante", ReaderFluent: "Leitor fluente",
}

// ProfileScale é a tabela de cortes, versionada (PRD §7.9 por analogia).
type ProfileScale struct {
	Version           string
	Source            string
	MinBeginnerWords  int
	MinBeginnerPseudo int
	FluentWCPM        float64 // acima disso (estrito)
	FluentAccuracy    float64 // acima disso (estrito)
}

// CAEdScale2023 são os cortes do 2º ano (SME Curitiba 2023, adaptada do
// CAEd/PARC). PROVISÓRIA: confirmar com o CAEd ou rede parceira (D-04).
var CAEdScale2023 = ProfileScale{Version: "caed-2023", Source: "SME Curitiba (2023), adaptado de PARC – CAEd/UFJF",
	MinBeginnerWords: 11, MinBeginnerPseudo: 6, FluentWCPM: 65, FluentAccuracy: 0.90}

// ProfileAppliesTo diz se o perfil vale para a série (D-05: só o 2º ano tem cortes públicos).
func ProfileAppliesTo(g Grade) bool { return g == "EF2" }

// SuggestProfile sugere o perfil a partir das três partes. Pré-leitor 1 a 3
// são qualitativos: o sistema sugere e o professor confirma (needsConfirm).
func SuggestProfile(s ProfileScale, words, pseudo, text ReadingMetrics) (p ReaderProfile, needsConfirm bool) {
	switch {
	case text.WCPM > s.FluentWCPM && text.Accuracy > s.FluentAccuracy:
		return ReaderFluent, false
	case words.Correct >= s.MinBeginnerWords && pseudo.Correct >= s.MinBeginnerPseudo:
		return ReaderBeginner, false
	case words.Correct > 0 || pseudo.Correct > 0:
		return PreReader4, true
	default:
		return PreReader1, true
	}
}
