// Command seed-letramento popula dados de demonstração do Letramento para um
// professor: uma turma de 5º ano com 5 alunos, produções corrigidas e
// publicadas (out, nov, dez) e leituras em voz alta publicadas (nov, dez).
//
// Lê MONGO_URI e MONGO_DB do backend/.env (como a API). Uso, em backend/:
//
//	go run ./cmd/seed-letramento --teacher prof@escola.com.br
//
// Idempotente: se a turma de demonstração já existir, não faz nada. Para
// desfazer: --remove (apaga só o que esta semente criou, prefixo "seedlit_").
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/config"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	stud "github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const prefix = "seedlit_"

const text = "Era uma vez um menino que morava perto do rio. Ele gostava de pescar com o avô todo domingo de manhã, quando o sol ainda estava baixo e a água fria. Um dia, encontrou uma garrafa com um bilhete dentro."

type student struct {
	id, name string
	// levels por produção (out, nov, dez): critério → nível; "" = não entregou.
	levels []map[string]string
	// leituras (nov, dez): palavras corretas por minuto e precisão.
	reading [][2]float64
}

func all(level string) map[string]string { return map[string]string{"*": level} }

func main() {
	teacher := flag.String("teacher", "", "e-mail do professor que vai ver os dados")
	remove := flag.Bool("remove", false, "apaga os dados desta semente")
	studentEmail := flag.String("student", "", "e-mail de um aluno real para pôr em todas as situações (rode em backend/)")
	enemPending := flag.Bool("enem-pending", false, "entrega o simulado aberto em nome de dois alunos de demonstração (para corrigir na Redação ENEM)")
	assets := flag.String("assets", "", "pasta com garrafa-1.png, garrafa-2.png, carta.pdf, enem-1.png, enem-2.png, leitura-nov.m4a, leitura-dez.m4a")
	flag.Parse()
	_ = config.LoadDotEnv(".env", "../.env")
	uri, db := os.Getenv("MONGO_URI"), os.Getenv("MONGO_DB")
	if uri == "" || db == "" || (*teacher == "" && !*remove) {
		fmt.Fprintln(os.Stderr, "uso: go run ./cmd/seed-letramento --teacher prof@escola (MONGO_URI e MONGO_DB do .env)")
		os.Exit(2)
	}
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, uri, db)
	must(err)
	if *remove {
		for _, coll := range []string{"classes", "students", "enrollments", "writing_prompts", "literacy_activities", "writing_submissions", "writing_versions",
			"assessment_results", "reading_activities", "reading_attempts", "pedagogical_interventions"} {
			res, err := raw.Collection(coll).DeleteMany(ctx, bson.M{"_id": bson.M{"$regex": "^" + prefix}})
			must(err)
			if res.DeletedCount > 0 {
				fmt.Printf("%s: %d apagados\n", coll, res.DeletedCount)
			}
		}
		res, err := raw.Collection("pedagogical_interventions").DeleteMany(ctx, bson.M{"class_id": bson.M{"$regex": "^" + prefix}})
		must(err)
		fmt.Printf("intervenções da turma de demonstração: %d apagadas\n", res.DeletedCount)
		return
	}
	repo := mongoadapter.NewRepo(raw)
	must(repo.EnsureIndexes(ctx))

	prof, err := repo.FindUserByEmail(ctx, *teacher)
	must(err)
	tenant := prof.TenantID
	// A escola precisa do módulo contratado e da flag ligada para ver o Letramento.
	sc, err := repo.FindSchool(ctx, tenant)
	must(err)
	changed := false
	if !sc.HasModule(school.ModuleProducaoTextual) {
		must(sc.SetModules(school.WithFluency(sc.Modules)))
		changed = true
	}
	if !sc.LiteracyWritingOn() {
		must(sc.SetLiteracyWriting(true))
		changed = true
	}
	if changed {
		must(repo.UpdateSchool(ctx, sc))
		fmt.Printf("escola %s: módulo Letramento e flag ligados\n", sc.Name)
	}

	now := time.Now()
	if _, err := repo.FindClassByID(ctx, tenant, prefix+"cls_5a"); err == nil {
		fmt.Println("turma de 5º ano já existe; pulando")
	} else {
		seedFifth(ctx, repo, tenant, prof, now)
	}
	if _, err := repo.FindClassByID(ctx, tenant, prefix+"cls_3em"); err == nil {
		fmt.Println("turma de redação ENEM já existe; pulando")
	} else {
		seedEnem(ctx, repo, tenant, prof, now)
	}
	if *enemPending {
		seedEnemPending(ctx, repo, tenant)
	}
	if *studentEmail != "" {
		st, err := repo.FindUserByEmail(ctx, *studentEmail)
		must(err)
		seedStudent(ctx, repo, raw, prof, st, *assets)
	}
}

func seedFifth(ctx context.Context, repo *mongoadapter.Repo, tenant string, prof *identity.User, now time.Time) {
	clsID := prefix + "cls_5a"
	students := []student{
		{prefix + "al_alice", "Alice Martins",
			[]map[string]string{all(literacy.LevelEmDesenvolvimento), all(literacy.LevelAdequado), all(literacy.LevelAvancado)},
			[][2]float64{{92, 0.95}, {104, 0.97}}},
		{prefix + "al_bruno", "Bruno Costa",
			[]map[string]string{all(literacy.LevelInicial), all(literacy.LevelInicial), all(literacy.LevelInicial)},
			[][2]float64{{48, 0.82}, {55, 0.85}}},
		{prefix + "al_carla", "Carla Mendes",
			[]map[string]string{all(literacy.LevelAdequado), all(literacy.LevelAdequado), all(literacy.LevelEmDesenvolvimento)},
			[][2]float64{{88, 0.93}, {86, 0.92}}},
		{prefix + "al_davi", "Davi Rocha",
			[]map[string]string{
				{"*": literacy.LevelAdequado, "coesao": literacy.LevelInicial, "ortografia_gramatica": literacy.LevelInicial},
				{"*": literacy.LevelAdequado, "coesao": literacy.LevelInicial, "ortografia_gramatica": literacy.LevelEmDesenvolvimento},
				{"*": literacy.LevelAdequado, "coesao": literacy.LevelEmDesenvolvimento, "ortografia_gramatica": literacy.LevelEmDesenvolvimento},
			},
			[][2]float64{{79, 0.91}, {84, 0.93}}},
		{prefix + "al_elisa", "Elisa Prado",
			[]map[string]string{nil, all(literacy.LevelEmDesenvolvimento), nil},
			[][2]float64{{61, 0.78}, {66, 0.81}}},
	}

	cls := &classroom.Class{ID: clsID, TenantID: tenant, Name: "5º A · Letramento (demonstração)", Grade: "5º ano",
		SchoolYear: classroom.YearOf(now),
		Teachers:   []classroom.Assignment{{TeacherID: prof.ID, Subject: "Língua Portuguesa"}}}
	roster := []rosterEntry{}
	for _, s := range students {
		roster = append(roster, rosterEntry{s.id, s.name})
	}
	must(repo.InsertClass(ctx, cls))
	enrollAll(ctx, repo, cls, roster, now)

	r := literacy.DefaultRubrics(now)[1] // narrativa, anos iniciais (a mesma semeada pela API)
	n := 0
	id := func(p string) string { n++; return fmt.Sprintf("%s%s_%d", prefix, p, n) }
	months := []time.Time{
		time.Date(now.Year(), 10, 14, 13, 0, 0, 0, time.Local),
		time.Date(now.Year(), 11, 11, 13, 0, 0, 0, time.Local),
		time.Date(now.Year(), 12, 2, 13, 0, 0, 0, time.Local),
	}
	titles := []string{"Meu bairro", "Um domingo no rio", "A garrafa misteriosa"}
	results := 0
	for i, at := range months {
		p, err := literacy.NewPrompt(id("wpr"), tenant, prof.ID, literacy.PromptInput{Title: titles[i], Grade: "EF5", Genre: literacy.GenreRelato, RubricID: r.RubricID}, literacy.OriginManual, at)
		must(err)
		must(p.Approve(r, at))
		must(repo.InsertPrompt(ctx, p))
		a, err := literacy.NewActivity(id("lac"), tenant, prof.ID, p, r, literacy.ActivityInput{ClassIDs: []string{cls.ID}}, at)
		must(err)
		must(a.Publish(at))
		must(repo.InsertActivity(ctx, a))
		for _, s := range students {
			lv := s.levels[i]
			if lv == nil {
				continue
			}
			sub := literacy.NewSubmission(id("wsb"), tenant, a.ID, s.id, s.name, cls.ID, at)
			must(sub.SaveDraft(text, sub.DraftVersion, at))
			v, err := sub.Submit(id("wvr"), false, at)
			must(err)
			sub.MarkStatus(literacy.SubmissionCompleted, "", at)
			must(repo.InsertWritingSubmission(ctx, sub))
			must(repo.InsertWritingVersion(ctx, v))
			ev := literacy.Evaluation{Strengths: []string{"Começo claro e personagens bem apresentados"}}
			for _, c := range r.Criteria {
				level := lv[c.Key]
				if level == "" {
					level = lv["*"]
				}
				ev.Criteria = append(ev.Criteria, literacy.CriterionResult{Key: c.Key, LevelCode: level, Confidence: 0.9,
					Evidence: []literacy.Evidence{{Quote: "menino que morava perto do rio", Comment: "trecho usado como evidência (dado de demonstração)"}}})
			}
			ev, err = literacy.BuildEvaluation(r, text, ev)
			must(err)
			res, err := literacy.NewAssessment(id("asr"), sub, v, r, ev, literacy.ModelMetadata{Model: "semente-demonstracao"}, at)
			must(err)
			must(res.Publish(prof.ID, at.Add(2*time.Hour)))
			must(repo.InsertLiteracyResult(ctx, res))
			results++
		}
	}

	// Leituras em voz alta publicadas (nov e dez), com um texto DIDAX do 5º ano.
	var txt *literacy.ReadingText
	for _, t := range literacy.DefaultReadingTexts(now) {
		if t.Grade == "EF5" {
			txt = t
			break
		}
	}
	readings := 0
	if txt != nil {
		for i, at := range months[1:] {
			ra, err := literacy.NewReadingActivity(id("rac"), tenant, prof.ID, txt, literacy.ReadingActivityInput{TextID: txt.ID, Kind: literacy.ReadingSimple, ClassIDs: []string{cls.ID}}, at)
			must(err)
			must(ra.Publish(at))
			must(repo.InsertReadingActivity(ctx, ra))
			for _, s := range students {
				m := s.reading[i]
				pub := at.Add(3 * time.Hour)
				words := 120
				correct := int(float64(words) * m[1])
				att := literacy.NewReadingAttempt(id("rat"), tenant, ra.ID, s.id, s.name, cls.ID, "EF5", at)
				label := "media"
				if m[1] >= 0.93 {
					label = "boa"
				} else if m[1] < 0.85 {
					label = "baixa"
				}
				att.Parts = []literacy.ReadingPartResult{{Part: literacy.PartText, AudioSeconds: 90, Metrics: &literacy.ReadingMetrics{
					TotalWords: words, Correct: correct, Substitutions: words - correct, DurationSeconds: 90, WCPM: m[0], Accuracy: m[1],
					Prosody: literacy.ProsodyEstimate{Score: m[1] - 0.1, Label: label}}}}
				att.Status, att.PublishedAt, att.UpdatedAt = literacy.ReadingPublished, &pub, pub
				must(repo.InsertReadingAttempt(ctx, att))
				readings++
			}
		}
	}
	fmt.Printf("pronto: turma %q (%d alunos) para %s · %d correções e %d leituras publicadas\n", cls.Name, len(students), prof.Email, results, readings)
}

// seedEnem: turma de 3ª série com três simulados ENEM corrigidos e publicados
// (out, nov, dez) e um simulado aberto, para a seção Redação ENEM.
func seedEnem(ctx context.Context, repo *mongoadapter.Repo, tenant string, prof *identity.User, now time.Time) {
	type enemStudent struct {
		id, name string
		levels   [][]int // por simulado: nível 0–5 de c1..c5; nil = não entregou
	}
	students := []enemStudent{
		{prefix + "al_gabriel", "Gabriel Souza", [][]int{{3, 3, 2, 3, 2}, {4, 3, 3, 4, 3}, {4, 4, 4, 4, 4}}},
		{prefix + "al_helena", "Helena Dias", [][]int{{4, 4, 4, 4, 4}, {5, 4, 4, 5, 4}, {5, 5, 4, 5, 5}}},
		{prefix + "al_igor", "Igor Lima", [][]int{{2, 2, 2, 2, 1}, {2, 2, 2, 2, 1}, {3, 2, 2, 2, 1}}},
		{prefix + "al_julia", "Júlia Nunes", [][]int{{4, 3, 3, 3, 3}, {3, 3, 3, 3, 2}, {3, 3, 2, 3, 2}}},
		{prefix + "al_kaua", "Kauã Ribeiro", [][]int{nil, nil, nil}},
	}
	cls := &classroom.Class{ID: prefix + "cls_3em", TenantID: tenant, Name: "3ª série · Redação ENEM (demonstração)", Grade: "3ª série do Ensino Médio",
		SchoolYear: classroom.YearOf(now), Teachers: []classroom.Assignment{{TeacherID: prof.ID, Subject: "Língua Portuguesa"}}}
	roster := []rosterEntry{}
	for _, s := range students {
		roster = append(roster, rosterEntry{s.id, s.name})
	}
	must(repo.InsertClass(ctx, cls))
	enrollAll(ctx, repo, cls, roster, now)
	r := literacy.DefaultENEMRubric(now)
	n := 0
	id := func(p string) string { n++; return fmt.Sprintf("%senem_%s_%d", prefix, p, n) }
	essay := "O uso excessivo de telas entre os jovens brasileiros é um problema que afeta o sono, a atenção e a convivência. Para enfrentá-lo, escola, família e poder público precisam agir juntos."
	dates := []time.Time{
		time.Date(now.Year(), 10, 21, 9, 0, 0, 0, time.Local),
		time.Date(now.Year(), 11, 18, 9, 0, 0, 0, time.Local),
		time.Date(now.Year(), 12, 3, 9, 0, 0, 0, time.Local),
	}
	titles := []string{"Simulado 1 · Telas e juventude", "Simulado 2 · Mobilidade urbana", "Simulado 3 · Desperdício de alimentos"}
	results := 0
	newActivity := func(title string, at time.Time, due *time.Time) *literacy.Activity {
		p, err := literacy.NewPrompt(id("wpr"), tenant, prof.ID, literacy.PromptInput{Title: title, Grade: "EM3", Genre: literacy.GenreDissertativoArg, RubricID: r.RubricID}, literacy.OriginManual, at)
		must(err)
		must(p.Approve(r, at))
		must(repo.InsertPrompt(ctx, p))
		a, err := literacy.NewActivity(id("lac"), tenant, prof.ID, p, r, literacy.ActivityInput{ClassIDs: []string{cls.ID}, TimeLimitMinutes: 90, DueAt: due}, at)
		must(err)
		must(a.Publish(at))
		return a
	}
	for i, at := range dates {
		a := newActivity(titles[i], at, nil)
		a.Status = literacy.ActivityClosed
		must(repo.InsertActivity(ctx, a))
		for _, s := range students {
			lv := s.levels[i]
			if lv == nil {
				continue
			}
			sub := literacy.NewSubmission(id("wsb"), tenant, a.ID, s.id, s.name, cls.ID, at)
			must(sub.SaveDraft(essay, sub.DraftVersion, at))
			v, err := sub.Submit(id("wvr"), false, at)
			must(err)
			sub.MarkStatus(literacy.SubmissionCompleted, "", at)
			must(repo.InsertWritingSubmission(ctx, sub))
			must(repo.InsertWritingVersion(ctx, v))
			ev := literacy.Evaluation{Strengths: []string{"Tese clara na introdução"}}
			for k, c := range r.Criteria {
				ev.Criteria = append(ev.Criteria, literacy.CriterionResult{Key: c.Key, LevelCode: fmt.Sprintf("n%d", lv[k]), Confidence: 0.9,
					Evidence: []literacy.Evidence{{Quote: "uso excessivo de telas", Comment: "trecho usado como evidência (dado de demonstração)"}}})
			}
			ev, err = literacy.BuildEvaluation(r, essay, ev)
			must(err)
			res, err := literacy.NewAssessment(id("asr"), sub, v, r, ev, literacy.ModelMetadata{Model: "semente-demonstracao"}, at)
			must(err)
			must(res.Publish(prof.ID, at.Add(26*time.Hour)))
			must(repo.InsertLiteracyResult(ctx, res))
			results++
		}
	}
	due := now.AddDate(0, 0, 7)
	must(repo.InsertActivity(ctx, newActivity("Simulado 4 · Saúde mental no trabalho", now, &due)))
	fmt.Printf("pronto: turma %q (%d alunos) · %d redações ENEM publicadas e 1 simulado aberto\n", cls.Name, len(students), results)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

// seedEnemPending entrega o simulado aberto (o mais recente da turma de
// redação ENEM) em nome de Gabriel e Helena, sem correção: ficam esperando o
// professor em Redação ENEM → Correções pendentes.
func seedEnemPending(ctx context.Context, repo *mongoadapter.Repo, tenant string) {
	acts, err := repo.ListActivities(ctx, tenant, ports.ActivityFilter{AnyClassIDs: []string{prefix + "cls_3em"}})
	must(err)
	var open *literacy.Activity
	for _, a := range acts {
		if a.Status == literacy.ActivityPublished && (open == nil || a.CreatedAt.After(open.CreatedAt)) && a.TimeLimitMinutes > 0 {
			open = a
		}
	}
	if open == nil {
		fmt.Println("nenhum simulado aberto na turma de redação ENEM")
		return
	}
	essays := map[string]string{
		prefix + "al_gabriel": "A saúde mental no trabalho ainda é tratada como assunto secundário no Brasil. Muitos trabalhadores enfrentam jornadas longas e metas abusivas, o que leva ao esgotamento. Em primeiro lugar, falta informação sobre o tema dentro das empresas. Além disso, o medo de perder o emprego faz o trabalhador esconder o sofrimento. Portanto, cabe ao Ministério do Trabalho, em parceria com as empresas, criar programas de acolhimento psicológico, para que o trabalhador tenha apoio antes de adoecer.",
		prefix + "al_helena":  "Segundo a Organização Mundial da Saúde, a depressão está entre as principais causas de afastamento do trabalho. Esse dado mostra que a saúde mental precisa ser prioridade. Primeiramente, a cultura da produtividade a qualquer custo transforma o cansaço em sinal de dedicação. Ademais, poucas empresas oferecem acompanhamento profissional. Dessa forma, o governo federal deve exigir, por meio de lei, que empresas de médio e grande porte mantenham um serviço de apoio psicológico, garantindo o bem-estar e a produtividade saudável.",
	}
	names := map[string]string{prefix + "al_gabriel": "Gabriel Souza", prefix + "al_helena": "Helena Dias"}
	now := time.Now()
	n := 0
	for sid, text := range essays {
		if _, err := repo.FindStudentWritingSubmission(ctx, tenant, open.ID, sid); err == nil {
			continue
		}
		sub := literacy.NewSubmission(prefix+"enem_pend_"+sid[len(prefix):], tenant, open.ID, sid, names[sid], prefix+"cls_3em", now.Add(-time.Hour))
		must(sub.SaveDraft(text, sub.DraftVersion, now.Add(-time.Hour)))
		v, err := sub.Submit(prefix+"enem_pend_v_"+sid[len(prefix):], false, now.Add(-30*time.Minute))
		must(err)
		must(repo.InsertWritingSubmission(ctx, sub))
		must(repo.InsertWritingVersion(ctx, v))
		n++
	}
	fmt.Printf("simulado %q: %d redações entregues esperando correção\n", open.Prompt.Title, n)
}

// enrollAll cadastra os alunos da turma e os matricula (SPEC-025: a turma não
// guarda a lista; a matrícula é a fonte).
// rosterEntry é um aluno do seed: o cadastro e a matrícula nascem dele
// (SPEC-025; a turma não guarda a lista).
type rosterEntry struct{ id, name string }

func enrollAll(ctx context.Context, repo *mongoadapter.Repo, cls *classroom.Class, roster []rosterEntry, now time.Time) {
	for _, st := range roster {
		s := &stud.Student{ID: st.id, TenantID: cls.TenantID, Name: st.name, Status: stud.StatusActive, CreatedAt: now, UpdatedAt: now}
		if err := repo.InsertStudent(ctx, s); err != nil && lessonplan.CodeOf(err) != lessonplan.CodeConflict {
			must(err)
		}
		e := &stud.Enrollment{ID: prefix + "enr_" + cls.ID + "_" + st.id, TenantID: cls.TenantID, StudentID: st.id, ClassID: cls.ID,
			SchoolYear: cls.Year(), Status: stud.EnrollmentActive, StartedAt: now}
		if err := repo.InsertEnrollment(ctx, e); err != nil && lessonplan.CodeOf(err) != lessonplan.CodeConflict {
			must(err)
		}
	}
}
