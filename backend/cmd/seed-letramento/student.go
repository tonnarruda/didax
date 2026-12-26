package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// seedStudent põe um aluno real nas situações que a tela do aluno precisa
// mostrar: corrigida, reescrita feita, reescrita disponível, manuscrita
// corrigida, manuscrita esperando validar a transcrição, rascunho, aguardando
// o professor, falha na correção, nova; ENEM com redações corrigidas (uma manuscrita).
//
// Os arquivos (fotos e PDF) vão pelo mesmo armazenamento cifrado da API
// (data/literacy-handwriting): rode em backend/.
func seedStudent(ctx context.Context, repo *mongoadapter.Repo, raw *mongo.Database, prof, st *identity.User, assets string) {
	tenant := prof.TenantID
	sid, sname := st.ID, st.Name
	if _, err := repo.FindWritingSubmission(ctx, tenant, prefix+"ab_wsb_bairro"); err == nil {
		fmt.Println("dados do aluno já existem; pulando (use --remove para recomeçar)")
		return
	}
	hw, err := localstore.NewLocalStorage("data/literacy-handwriting")
	must(err)
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(assets, name))
		must(err)
		return b
	}
	ids := func(coll, re string) []string {
		cur, err := raw.Collection(coll).Find(ctx, bson.M{"_id": bson.M{"$regex": re}}, options.Find().SetSort(bson.M{"created_at": 1}))
		must(err)
		var docs []struct {
			ID string `bson:"_id"`
		}
		must(cur.All(ctx, &docs))
		out := []string{}
		for _, d := range docs {
			out = append(out, d.ID)
		}
		return out
	}
	cls5, cls3 := prefix+"cls_5a", prefix+"cls_3em"
	rub := literacy.DefaultRubrics(time.Now())[1]
	enem := literacy.DefaultENEMRubric(time.Now())
	day := func(m, d, h int) time.Time { return time.Date(2026, time.Month(m), d, h, 0, 0, 0, time.Local) }
	n := 0
	id := func(p string) string { n++; return fmt.Sprintf("%sab_%s_%d", prefix, p, n) }

	// ---------- avaliação: feedback por critério ----------
	feedback := map[string][2]string{
		literacy.LevelInicial:           {"Ainda aparece pouco no texto.", "Releia o pedido da proposta e confira este ponto antes de entregar."},
		literacy.LevelEmDesenvolvimento: {"Aparece, mas com falhas que atrapalham a leitura.", "Escolha um trecho e reescreva com calma, prestando atenção só neste ponto."},
		literacy.LevelAdequado:          {"Está bem resolvido na maior parte do texto.", "Continue assim e experimente variar um pouco mais."},
		literacy.LevelAvancado:          {"É um ponto forte do seu texto.", "Ótimo trabalho: use isso como modelo nas próximas produções."},
	}
	evaluate := func(r *literacy.Rubric, text, quote string, levels map[string]string) literacy.Evaluation {
		ev := literacy.Evaluation{
			Strengths:       []string{"Você conta os fatos em uma ordem que dá para acompanhar.", "O texto tem começo, meio e fim."},
			Difficulties:    []string{"Algumas frases ficam longas sem pontuação.", "Palavras como 'e' e 'aí' se repetem para ligar as ideias."},
			NextSteps:       []string{"Troque alguns 'e' por palavras como 'depois', 'então' e 'por isso'.", "Leia o texto em voz alta para achar onde falta ponto final."},
			RewriteGuidance: "Na reescrita, divida o texto em parágrafos e varie as palavras que ligam as frases.",
		}
		for _, c := range r.Criteria {
			lv := levels[c.Key]
			if lv == "" {
				lv = levels["*"]
			}
			fb := feedback[lv]
			if r.IsENEM() {
				fb = [2]string{"Competência avaliada pela matriz ENEM (estimativa).", "Veja a recomendação de treino desta competência."}
			}
			ev.Criteria = append(ev.Criteria, literacy.CriterionResult{Key: c.Key, LevelCode: lv, Confidence: 0.9, Justification: fb[0], Feedback: fb[1],
				Evidence: []literacy.Evidence{{Quote: quote, Comment: "trecho do texto usado como evidência"}}})
		}
		out, err := literacy.BuildEvaluation(r, text, ev)
		must(err)
		return out
	}
	enemLevels := func(l []int) map[string]string {
		m := map[string]string{}
		for i, v := range l {
			m[fmt.Sprintf("c%d", i+1)] = fmt.Sprintf("n%d", v)
		}
		return m
	}
	publish := func(sub *literacy.Submission, v *literacy.Version, r *literacy.Rubric, text, quote string, levels map[string]string, at time.Time, published bool) {
		res, err := literacy.NewAssessment(id("asr"), sub, v, r, evaluate(r, text, quote, levels), literacy.ModelMetadata{Model: "semente-demonstracao"}, at)
		must(err)
		if published {
			must(res.Publish(prof.ID, at.Add(20*time.Hour)))
		}
		must(repo.InsertLiteracyResult(ctx, res))
	}
	digital := func(subID, actID, classID, text string, at time.Time) (*literacy.Submission, *literacy.Version) {
		sub := literacy.NewSubmission(subID, tenant, actID, sid, sname, classID, at)
		must(sub.SaveDraft(text, sub.DraftVersion, at))
		v, err := sub.Submit(id("wvr"), false, at)
		must(err)
		return sub, v
	}
	putPages := func(sub *literacy.Submission, files []string, types []string, at time.Time) {
		keys := []string{}
		for i, f := range files {
			k := fmt.Sprintf("literacy-handwriting/%s/%s/seed-%d", tenant, sub.ID, i+1)
			must(hw.Put(ctx, k, read(f), types[i]))
			keys = append(keys, k)
		}
		_, err := sub.AttachFiles(keys, types, sid, at)
		must(err)
	}
	newPromptActivity := func(title, grade string, genre literacy.Genre, r *literacy.Rubric, classID string, modes []literacy.Mode, maxRewrites int, at time.Time, due *time.Time) *literacy.Activity {
		p, err := literacy.NewPrompt(id("wpr"), tenant, prof.ID, literacy.PromptInput{Title: title, Grade: literacy.Grade(grade), Genre: genre, RubricID: r.RubricID,
			Instructions: "Escreva com atenção ao que foi pedido. Releia antes de entregar."}, literacy.OriginManual, at)
		must(err)
		must(p.Approve(r, at))
		must(repo.InsertPrompt(ctx, p))
		a, err := literacy.NewActivity(id("lac"), tenant, prof.ID, p, r, literacy.ActivityInput{ClassIDs: []string{classID}, Modes: modes, MaxRewrites: maxRewrites, DueAt: due, AllowLate: true}, at)
		must(err)
		must(a.Publish(at))
		must(repo.InsertActivity(ctx, a))
		return a
	}
	both := []literacy.Mode{literacy.ModeDigital, literacy.ModeHandwritten}

	// ---------- 5º A: as três atividades que já existem ----------
	five := ids("literacy_activities", "^"+prefix+"lac_")
	if len(five) < 3 {
		must(fmt.Errorf("turma de 5º ano sem as 3 atividades da semente: rode sem --student antes"))
	}
	// Abrir uma atividade cria a produção vazia: limpa as do aluno nas atividades
	// que a semente vai preencher (o simulado aberto fica como está).
	sims0 := ids("literacy_activities", "^"+prefix+"enem_lac_")
	targets := append([]string{}, five[:3]...)
	if len(sims0) >= 3 {
		targets = append(targets, sims0[1], sims0[2])
	}
	res, err := raw.Collection("writing_submissions").DeleteMany(ctx, bson.M{"student_id": sid, "status": "draft", "activity_id": bson.M{"$in": targets},
		"$or": bson.A{bson.M{"draft_content": ""}, bson.M{"draft_content": bson.M{"$exists": false}}}})
	must(err)
	if res.DeletedCount > 0 {
		fmt.Printf("rascunhos vazios do aluno apagados: %d\n", res.DeletedCount)
	}
	acts := []*literacy.Activity{}
	for _, aid := range five[:3] {
		a, err := repo.FindActivity(ctx, tenant, aid)
		must(err)
		a.MaxRewrites, a.Modes = 1, both
		must(repo.UpdateActivity(ctx, a))
		acts = append(acts, a)
	}

	// 1. Meu bairro: corrigida, reescrita feita e corrigida de novo (versões 1 e 2).
	bairro1 := "Meu bairro se chama Vila Nova. Tem uma praça com um balanço quebrado e uma padaria que vende pão de queijo quentinho e de tarde as crianças jogam bola na rua e as mães ficam conversando no portão e eu gosto do meu bairro porque todo mundo se conhece."
	bairro2 := "Meu bairro se chama Vila Nova. Ele tem uma praça com um balanço quebrado e uma padaria que vende pão de queijo quentinho.\n\nDe tarde, as crianças jogam bola na rua. Enquanto isso, as mães ficam conversando no portão.\n\nEu gosto do meu bairro porque todo mundo se conhece. Por isso, acho que a praça merecia um balanço novo."
	sub, v1 := digital(prefix+"ab_wsb_bairro", acts[0].ID, cls5, bairro1, day(10, 15, 10))
	sub.MarkStatus(literacy.SubmissionCompleted, "", day(10, 15, 11))
	publish(sub, v1, rub, bairro1, "pão de queijo quentinho", map[string]string{"*": literacy.LevelEmDesenvolvimento, "coesao": literacy.LevelInicial, "pontuacao": literacy.LevelInicial}, day(10, 15, 11), true)
	must(sub.StartRewrite(bairro1, 1, day(10, 20, 9)))
	must(sub.SaveDraft(bairro2, sub.DraftVersion, day(10, 20, 9)))
	v2, err := sub.Submit(id("wvr"), false, day(10, 20, 10))
	must(err)
	sub.MarkStatus(literacy.SubmissionCompleted, "", day(10, 20, 11))
	must(repo.InsertWritingSubmission(ctx, sub))
	must(repo.InsertWritingVersion(ctx, v1))
	must(repo.InsertWritingVersion(ctx, v2))
	publish(sub, v2, rub, bairro2, "pão de queijo quentinho", map[string]string{"*": literacy.LevelAdequado, "coesao": literacy.LevelEmDesenvolvimento, "vocabulario": literacy.LevelAvancado}, day(10, 20, 11), true)

	// 2. Um domingo no rio: corrigida, com reescrita disponível.
	rio := "No domingo eu fui no rio com meu avô para pescar. A gente acordou muito cedo e a água estava fria. Meu avô me ensinou a colocar a isca no anzol. Depois de muito tempo eu pesquei um peixe pequeno e soltei ele de volta na água porque ele era filhote."
	sub, v := digital(prefix+"ab_wsb_rio", acts[1].ID, cls5, rio, day(11, 12, 10))
	sub.MarkStatus(literacy.SubmissionCompleted, "", day(11, 12, 11))
	must(repo.InsertWritingSubmission(ctx, sub))
	must(repo.InsertWritingVersion(ctx, v))
	publish(sub, v, rub, rio, "colocar a isca no anzol", map[string]string{"*": literacy.LevelAdequado, "pontuacao": literacy.LevelEmDesenvolvimento, "estrutura": literacy.LevelEmDesenvolvimento}, day(11, 12, 11), true)

	// 3. A garrafa misteriosa: manuscrita (2 fotos), transcrita com confiança alta, corrigida.
	garrafa := "A garrafa misteriosa\nNo domingo, fui pescar com meu avô no rio perto de casa. Quando a água ficou parada, vi uma garrafa verde boiando entre as plantas.\nMeu avô pegou a garrafa com a rede e dentro tinha um bilhete enrolado. O bilhete dizia: quem encontrar esta mensagem, cuide do rio.\nFicamos pensando em quem tinha escrito aquilo. Na semana seguinte, levei o bilhete para a escola e a professora ajudou a turma a fazer cartazes sobre o lixo no rio.\nAgora, toda vez que vou pescar, levo um saco para recolher o lixo que encontro na margem."
	sub = literacy.NewSubmission(prefix+"ab_wsb_garrafa", tenant, acts[2].ID, sid, sname, cls5, day(12, 2, 10))
	putPages(sub, []string{"garrafa-1.png", "garrafa-2.png"}, []string{"image/png", "image/png"}, day(12, 2, 10))
	must(sub.SubmitHandwritten(false, day(12, 2, 10)))
	v, err = sub.ApplyTranscription(garrafa, 0.94, "semente-demonstracao", id("wvr"), day(12, 2, 10))
	must(err)
	sub.MarkStatus(literacy.SubmissionCompleted, "", day(12, 2, 11))
	must(repo.InsertWritingSubmission(ctx, sub))
	must(repo.InsertWritingVersion(ctx, v))
	publish(sub, v, rub, garrafa, "vi uma garrafa verde boiando", map[string]string{"*": literacy.LevelAdequado, "coerencia": literacy.LevelAvancado, "adequacao_proposta": literacy.LevelAvancado}, day(12, 2, 11), true)

	// ---------- 5º A: atividades novas ----------
	due := func(d int) *time.Time { t := day(12, d, 23); return &t }
	// 4. Carta para o futuro: enviada em PDF (o servidor guarda as páginas em imagem), leitura com palavra ilegível → aluno precisa validar.
	carta := newPromptActivity("Carta para o futuro", "EF5", literacy.GenreCarta, rub, cls5, both, 1, day(12, 4, 8), due(19))
	cartaTxt := "Carta para o futuro\nQuerida Ana do futuro,\nHoje eu tenho dez anos e estou no 5º ano. Minha matéria preferida é ciências porque a gente faz experiências no laboratório.\nEspero que você ainda goste de desenhar e que tenha aprendido a andar de [ilegível] sem cair.\nNão esqueça da vovó Lúcia e dos domingos na casa dela.\nUm abraço da Ana de 2026."
	sub = literacy.NewSubmission(prefix+"ab_wsb_carta", tenant, carta.ID, sid, sname, cls5, day(12, 10, 15))
	putPages(sub, []string{"carta-preview.png"}, []string{"image/png"}, day(12, 10, 15))
	must(sub.SubmitHandwritten(false, day(12, 10, 15)))
	_, err = sub.ApplyTranscription(cartaTxt, literacy.IllegibleCap, "semente-demonstracao", id("wvr"), day(12, 10, 15))
	must(err)
	must(repo.InsertWritingSubmission(ctx, sub))

	// 5. Diário de férias: rascunho digital salvo.
	diario := newPromptActivity("Diário de férias", "EF5", literacy.GenreRelato, rub, cls5, both, 1, day(12, 5, 8), due(20))
	sub = literacy.NewSubmission(prefix+"ab_wsb_diario", tenant, diario.ID, sid, sname, cls5, day(12, 10, 16))
	must(sub.SaveDraft("Querido diário, hoje foi o primeiro dia das férias. Acordei tarde e fui", sub.DraftVersion, day(12, 10, 16)))
	must(repo.InsertWritingSubmission(ctx, sub))

	// 7. Fábula moderna: enviada, mas a correção falhou.
	fabula := newPromptActivity("Fábula moderna", "EF5", literacy.GenreNarrativa, rub, cls5, both, 1, day(12, 2, 8), due(15))
	fabTxt := "Era uma vez uma formiga que vivia num prédio muito alto. Ela trabalhava o dia inteiro carregando migalhas do décimo andar até o porão, enquanto a cigarra ficava no celular postando vídeos de música."
	sub, v = digital(prefix+"ab_wsb_fabula", fabula.ID, cls5, fabTxt, day(12, 10, 9))
	sub.MarkStatus(literacy.SubmissionFailed, "A correção automática não terminou.", day(12, 10, 9))
	must(repo.InsertWritingSubmission(ctx, sub))
	must(repo.InsertWritingVersion(ctx, v))

	// 8. Receita inventada: nova, ainda não aberta.
	newPromptActivity("Receita inventada", "EF5", literacy.GenreDescricao, rub, cls5, both, 0, day(12, 8, 8), due(22))

	// ---------- 3ª série: redações ENEM ----------
	sims := ids("literacy_activities", "^"+prefix+"enem_lac_")
	enemTxt := func(theme string) string {
		return "O tema " + theme + " mostra um problema que atinge muitos brasileiros. Em primeiro lugar, falta informação de qualidade para a população. Além disso, o poder público investe pouco em ações de prevenção. Portanto, cabe ao Ministério da Educação, em parceria com as escolas, criar campanhas permanentes para que a sociedade enfrente esse desafio com consciência."
	}
	if len(sims) >= 3 {
		for i, lv := range [][]int{{3, 3, 3, 3, 2}, {4, 3, 4, 4, 3}} {
			a, err := repo.FindActivity(ctx, tenant, sims[i+1])
			must(err)
			txt := enemTxt(strings.ToLower(a.Prompt.Title))
			at := []time.Time{day(11, 18, 9), day(12, 3, 9)}[i]
			sub, v := digital(id("wsb"), a.ID, cls3, txt, at)
			sub.MarkStatus(literacy.SubmissionCompleted, "", at.Add(time.Hour))
			must(repo.InsertWritingSubmission(ctx, sub))
			must(repo.InsertWritingVersion(ctx, v))
			publish(sub, v, enem, txt, "falta informação de qualidade", enemLevels(lv), at.Add(time.Hour), true)
		}
	}
	// Treino manuscrito ENEM: 2 fotos, transcrito, corrigido e publicado, com reescrita disponível.
	treino := newPromptActivity("Treino · Inclusão digital da pessoa idosa", "EM3", literacy.GenreDissertativoArg, enem, cls3, both, 1, day(12, 4, 8), nil)
	treinoTxt := "Inclusão digital da pessoa idosa\nNa Constituição de 1988, o acesso à informação é tratado como direito de todos. No entanto, muitos idosos brasileiros ainda não conseguem usar serviços digitais básicos, como marcar consultas ou acessar o banco, o que os deixa dependentes de familiares.\nEm primeiro lugar, a falta de cursos pensados para essa faixa etária dificulta o aprendizado. Os aplicativos mudam rápido e raramente explicam o passo a passo com calma.\nAlém disso, golpes pela internet fazem muitos idosos terem medo de usar o celular, e esse medo aumenta o isolamento.\nPortanto, cabe às prefeituras, em parceria com escolas e universidades, oferecer oficinas gratuitas de letramento digital nos centros de convivência, com monitores jovens, para que a pessoa idosa use a tecnologia com segurança e autonomia."
	sub = literacy.NewSubmission(id("wsb"), tenant, treino.ID, sid, sname, cls3, day(12, 9, 10))
	putPages(sub, []string{"enem-1.png", "enem-2.png"}, []string{"image/png", "image/png"}, day(12, 9, 10))
	must(sub.SubmitHandwritten(false, day(12, 9, 10)))
	v, err = sub.ApplyTranscription(treinoTxt, 0.91, "semente-demonstracao", id("wvr"), day(12, 9, 10))
	must(err)
	sub.MarkStatus(literacy.SubmissionCompleted, "", day(12, 9, 11))
	must(repo.InsertWritingSubmission(ctx, sub))
	must(repo.InsertWritingVersion(ctx, v))
	publish(sub, v, enem, treinoTxt, "oficinas gratuitas de letramento digital", enemLevels([]int{4, 4, 3, 4, 5}), day(12, 9, 11), true)

	fmt.Printf("pronto: %s com 7 produções no 5º A (uma de cada situação), 3 redações ENEM corrigidas (1 manuscrita) e simulado aberto\n", sname)
}
