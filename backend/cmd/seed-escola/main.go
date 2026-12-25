// Comando seed-escola monta os dados de Letramento das turmas de um professor
// (demonstração, ano de 2026):
//   - Fluência: três avaliações de leitura (março, agosto, novembro) do 1º ao
//     5º ano; do 6º ano em diante, só os dois alunos em acompanhamento leem,
//     a partir de agosto (D-05).
//   - Produção textual e redação ENEM corrigidas, com alunos ótimos, bons,
//     regulares e ruins, trajetórias de melhora, queda e falta, e redações
//     ENEM do 9º ano entregues e ainda sem correção (writing.go).
//
// As métricas não são inventadas: o comando gera as palavras "lidas" (com
// tempo, trocas, omissões, repetições e pausas) a partir do perfil de cada
// aluno, e quem calcula palavras corretas por minuto, precisão e prosódia é o
// próprio domínio (literacy.Measure), como numa leitura real. O áudio é voz
// sintética do macOS (say), só para o professor ter o que ouvir.
//
// Uso, em backend/ (MONGO_URI e MONGO_DB do ambiente ou do .env):
//
//	go run ./cmd/seed-escola --teacher ana@escola.didax
//	go run ./cmd/seed-escola --remove
package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/config"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

const prefix = "seedflu_"

// rounds são as três avaliações do ano.
var rounds = []time.Time{
	time.Date(2026, 3, 16, 9, 0, 0, 0, time.Local),
	time.Date(2026, 8, 10, 9, 0, 0, 0, time.Local),
	time.Date(2026, 11, 23, 9, 0, 0, 0, time.Local),
}

// profile é o leitor ao longo do ano: alvo de palavras corretas por minuto e
// precisão em cada rodada (0 = faltou), fluidez da leitura (0 a 1: pausas na
// pontuação, poucas pausas no meio da frase) e acertos de compreensão (de 2).
type profile struct {
	wcpm    [3]float64
	acc     [3]float64
	flow    float64
	compreh [3]int
}

// Por turma, na ordem do usuarios.csv: um acima do esperado, dois na média,
// um com dificuldade que melhora com o acompanhamento e um estagnado.
// Faixas de referência (provisórias, a confirmar com a pedagogia): 1º ano
// termina entre 30 e 60; 5º ano por volta de 100; 9º ano, 130; EM, 140 a 170.
var profiles = map[lit.Grade][]profile{
	"EF1": {
		{wcpm: [3]float64{22, 41, 58}, acc: [3]float64{.88, .93, .96}, flow: .7, compreh: [3]int{2, 2, 2}},
		{wcpm: [3]float64{12, 28, 44}, acc: [3]float64{.80, .88, .93}, flow: .5, compreh: [3]int{1, 2, 2}},
		{wcpm: [3]float64{15, 30, 47}, acc: [3]float64{.82, .90, .94}, flow: .55, compreh: [3]int{1, 2, 2}},
		{wcpm: [3]float64{6, 14, 29}, acc: [3]float64{.62, .75, .86}, flow: .25, compreh: [3]int{0, 1, 2}},
		{wcpm: [3]float64{4, 7, 11}, acc: [3]float64{.55, .60, .66}, flow: .15, compreh: [3]int{0, 1, 1}},
	},
	"EF5": {
		{wcpm: [3]float64{112, 121, 130}, acc: [3]float64{.97, .98, .98}, flow: .9, compreh: [3]int{2, 2, 2}},
		{wcpm: [3]float64{88, 96, 104}, acc: [3]float64{.93, .95, .96}, flow: .7, compreh: [3]int{2, 1, 2}},
		{wcpm: [3]float64{82, 0, 99}, acc: [3]float64{.92, 0, .95}, flow: .65, compreh: [3]int{1, 0, 2}},
		{wcpm: [3]float64{58, 70, 84}, acc: [3]float64{.85, .89, .92}, flow: .4, compreh: [3]int{1, 1, 2}},
		{wcpm: [3]float64{52, 54, 57}, acc: [3]float64{.82, .83, .84}, flow: .3, compreh: [3]int{1, 0, 1}},
	},
	"EF9": {
		{wcpm: [3]float64{150, 158, 164}, acc: [3]float64{.98, .99, .99}, flow: .9, compreh: [3]int{2, 2, 2}},
		{wcpm: [3]float64{124, 131, 138}, acc: [3]float64{.95, .96, .97}, flow: .75, compreh: [3]int{2, 2, 2}},
		{wcpm: [3]float64{118, 126, 133}, acc: [3]float64{.95, .96, .97}, flow: .7, compreh: [3]int{1, 2, 2}},
		{wcpm: [3]float64{92, 104, 117}, acc: [3]float64{.90, .92, .94}, flow: .45, compreh: [3]int{1, 1, 2}},
		{wcpm: [3]float64{86, 88, 90}, acc: [3]float64{.88, .88, .89}, flow: .35, compreh: [3]int{1, 1, 1}},
	},
	"EM1": {
		{wcpm: [3]float64{158, 164, 171}, acc: [3]float64{.98, .99, .99}, flow: .9, compreh: [3]int{2, 2, 2}},
		{wcpm: [3]float64{136, 142, 149}, acc: [3]float64{.96, .97, .97}, flow: .75, compreh: [3]int{2, 2, 2}},
		{wcpm: [3]float64{128, 135, 141}, acc: [3]float64{.95, .96, .97}, flow: .7, compreh: [3]int{2, 1, 2}},
		{wcpm: [3]float64{104, 116, 128}, acc: [3]float64{.92, .94, .95}, flow: .5, compreh: [3]int{1, 2, 2}},
		{wcpm: [3]float64{0, 96, 99}, acc: [3]float64{0, .90, .90}, flow: .35, compreh: [3]int{0, 1, 1}},
	},
	"EM3": {
		{wcpm: [3]float64{168, 172, 178}, acc: [3]float64{.99, .99, .99}, flow: .95, compreh: [3]int{2, 2, 2}},
		{wcpm: [3]float64{145, 150, 156}, acc: [3]float64{.97, .97, .98}, flow: .8, compreh: [3]int{2, 2, 2}},
		{wcpm: [3]float64{140, 146, 151}, acc: [3]float64{.96, .97, .97}, flow: .75, compreh: [3]int{2, 2, 1}},
		{wcpm: [3]float64{112, 123, 134}, acc: [3]float64{.93, .95, .96}, flow: .55, compreh: [3]int{1, 2, 2}},
		{wcpm: [3]float64{105, 106, 108}, acc: [3]float64{.91, .91, .92}, flow: .4, compreh: [3]int{1, 1, 1}},
	},
}

type classDoc struct {
	ID       string `bson:"_id"`
	Name     string `bson:"name"`
	Grade    string `bson:"grade"`
	Students []struct {
		ID   string `bson:"id"`
		Name string `bson:"name"`
	} `bson:"students"`
}

func main() {
	teacher := flag.String("teacher", "", "e-mail do professor das turmas")
	remove := flag.Bool("remove", false, "apaga os dados desta semente")
	audioDir := flag.String("audio-dir", "data/literacy-reading-audio", "pasta do áudio da leitura (a mesma da API)")
	noAudio := flag.Bool("no-audio", false, "não gera áudio sintético")
	flag.Parse()
	_ = config.LoadDotEnv(".env", "../.env")
	uri, dbName := os.Getenv("MONGO_URI"), os.Getenv("MONGO_DB")
	if uri == "" || dbName == "" || (*teacher == "" && !*remove) {
		fmt.Fprintln(os.Stderr, "uso: go run ./cmd/seed-escola --teacher prof@escola | --remove")
		os.Exit(2)
	}
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, uri, dbName)
	must(err)
	if *remove {
		for _, c := range []string{"reading_texts", "reading_activities", "reading_attempts", "writing_prompts", "literacy_activities", "writing_submissions", "writing_versions", "assessment_results"} {
			res, err := raw.Collection(c).DeleteMany(ctx, bson.M{"_id": bson.M{"$regex": "^" + prefix}})
			must(err)
			fmt.Printf("%s: %d apagados\n", c, res.DeletedCount)
		}
		matches, _ := filepath.Glob(filepath.Join(*audioDir, "literacy-reading", "*", prefix+"*"))
		for _, m := range matches {
			_ = os.RemoveAll(m)
		}
		fmt.Printf("áudios: %d pastas apagadas\n", len(matches))
		return
	}

	var prof struct {
		ID       string `bson:"_id"`
		TenantID string `bson:"tenant_id"`
	}
	must(raw.Collection("users").FindOne(ctx, bson.M{"email": *teacher}).Decode(&prof))
	repo := mongoadapter.NewRepo(raw)
	var store *localstore.LocalStorage
	if !*noAudio {
		store, err = localstore.NewLocalStorage(*audioDir)
		must(err)
	}
	defaults := map[string]*lit.ReadingText{}
	for _, t := range lit.DefaultReadingTexts(rounds[0]) {
		defaults[strings.TrimPrefix(t.ID, "rtx_didax_")] = t
	}

	classes := teacherClasses(ctx, repo, prof.TenantID, prof.ID)
	attempts, audios := 0, 0
	for _, cls := range classes {
		grade, ok := lit.ParseGrade(cls.Grade)
		ps, has := profiles[grade]
		if !ok || !has || len(cls.Students) != len(ps) {
			fmt.Printf("pulando %q (%s, %d alunos)\n", cls.Name, cls.Grade, len(cls.Students))
			continue
		}
		// D-05: do 6º ano em diante a leitura oral é sob demanda: só os dois
		// alunos com dificuldade identificada leem, a partir de agosto.
		onDemand := grade.Stage() != lit.StageEFIniciais
		for r, st := range textsByGrade[grade] {
			if onDemand && r == 0 {
				continue
			}
			at := rounds[r]
			text := schoolText(ctx, repo, prof.TenantID, prof.ID, grade, st, defaults, at.AddDate(0, 0, -14))
			due := at.AddDate(0, 0, 7)
			act, err := lit.NewReadingActivity(fmt.Sprintf("%sra_%s_%d", prefix, cls.ID, r+1), prof.TenantID, prof.ID, text,
				lit.ReadingActivityInput{TextID: text.ID, Kind: lit.ReadingSimple, ClassIDs: []string{cls.ID}, DueAt: &due, Questions: st.questions}, at.AddDate(0, 0, -2))
			must(err)
			must(act.Publish(at))
			must(repo.InsertReadingActivity(ctx, act))
			for i, s := range cls.Students {
				p := ps[i]
				if p.wcpm[r] == 0 || onDemand && i < 3 {
					continue // faltou nesta rodada, ou não está no acompanhamento (D-05)
				}
				rng := rand.New(rand.NewSource(int64(len(cls.ID)*1000 + i*37 + r*7919)))
				readAt := at.Add(time.Duration(i*25+rng.Intn(20)) * time.Minute)
				att := lit.NewReadingAttempt(fmt.Sprintf("%srt_%s_%d_%d", prefix, cls.ID, r+1, i+1), prof.TenantID, act.ID, s.ID, s.Name, cls.ID, grade, readAt)
				flow := p.flow
				if p.wcpm[0] > 0 && p.wcpm[2] >= p.wcpm[0]*1.15 {
					flow = math.Min(0.95, flow+0.08*float64(r)) // quem avança ganha fluidez; o estagnado não
				}
				words := simulate(lit.TokenizeReference(act.Reference(lit.PartText)), p.wcpm[r], p.acc[r], flow, rng)
				secs := math.Min(lit.MaxRecordingSeconds, math.Ceil(words[len(words)-1].End+0.8))
				key := ""
				if store != nil {
					if data, ok := speak(words, secs); ok {
						key = fmt.Sprintf("literacy-reading/%s/%s/%s-au%d", prof.TenantID, att.ID, lit.PartText, i+1)
						must(store.Put(ctx, key, data, "audio/mp4"))
						audios++
					}
				}
				if key == "" {
					key = fmt.Sprintf("literacy-reading/%s/%s/sem-audio", prof.TenantID, att.ID)
				}
				_, err := att.RecordPart(act, lit.PartText, key, "audio/mp4", secs, readAt)
				must(err)
				must(att.Answer(act, answers(st.questions, p.compreh[r]), readAt))
				must(att.Submit(act, readAt))
				must(att.ApplyRecognition(act, lit.PartText, lit.Recognition{Model: "simulado", Words: words}, lit.DefaultConfidencePolicy, readAt.Add(2*time.Minute)))
				pub := at.AddDate(0, 0, 1+i%3) // publicada no mesmo mês da leitura
				must(att.Publish(prof.ID, pub))
				must(repo.InsertReadingAttempt(ctx, att))
				attempts++
				m := att.Parts[0].Metrics
				fmt.Printf("  %-14s %-22s r%d  %5.1f ppm  %3.0f%%  prosódia %-5s  compreensão %d/2\n", cls.Name, s.Name, r+1, m.WCPM, m.Accuracy*100, m.Prosody.Label, p.compreh[r])
			}
		}
	}
	published, pending := seedWriting(ctx, repo, prof.TenantID, prof.ID, classes)
	fmt.Printf("pronto: %d turmas, %d leituras publicadas, %d áudios, %d redações corrigidas, %d aguardando correção\n", len(classes), attempts, audios, published, pending)
}

// teacherClasses são as turmas ativas do professor, com os alunos.
// teacherClasses lê as turmas do professor com alunos matriculados. Os
// alunos vêm da matrícula (SPEC-025), pelo repositório.
func teacherClasses(ctx context.Context, repo *mongoadapter.Repo, tenant, teacherID string) []classDoc {
	list, err := repo.ListClasses(ctx, tenant, teacherID)
	must(err)
	var out []classDoc
	for _, c := range list {
		if len(c.Students) == 0 {
			continue
		}
		d := classDoc{ID: c.ID, Name: c.Name, Grade: c.Grade}
		for _, st := range c.Students {
			d.Students = append(d.Students, struct {
				ID   string `bson:"id"`
				Name string `bson:"name"`
			}{st.ID, st.Name})
		}
		out = append(out, d)
	}
	return out
}

// schoolText devolve o texto da rodada: o DIDAX da série ou um texto da escola.
func schoolText(ctx context.Context, repo *mongoadapter.Repo, tenant, by string, g lit.Grade, st seedText, defaults map[string]*lit.ReadingText, at time.Time) *lit.ReadingText {
	if st.content == "" {
		t, ok := defaults[st.slug]
		if !ok {
			panic("texto DIDAX não encontrado: " + st.slug)
		}
		return t
	}
	t := &lit.ReadingText{ID: prefix + "rtx_" + st.slug, TenantID: tenant, Title: st.title, Content: st.content, Author: "Equipe pedagógica da escola",
		Source: "Texto escrito para a avaliação de fluência", Genre: st.genre, Grade: g, Difficulty: "medio", WordCount: lit.WordCount(st.content), CreatedBy: by, CreatedAt: at}
	if err := repo.InsertReadingText(ctx, t); err != nil && !mongo.IsDuplicateKeyError(err) {
		must(err)
	}
	return t
}

// simulate gera as palavras reconhecidas de uma leitura com o alvo de palavras
// corretas por minuto e de precisão.
//   - Erros em quantidade exata, round((1−precisão)·palavras), em posições
//     sorteadas: troca (70%) ou omissão. Quem lê com pouca fluidez às vezes
//     repete a palavra (adição, que não conta como erro).
//   - Cada palavra tem o tempo natural de fala (pelo tamanho); só o leitor muito
//     rápido é comprimido. O resto do tempo vira pausa entre palavras: o leitor
//     lento faz pausas longas no meio da frase, como na decodificação real.
//   - A fluidez é a parcela das pontuações em que o aluno faz a pausa.
//   - A gravação para em 90 s, como no app.
func simulate(ref []string, wcpm, acc, flow float64, rng *rand.Rand) []lit.RecognizedWord {
	type tok struct {
		text  string
		punct bool
	}
	nErr := int(math.Round((1 - acc) * float64(len(ref))))
	wrong := map[int]bool{}
	for _, k := range rng.Perm(len(ref) - 1)[:min(nErr, len(ref)-1)] {
		wrong[k+1] = true // a primeira palavra sai certa: a leitura começou
	}
	var seq []tok
	for k, w := range ref {
		punct := strings.ContainsAny(w, ".,;:!?")
		clean := strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
		if wrong[k] {
			if rng.Float64() < 0.7 {
				seq = append(seq, tok{text: misread(clean, rng), punct: punct})
			} else if punct && len(seq) > 0 {
				seq[len(seq)-1].punct = true // omitiu, mas a pausa da frase continua
			}
			continue
		}
		seq = append(seq, tok{text: clean, punct: punct})
		if flow < 0.4 && rng.Float64() < 0.04 {
			seq = append(seq, tok{text: clean}) // repetiu a palavra
		}
	}
	total := float64(len(ref)-nErr) / wcpm * 60 // duração para chegar ao alvo
	speak := make([]float64, len(seq))
	sum := 0.0
	for k, t := range seq {
		speak[k] = 0.12 + 0.065*float64(len([]rune(t.text)))
		sum += speak[k]
	}
	if limit := total * 0.82; sum > limit { // leitor rápido: fala mais depressa
		for k := range speak {
			speak[k] *= limit / sum
		}
		sum = limit
	}
	// Pausas: na pontuação, 0,3 a 0,6 s se respeitou (chance = fluidez), senão
	// 0,05 a 0,2 s; o que sobra se divide entre as outras palavras.
	gaps := make([]float64, len(seq))
	used, free := 0.0, 0.0
	weights := make([]float64, len(seq))
	var puncts []int
	for k, t := range seq[:len(seq)-1] {
		if t.punct {
			puncts = append(puncts, k)
		}
	}
	respect := map[int]bool{}
	for j, i := range rng.Perm(len(puncts)) {
		if float64(j) < math.Round(flow*float64(len(puncts))) {
			respect[puncts[i]] = true
		}
	}
	for k, t := range seq {
		if k == len(seq)-1 {
			break
		}
		if t.punct {
			if respect[k] {
				gaps[k] = 0.3 + rng.Float64()*0.3
			} else {
				gaps[k] = 0.05 + rng.Float64()*0.15
			}
			used += gaps[k]
		} else {
			weights[k] = 0.4 + rng.Float64()*1.2
			free += weights[k]
		}
	}
	rest := math.Max(0, total-sum-used)
	for k := range seq {
		if weights[k] > 0 && free > 0 {
			gaps[k] = rest * weights[k] / free
		}
	}
	var out []lit.RecognizedWord
	clock := 0.4
	for k, t := range seq {
		if clock+speak[k] > lit.MaxRecordingSeconds-1 {
			break
		}
		out = append(out, lit.RecognizedWord{Text: t.text, Start: round2(clock), End: round2(clock + speak[k]), Confidence: round2(0.82 + rng.Float64()*0.16)})
		clock += speak[k] + gaps[k]
	}
	return out
}

// misread troca a palavra por uma leitura errada parecida (sílaba trocada ou
// perdida), sempre diferente da original.
func misread(w string, rng *rand.Rand) string {
	r := []rune(strings.ToLower(w))
	switch {
	case len(r) <= 2:
		swap := map[string]string{"o": "a", "a": "o", "e": "é", "de": "da", "da": "de", "do": "de", "um": "uma", "no": "na", "na": "no", "em": "no", "se": "si"}
		if s, ok := swap[string(r)]; ok {
			return s
		}
		return string(r) + "s"
	case len(r) >= 5 && rng.Float64() < 0.5:
		i := 1 + rng.Intn(len(r)-3)
		return string(append(append([]rune{}, r[:i]...), r[i+1:]...))
	default:
		i := rng.Intn(len(r) - 1)
		r[i], r[i+1] = r[i+1], r[i]
		if string(r) == strings.ToLower(w) {
			return string(r) + "s"
		}
		return string(r)
	}
}

// answers marca `right` respostas certas (das primeiras para as últimas).
func answers(qs []lit.ReadingQuestion, right int) []lit.ReadingAnswer {
	var out []lit.ReadingAnswer
	for k, q := range qs {
		choice := q.Answer
		if k >= right {
			choice = (q.Answer + 1) % len(q.Choices)
		}
		c := choice
		out = append(out, lit.ReadingAnswer{QuestionID: q.ID, Choice: &c})
	}
	return out
}

// speak gera o áudio (voz sintética) com as palavras lidas e as mesmas pausas
// da leitura medida ([[slnc ms]] do say), para a gravação durar o que a
// leitura durou.
func speak(words []lit.RecognizedWord, _ float64) ([]byte, bool) {
	dir, err := os.MkdirTemp("", "seedflu")
	if err != nil {
		return nil, false
	}
	defer os.RemoveAll(dir)
	var b strings.Builder
	spoken := 0.0
	fmt.Fprintf(&b, "[[slnc %d]] ", int(words[0].Start*1000))
	for k, w := range words {
		b.WriteString(w.Text)
		b.WriteString(" ")
		spoken += w.End - w.Start
		if k+1 < len(words) {
			if gap := words[k+1].Start - w.End; gap > 0.05 {
				fmt.Fprintf(&b, "[[slnc %d]] ", int(gap*1000))
			}
		}
	}
	// Ritmo da fala de cada palavra (sem as pausas), entre 90 e 260 palavras/min.
	rate := int(math.Min(260, math.Max(90, float64(len(words))/(spoken/60))))
	aiff, m4a := filepath.Join(dir, "a.aiff"), filepath.Join(dir, "a.m4a")
	if exec.Command("say", "-v", "Luciana", "-r", fmt.Sprint(rate), "-o", aiff, b.String()).Run() != nil {
		return nil, false
	}
	if exec.Command("afconvert", "-f", "m4af", "-d", "aac", aiff, m4a).Run() != nil {
		return nil, false
	}
	data, err := os.ReadFile(m4a)
	return data, err == nil
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func must(err error) {
	if err != nil {
		panic(err)
	}
}
