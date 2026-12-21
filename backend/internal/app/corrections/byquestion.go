package corrections

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Correção de discursiva online por questão, para a turma inteira (PRD
// correcao-discursiva-por-questao, P3). A IA corrige cada questão uma vez
// para a turma: respostas iguais viram um grupo (camada 1), resposta já
// corrigida na escola sai do cache sem chamada (camada 2) e o bloco da
// questão vai no prefixo em cache do prompt (camada 3, no adaptador). As
// notas da IA são sugestão; o professor revisa por grupo e conclui.

// openGradeConcurrency limita as chamadas em paralelo de uma correção.
const openGradeConcurrency = 4

// WithOpenGrading liga a correção por questão. jobs e notes podem ser nil:
// sem eles, só a correção na hora.
func (s *Service) WithOpenGrading(ai ports.OpenBatchAI, cache ports.OpenGradeCache, jobs ports.OpenGradeJobRepository, notes ports.NotificationStore) *Service {
	s.batchAI, s.cache, s.jobs, s.notes = ai, cache, jobs, notes
	return s
}

// OpenStudent é um aluno de um grupo.
type OpenStudent struct {
	SubmissionID string
	StudentName  string
	// Graded: a correção da submissão já está concluída (RN-P3-25).
	Graded bool
	// Reviewed: esta questão já foi concluída para o aluno.
	Reviewed bool
}

// OpenGroup é um grupo de respostas iguais depois da normalização (RN-P3-08).
type OpenGroup struct {
	Key      string
	Text     string
	Students []OpenStudent
	// Points é a nota atual do grupo: a já gravada nas submissões ou, sem
	// ela, a do cache. nil quando ainda não há nota.
	Points  *float64
	Comment string
	// Source: "ai", "teacher" ou "sheet" (gravada) ou a origem do cache.
	Source correction.ScoreSource
	// Cache: "" (não veio do cache), "ai", "self" (o próprio professor) ou
	// "teacher" (outro professor da escola) (RN-P3-15).
	Cache string
	// Reviewed: todos do grupo com a questão concluída.
	Reviewed bool
	// Mixed: os alunos do grupo têm notas diferentes (desfeito antes, ou
	// envio atrasado).
	Mixed bool
	// Stored: a nota está gravada nas submissões (não só no cache).
	Stored bool
	// Manual: a IA não devolveu nota válida para o grupo; fica para o
	// professor (RN-P3-05).
	normalized string
}

// OpenQuestion é uma discursiva da prova com os grupos da turma.
type OpenQuestion struct {
	ItemIndex int
	Prompt    string
	Answer    string
	Max       float64
	Groups    []OpenGroup
	Blank     []OpenStudent
	// Concluded: toda resposta não vazia da questão está revisada.
	Concluded bool
	Estimate  OpenEstimate
}

// OpenEstimate é o painel de custo (RN-P3-02): respostas não vazias, grupos,
// quantos já têm nota, quantos saem do cache e quantos vão para a IA, com os
// blocos cobrados.
type OpenEstimate struct {
	Answers   int
	Groups    int
	Suggested int
	Cached    int
	New       int
	Blocks    int
}

func (e *OpenEstimate) add(o OpenEstimate) {
	e.Answers += o.Answers
	e.Groups += o.Groups
	e.Suggested += o.Suggested
	e.Cached += o.Cached
	e.New += o.New
	e.Blocks += o.Blocks
}

// OpenAnswersView é a tela Corrigir por questão de uma avaliação numa turma.
type OpenAnswersView struct {
	AssessmentID string
	ClassID      string
	Title        string
	CanManage    bool
	// Submissions são as submissões online da turma; Excluded, as que
	// vieram da folha ou de foto e ficam de fora (RN-P3-01).
	Submissions int
	Excluded    int
	Questions   []OpenQuestion
	Estimate    OpenEstimate
	Job         *opengrade.Job
}

// classBundle é o que as operações por questão leem juntas.
type classBundle struct {
	asm      *assessment.Assessment
	classID  string
	subs     []*correction.Submission
	excluded int
}

// loadClass carrega a avaliação e as submissões online da turma. manage
// exige o dono da avaliação; sem manage, quem vê a correção da turma
// (coordenação no recorte dela, direção, administração) lê.
func (s *Service) loadClass(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string, manage bool) (*classBundle, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		return nil, lessonplan.Forbidden("apenas a escola corrige submissões")
	}
	if s.assessments == nil {
		return nil, lessonplan.Internal("módulo de avaliações indisponível", nil)
	}
	notFound := lessonplan.NotFound("avaliação não encontrada")
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, strings.TrimSpace(assessmentID))
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return nil, notFound
		}
		return nil, err
	}
	owner := asm.OwnerID == actor.UserID
	if manage {
		if !access.Allows(actor, access.Correction, access.Manage) || !owner {
			return nil, notFound
		}
	} else if !owner && (access.ScopeOf(actor.Role, access.Correction, access.View) != access.Tenant || !actor.SeesClass(classID)) {
		return nil, notFound
	}
	classID = strings.TrimSpace(classID)
	if !containsID(asm.ClassIDs, classID) {
		return nil, lessonplan.NotFound("turma não encontrada nesta avaliação")
	}
	list, err := s.repo.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{AssessmentID: asm.ID, ClassID: classID})
	if err != nil {
		return nil, err
	}
	b := &classBundle{asm: asm, classID: classID}
	// Online e papel juntos (PRD correcao-unificada, D4): a discursiva do
	// papel chega com o texto transcrito da página de respostas. Fica de
	// fora só a submissão sem texto nenhum de discursiva e com nota pintada
	// na folha antiga (P2), que não tem o que agrupar.
	for _, sub := range list {
		if sheetGradeBlock(sub) != nil {
			b.excluded++
			continue
		}
		b.subs = append(b.subs, sub)
	}
	sort.Slice(b.subs, func(i, j int) bool { return b.subs[i].StudentName < b.subs[j].StudentName })
	return b, nil
}

func openItemIndexes(items []assessment.AssessmentItem, only []int) []int {
	want := map[int]bool{}
	for _, i := range only {
		want[i] = true
	}
	var out []int
	for i, it := range items {
		if it.Type == question.TypeOpen && (len(only) == 0 || want[i]) {
			out = append(out, i)
		}
	}
	return out
}

func questionOf(item assessment.AssessmentItem) opengrade.Question {
	max := item.Points
	if max <= 0 {
		max = 1
	}
	return opengrade.Question{Prompt: item.Prompt, Answer: item.Answer, Points: max}
}

func answerText(sub *correction.Submission, idx int) string {
	for _, a := range sub.Answers {
		if a.ItemIndex == idx {
			return strings.TrimSpace(a.Text)
		}
	}
	return ""
}

func itemScore(sub *correction.Submission, idx int) (correction.ItemScore, bool) {
	for _, it := range sub.ItemScores {
		if it.ItemIndex == idx {
			return it, true
		}
	}
	return correction.ItemScore{}, false
}

// hasGrade diz se a questão da submissão já tem nota (sugestão ou final).
func hasGrade(sub *correction.Submission, idx int) bool {
	if sub.Status == correction.StatusGraded {
		return true
	}
	it, ok := itemScore(sub, idx)
	return ok && it.Source != correction.SourcePending
}

func reviewed(sub *correction.Submission, idx int) bool {
	if sub.Status == correction.StatusGraded {
		return true
	}
	it, ok := itemScore(sub, idx)
	return ok && it.Reviewed
}

// groupsFor monta os grupos da questão (RN-P3-08, 09): do mais frequente para
// o menos frequente, com o texto original do primeiro aluno.
func groupsFor(subs []*correction.Submission, idx int) ([]OpenGroup, []OpenStudent) {
	byNorm := map[string]*OpenGroup{}
	var order []string
	var blank []OpenStudent
	for _, sub := range subs {
		st := OpenStudent{SubmissionID: sub.ID, StudentName: sub.StudentName, Graded: sub.Status == correction.StatusGraded, Reviewed: reviewed(sub, idx)}
		text := answerText(sub, idx)
		if text == "" {
			blank = append(blank, st)
			continue
		}
		n := opengrade.Normalize(text)
		g, ok := byNorm[n]
		if !ok {
			g = &OpenGroup{Key: opengrade.GroupKey(n), Text: text, normalized: n}
			byNorm[n] = g
			order = append(order, n)
		}
		g.Students = append(g.Students, st)
	}
	out := make([]OpenGroup, 0, len(order))
	for _, n := range order {
		out = append(out, *byNorm[n])
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].Students) > len(out[j].Students) })
	return out, blank
}

// fillGroup preenche a nota atual do grupo: a gravada nas submissões (a mais
// frequente) ou, sem ela, a do cache válido.
func fillGroup(g *OpenGroup, subsByID map[string]*correction.Submission, idx int, entry *opengrade.Entry, actorID string) {
	type key struct {
		p   float64
		src correction.ScoreSource
	}
	counts := map[key]int{}
	var best key
	var bestItem correction.ItemScore
	allReviewed := true
	for _, st := range g.Students {
		sub := subsByID[st.SubmissionID]
		if !st.Reviewed {
			allReviewed = false
		}
		if !hasGrade(sub, idx) {
			continue
		}
		it, ok := itemScore(sub, idx)
		if !ok {
			continue
		}
		k := key{it.Points, it.Source}
		counts[k]++
		if counts[k] > counts[best] || len(counts) == 1 {
			best, bestItem = k, it
		}
	}
	g.Reviewed = allReviewed
	if len(counts) > 0 {
		p := best.p
		g.Points, g.Comment, g.Source, g.Stored = &p, bestItem.Comment, best.src, true
		g.Mixed = len(counts) > 1 || counts[best] < len(g.Students)
		g.Cache = cacheLabel(bestItem.CacheSource, bestItem.CacheTeacher, actorID)
		return
	}
	if entry != nil {
		p := entry.Points
		g.Points, g.Comment = &p, entry.Comment
		g.Source = correction.SourceAI
		if entry.Source == opengrade.SourceTeacher {
			g.Source = correction.SourceTeacher
		}
		g.Cache = cacheLabel(correction.ScoreSource(entry.Source), entry.TeacherID, actorID)
	}
}

func cacheLabel(src correction.ScoreSource, teacher, actorID string) string {
	switch src {
	case correction.SourceAI:
		return "ai"
	case correction.SourceTeacher:
		if teacher != "" && teacher == actorID {
			return "self"
		}
		return "teacher"
	}
	return ""
}

// validEntries lê do cache as chaves pedidas e descarta a nota da IA de outro
// prompt ou modelo (RN-P3-14).
func (s *Service) validEntries(ctx context.Context, tenantID string, keys []string) (map[string]opengrade.Entry, error) {
	if s.cache == nil || len(keys) == 0 {
		return map[string]opengrade.Entry{}, nil
	}
	found, err := s.cache.FindOpenGrades(ctx, tenantID, keys)
	if err != nil {
		return nil, err
	}
	model, version := "", ""
	if s.batchAI != nil {
		model, version = s.batchAI.OpenBatchVersion()
	}
	for k, e := range found {
		if !e.ValidFor(version, model) {
			delete(found, k)
		}
	}
	return found, nil
}

// OpenAnswers monta a tela Corrigir por questão (RF-01).
func (s *Service) OpenAnswers(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string) (*OpenAnswersView, error) {
	b, err := s.loadClass(ctx, actor, assessmentID, classID, false)
	if err != nil {
		return nil, err
	}
	view := &OpenAnswersView{
		AssessmentID: b.asm.ID, ClassID: strings.TrimSpace(classID), Title: b.asm.Title,
		CanManage:   b.asm.OwnerID == actor.UserID && access.Allows(actor, access.Correction, access.Manage),
		Submissions: len(b.subs), Excluded: b.excluded,
	}
	subsByID := map[string]*correction.Submission{}
	for _, sub := range b.subs {
		subsByID[sub.ID] = sub
	}
	type pending struct {
		qi   int
		gi   int
		key  string
		item int
	}
	var keys []string
	var refs []pending
	for _, idx := range openItemIndexes(b.asm.Items, nil) {
		q := questionOf(b.asm.Items[idx])
		groups, blank := groupsFor(b.subs, idx)
		oq := OpenQuestion{ItemIndex: idx, Prompt: q.Prompt, Answer: q.Answer, Max: q.Points, Groups: groups, Blank: blank}
		for gi := range oq.Groups {
			k := opengrade.CacheKey(actor.TenantID, q, oq.Groups[gi].normalized)
			keys = append(keys, k)
			refs = append(refs, pending{len(view.Questions), gi, k, idx})
		}
		view.Questions = append(view.Questions, oq)
	}
	entries, err := s.validEntries(ctx, actor.TenantID, keys)
	if err != nil {
		return nil, err
	}
	for _, r := range refs {
		g := &view.Questions[r.qi].Groups[r.gi]
		var e *opengrade.Entry
		if found, ok := entries[r.key]; ok {
			e = &found
		}
		fillGroup(g, subsByID, r.item, e, actor.UserID)
	}
	for qi := range view.Questions {
		q := &view.Questions[qi]
		concluded := true
		newCount := 0
		for _, g := range q.Groups {
			q.Estimate.Answers += len(g.Students)
			q.Estimate.Groups++
			if !g.Reviewed {
				concluded = false
			}
			switch {
			case g.Stored && !g.Mixed || g.Reviewed:
				q.Estimate.Suggested++
			case g.Points != nil && g.Cache != "":
				q.Estimate.Cached++
			case g.Stored:
				// Grupo misto (envio atrasado): os que faltam saem pela nota do grupo.
				q.Estimate.Suggested++
			default:
				newCount++
			}
		}
		q.Estimate.New = newCount
		q.Estimate.Blocks = opengrade.Blocks(opengrade.Parts(newCount))
		q.Concluded = concluded
		view.Estimate.add(q.Estimate)
	}
	if s.jobs != nil {
		job, err := s.jobs.LatestOpenGradeJob(ctx, actor.TenantID, b.asm.ID, view.ClassID)
		if err != nil {
			return nil, err
		}
		view.Job = job
	}
	return view, nil
}

// ------------------------------------------------------------- plano da IA

// openPart é uma chamada: uma parte de uma questão.
type openPart struct {
	itemIndex int
	question  opengrade.Question
	groups    []OpenGroup
	units     int
}

// OpenAIPlan é o que "Corrigir a turma com IA" vai fazer: as notas que saem
// do cache e as partes que vão para a IA. Blocks é o que se cobra (RN-P3-27).
type OpenAIPlan struct {
	actor  lessonplan.Actor
	bundle *classBundle
	// fromCache: por questão, grupo → nota do cache (sem chamada).
	fromCache map[int]map[string]opengrade.Entry
	// fromGroup: por questão, grupo misto → nota já gravada nos colegas.
	fromGroup map[int]map[string]OpenGroup
	parts     []openPart
	Blocks    int
	Cached    int
	New       int
}

// Empty diz se não há nada a fazer (tudo já tem nota).
func (p *OpenAIPlan) Empty() bool {
	return len(p.parts) == 0 && p.Cached == 0 && len(p.fromGroup) == 0
}

// PlanOpenAI calcula o que vai para a IA, sem chamar a IA nem gravar. O
// handler cobra Blocks antes de RunOpenAI.
func (s *Service) PlanOpenAI(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string, only []int) (*OpenAIPlan, error) {
	if s.batchAI == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	b, err := s.loadClass(ctx, actor, assessmentID, classID, true)
	if err != nil {
		return nil, err
	}
	plan := &OpenAIPlan{actor: actor, bundle: b, fromCache: map[int]map[string]opengrade.Entry{}, fromGroup: map[int]map[string]OpenGroup{}}
	subsByID := map[string]*correction.Submission{}
	for _, sub := range b.subs {
		subsByID[sub.ID] = sub
	}
	for _, idx := range openItemIndexes(b.asm.Items, only) {
		q := questionOf(b.asm.Items[idx])
		groups, _ := groupsFor(b.subs, idx)
		var need []OpenGroup
		keys := make([]string, 0, len(groups))
		for gi := range groups {
			fillGroup(&groups[gi], subsByID, idx, nil, actor.UserID)
			g := groups[gi]
			missing := false
			for _, st := range g.Students {
				if !st.Graded && !st.Reviewed && !hasGrade(subsByID[st.SubmissionID], idx) {
					missing = true
				}
			}
			if !missing {
				continue
			}
			if g.Stored {
				// Envio atrasado igual a um grupo com nota: herda a nota.
				if plan.fromGroup[idx] == nil {
					plan.fromGroup[idx] = map[string]OpenGroup{}
				}
				plan.fromGroup[idx][g.normalized] = g
				continue
			}
			need = append(need, g)
			keys = append(keys, opengrade.CacheKey(actor.TenantID, q, g.normalized))
		}
		entries, err := s.validEntries(ctx, actor.TenantID, keys)
		if err != nil {
			return nil, err
		}
		var toAI []OpenGroup
		for i, g := range need {
			if e, ok := entries[keys[i]]; ok {
				if plan.fromCache[idx] == nil {
					plan.fromCache[idx] = map[string]opengrade.Entry{}
				}
				plan.fromCache[idx][g.normalized] = e
				plan.Cached++
				continue
			}
			toAI = append(toAI, g)
		}
		start := 0
		for _, size := range opengrade.Parts(len(toAI)) {
			part := openPart{itemIndex: idx, question: q, groups: toAI[start : start+size], units: opengrade.BlocksOf(size)}
			plan.parts = append(plan.parts, part)
			plan.Blocks += part.units
			start += size
		}
		plan.New += len(toAI)
	}
	return plan, nil
}

// OpenPartFailure é uma parte que a IA não corrigiu: o débito dela volta.
type OpenPartFailure struct {
	ItemIndex int
	Units     int
	Message   string
}

// OpenAIRun é o resultado de "Corrigir a turma com IA".
type OpenAIRun struct {
	FromCache int
	FromAI    int
	// Manual são os grupos sem nota válida da IA depois da nova tentativa.
	Manual   int
	Failures []OpenPartFailure
	// Locked são os alunos com período fechado, que não receberam sugestão.
	Locked []string
}

// groupGrade é uma nota a aplicar num grupo.
type groupGrade struct {
	points   float64
	comment  string
	source   correction.ScoreSource
	cache    correction.ScoreSource
	cacheBy  string
	fromPeer bool
}

// RunOpenAI executa o plano: aplica o cache, chama a IA pela primeira parte
// e, assim que a resposta dela começa a chegar, pelas outras em paralelo;
// grava o cache e as sugestões nas submissões (RF-02).
func (s *Service) RunOpenAI(ctx context.Context, plan *OpenAIPlan) (*OpenAIRun, error) {
	run := &OpenAIRun{}
	grades := map[int]map[string]groupGrade{}
	put := func(idx int, norm string, g groupGrade) {
		if grades[idx] == nil {
			grades[idx] = map[string]groupGrade{}
		}
		grades[idx][norm] = g
	}
	for idx, m := range plan.fromCache {
		for norm, e := range m {
			src := correction.SourceAI
			if e.Source == opengrade.SourceTeacher {
				src = correction.SourceTeacher
			}
			put(idx, norm, groupGrade{points: e.Points, comment: e.Comment, source: src, cache: correction.ScoreSource(e.Source), cacheBy: e.TeacherID})
			run.FromCache++
		}
	}
	for idx, m := range plan.fromGroup {
		for norm, g := range m {
			if g.Points == nil {
				continue
			}
			put(idx, norm, groupGrade{points: *g.Points, comment: g.Comment, source: g.Source, fromPeer: true})
		}
	}

	asm := plan.bundle.asm
	results := make([]partOutcome, len(plan.parts))
	// A primeira parte sai antes das outras: o prefixo do prompt (sistema e
	// ferramenta, ~2.900 tokens) é o mesmo para toda questão, e o provedor só
	// deixa lê-lo do cache depois que uma resposta começa a chegar. Em
	// paralelo, cada parte gravava esse prefixo a 1,25× o preço da entrada;
	// soltas depois do primeiro evento do stream da primeira, as outras o
	// leem a 0,1×. Medido em 21/12/2026 com 29 respostas por questão: a 2ª
	// questão custou 26% menos (US$ 0,024 contra 0,033). Se a primeira parte
	// terminar (ou falhar) sem avisar o início, as outras saem nessa hora.
	var wg sync.WaitGroup
	sem := make(chan struct{}, openGradeConcurrency)
	if len(plan.parts) > 0 {
		started := make(chan struct{})
		var once sync.Once
		release := func() { once.Do(func() { close(started) }) }
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			defer release()
			results[0] = s.gradePart(lessonplan.WithStreamStart(ctx, release), asm, plan.parts[0], nil)
		}()
		<-started
	}
	for i, part := range plan.parts {
		if i == 0 {
			continue
		}
		wg.Add(1)
		go func(i int, part openPart) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = s.gradePart(ctx, asm, part, nil)
		}(i, part)
	}
	wg.Wait()

	var entries []opengrade.Entry
	now := s.clock.Now()
	for i, out := range results {
		part := plan.parts[i]
		if out.err != nil {
			run.Failures = append(run.Failures, OpenPartFailure{ItemIndex: part.itemIndex, Units: part.units, Message: errorMessage(out.err)})
			continue
		}
		for gi, g := range part.groups {
			grade, ok := out.grades[gi+1]
			if !ok {
				run.Manual++
				continue
			}
			put(part.itemIndex, g.normalized, groupGrade{points: grade.Points, comment: grade.Comment, source: correction.SourceAI})
			run.FromAI++
			entries = append(entries, opengrade.Entry{
				Key: opengrade.CacheKey(plan.actor.TenantID, part.question, g.normalized), TenantID: plan.actor.TenantID,
				AssessmentID: asm.ID, ItemIndex: part.itemIndex, Points: grade.Points, Comment: grade.Comment,
				Source: opengrade.SourceAI, PromptVersion: out.version, Model: out.model, UpdatedAt: now,
			})
		}
	}
	if s.cache != nil && len(entries) > 0 {
		if err := s.cache.SaveOpenGrades(ctx, entries); err != nil {
			return nil, err
		}
	}
	locked, err := s.applySuggestions(ctx, plan.actor, plan.bundle, grades)
	if err != nil {
		return nil, err
	}
	run.Locked = locked
	return run, nil
}

// partOutcome é o resultado validado de uma parte: notas por número.
type partOutcome struct {
	grades  map[int]ports.OpenBatchGrade
	model   string
	version string
	err     error
}

func (s *Service) partInput(asm *assessment.Assessment, part openPart, numbers []int) ports.OpenBatchInput {
	in := ports.OpenBatchInput{Title: asm.Title, Subject: asm.Subject, Grade: asm.Grade, Question: part.question}
	for _, n := range numbers {
		in.Answers = append(in.Answers, ports.OpenBatchAnswer{Number: n, Text: part.groups[n-1].Text})
	}
	return in
}

// gradePart chama a IA para uma parte e confere a saída (RN-P3-05): todo
// número enviado volta, e nenhuma nota passa da máxima. O que vier com
// problema é refeito uma vez, só aqueles números. first, quando não é nil, é
// a primeira resposta (já recebida da fila de lote).
func (s *Service) gradePart(ctx context.Context, asm *assessment.Assessment, part openPart, first *ports.OpenBatchResult) partOutcome {
	all := make([]int, len(part.groups))
	for i := range all {
		all[i] = i + 1
	}
	var res ports.OpenBatchResult
	if first != nil {
		res = *first
	} else {
		var err error
		res, err = s.batchAI.GradeOpenBatch(ctx, s.partInput(asm, part, all))
		if err != nil {
			return partOutcome{err: lessonplan.PreserveAIError(err)}
		}
	}
	out := partOutcome{grades: map[int]ports.OpenBatchGrade{}, model: res.Model, version: res.PromptVersion}
	bad := acceptGrades(res, all, part.question.Points, out.grades)
	if len(bad) > 0 {
		retry, err := s.batchAI.GradeOpenBatch(ctx, s.partInput(asm, part, bad))
		if err == nil {
			acceptGrades(retry, bad, part.question.Points, out.grades)
		}
	}
	return out
}

// acceptGrades copia para dst as notas válidas dos números pedidos e devolve
// os que ficaram com problema.
func acceptGrades(res ports.OpenBatchResult, numbers []int, max float64, dst map[int]ports.OpenBatchGrade) []int {
	var bad []int
	for _, n := range numbers {
		g, ok := res.Grades[n]
		if !ok {
			bad = append(bad, n)
			continue
		}
		p, valid := opengrade.RoundPoints(g.Points, max)
		if !valid {
			bad = append(bad, n)
			continue
		}
		comment := g.Comment
		if p >= max {
			comment = ""
		}
		dst[n] = ports.OpenBatchGrade{Points: p, Comment: comment}
	}
	return bad
}

// applySuggestions grava as notas sugeridas nas submissões pendentes, sem
// mexer em questão já revisada nem em correção concluída (RN-P3-07). Devolve
// os alunos com período fechado (RN-P3-24).
func (s *Service) applySuggestions(ctx context.Context, actor lessonplan.Actor, b *classBundle, grades map[int]map[string]groupGrade) ([]string, error) {
	if len(grades) == 0 {
		return nil, nil
	}
	keys := allKeysFromAssessmentItems(b.asm.Items)
	var locked []string
	now := s.clock.Now()
	for _, sub := range b.subs {
		if sub.Status == correction.StatusGraded {
			continue
		}
		updates := map[int]correction.ItemScore{}
		for idx, m := range grades {
			text := answerText(sub, idx)
			if text == "" || reviewed(sub, idx) {
				continue
			}
			g, ok := m[opengrade.Normalize(text)]
			if !ok {
				continue
			}
			if it, has := itemScore(sub, idx); has && it.Source != correction.SourcePending && !g.fromPeer {
				// Já tem sugestão (de outra rodada): não troca a nota sozinho.
				continue
			}
			updates[idx] = correction.ItemScore{Points: g.points, Comment: g.comment, Source: g.source, CacheSource: g.cache, CacheTeacher: g.cacheBy}
		}
		if len(updates) == 0 {
			continue
		}
		if err := s.checkLock(ctx, actor.TenantID, sub); err != nil {
			locked = append(locked, sub.StudentName)
			continue
		}
		items := mergeItemScores(keys, sub, updates)
		if err := sub.GradeItems(items, mergeGradeFeedback(sub.Feedback, correction.SummaryFromItems(items, false)), false, now); err != nil {
			return nil, err
		}
		if err := s.repo.UpdateSubmission(ctx, sub); err != nil {
			return nil, err
		}
	}
	return locked, nil
}

// mergeItemScores parte da nota atual da submissão (ou do gabarito, quando
// ainda não tem) e aplica as atualizações. Discursiva respondida sem nota fica
// "pending" (vale 0 até alguém pontuar); em branco vale 0.
func mergeItemScores(keys []correction.ItemKey, sub *correction.Submission, updates map[int]correction.ItemScore) []correction.ItemScore {
	base := sub.ItemScores
	if len(base) != len(keys) {
		sources := map[int]correction.ScoreSource{}
		open := map[int]float64{}
		comments := map[int]string{}
		prior := map[int]correction.ItemScore{}
		for _, it := range sub.ItemScores {
			prior[it.ItemIndex] = it
		}
		for _, k := range keys {
			if k.Type != string(question.TypeOpen) {
				continue
			}
			if it, ok := prior[k.ItemIndex]; ok {
				open[k.ItemIndex], comments[k.ItemIndex], sources[k.ItemIndex] = it.Points, it.Comment, it.Source
				continue
			}
			if answerText(sub, k.ItemIndex) != "" {
				sources[k.ItemIndex] = correction.SourcePending
			}
		}
		base = correction.ScoreItems(keys, sub.Answers, open, comments, sources)
		for i := range base {
			if it, ok := prior[base[i].ItemIndex]; ok {
				base[i].Reviewed, base[i].CacheSource, base[i].CacheTeacher = it.Reviewed, it.CacheSource, it.CacheTeacher
			}
		}
	}
	out := append([]correction.ItemScore(nil), base...)
	for i := range out {
		u, ok := updates[out[i].ItemIndex]
		if !ok {
			continue
		}
		out[i].Points = math.Max(0, math.Min(out[i].Max, u.Points))
		out[i].Comment, out[i].Source = u.Comment, u.Source
		out[i].Reviewed, out[i].CacheSource, out[i].CacheTeacher = u.Reviewed, u.CacheSource, u.CacheTeacher
	}
	return out
}

// ------------------------------------------------------------ conclusão

// GroupGrade é a nota que o professor deu a um grupo (ou a um aluno, quando
// desfez o grupo).
type GroupGrade struct {
	SubmissionIDs []string
	Points        float64
	Comment       string
	// Accepted: o professor aceitou a nota mostrada sem mudar (RN-P3-23).
	Accepted bool
}

// ConcludeInput é "Concluir a questão" (RF-03).
type ConcludeInput struct {
	ClassID   string
	ItemIndex int
	Grades    []GroupGrade
	// ConfirmGraded confirma mudar a nota de quem já tinha a correção
	// concluída (RN-P3-25).
	ConfirmGraded bool
}

// ConcludeResult é o que a conclusão gravou.
type ConcludeResult struct {
	Saved     int
	Finalized int
	Locked    []string
}

// ConcludeQuestion grava a nota e o comentário da questão nas submissões, de
// uma vez, atualiza o cache com a nota do professor (RN-P3-13) e conclui a
// submissão que ficou com toda discursiva revisada (RN-P3-22, decisão de
// 16/12/2026). Idempotente por (submissão, questão).
func (s *Service) ConcludeQuestion(ctx context.Context, actor lessonplan.Actor, assessmentID string, in ConcludeInput) (*ConcludeResult, error) {
	b, err := s.loadClass(ctx, actor, assessmentID, in.ClassID, true)
	if err != nil {
		return nil, err
	}
	idx := in.ItemIndex
	if idx < 0 || idx >= len(b.asm.Items) || b.asm.Items[idx].Type != question.TypeOpen {
		return nil, lessonplan.Invalid("questão inválida", lessonplan.FieldError{Field: "item_index", Reason: "not_open"})
	}
	if len(in.Grades) == 0 {
		return nil, lessonplan.Invalid("nenhuma nota enviada", lessonplan.FieldError{Field: "grades", Reason: "required"})
	}
	q := questionOf(b.asm.Items[idx])
	subsByID := map[string]*correction.Submission{}
	for _, sub := range b.subs {
		subsByID[sub.ID] = sub
	}
	type target struct {
		sub   *correction.Submission
		grade GroupGrade
	}
	var targets []target
	seen := map[string]bool{}
	graded := 0
	for gi, g := range in.Grades {
		if g.Points < 0 || g.Points > q.Points || math.Abs(g.Points*100-math.Round(g.Points*100)) > 1e-6 {
			return nil, lessonplan.Invalid(fmt.Sprintf("nota fora de 0 a %s", formatMax(q.Points)),
				lessonplan.FieldError{Field: fmt.Sprintf("grades[%d].points", gi), Reason: "out_of_range"})
		}
		if len(g.SubmissionIDs) == 0 {
			return nil, lessonplan.Invalid("grupo sem aluno", lessonplan.FieldError{Field: fmt.Sprintf("grades[%d].submission_ids", gi), Reason: "required"})
		}
		for _, id := range g.SubmissionIDs {
			sub, ok := subsByID[id]
			if !ok || answerText(sub, idx) == "" {
				return nil, lessonplan.NotFound("submissão não encontrada nesta turma")
			}
			if seen[id] {
				return nil, lessonplan.Invalid("aluno repetido em dois grupos", lessonplan.FieldError{Field: "grades", Reason: "duplicate"})
			}
			seen[id] = true
			if sub.Status == correction.StatusGraded {
				graded++
			}
			targets = append(targets, target{sub, g})
		}
	}
	if graded > 0 && !in.ConfirmGraded {
		return nil, lessonplan.Conflict(fmt.Sprintf("%d aluno(s) já tinham a correção concluída. Confirme para mudar a nota deles.", graded))
	}
	keys := allKeysFromAssessmentItems(b.asm.Items)
	res := &ConcludeResult{}
	cacheByNorm := map[string]opengrade.Entry{}
	now := s.clock.Now()
	for _, t := range targets {
		sub, g := t.sub, t.grade
		if err := s.checkLock(ctx, actor.TenantID, sub); err != nil {
			res.Locked = append(res.Locked, sub.StudentName)
			continue
		}
		current, _ := itemScore(sub, idx)
		source, comment := correction.SourceTeacher, strings.TrimSpace(g.Comment)
		cacheSrc, cacheBy := correction.ScoreSource(""), ""
		if g.Accepted && current.Source != correction.SourcePending && current.Points == g.Points {
			source, cacheSrc, cacheBy = current.Source, current.CacheSource, current.CacheTeacher
			if source == correction.SourceSheet {
				source = correction.SourceTeacher
			}
			if comment == "" {
				comment = current.Comment
			}
		}
		if g.Points >= q.Points {
			comment = ""
		}
		before := stateOf(sub)
		items := mergeItemScores(keys, sub, map[int]correction.ItemScore{idx: {
			Points: g.Points, Comment: comment, Source: source, Reviewed: true, CacheSource: cacheSrc, CacheTeacher: cacheBy,
		}})
		final := sub.Status == correction.StatusGraded || allOpenReviewed(keys, sub, items)
		feedback := sub.Feedback
		if final {
			if sub.Status != correction.StatusGraded || hasAutoSummary(feedback) {
				feedback = mergeGradeFeedback(feedback, correction.SummaryFromItems(items, true))
			}
		} else {
			feedback = mergeGradeFeedback(feedback, correction.SummaryFromItems(items, false))
		}
		wasGraded := sub.Status == correction.StatusGraded
		if err := sub.GradeItems(items, feedback, final, now); err != nil {
			return nil, err
		}
		if err := s.repo.UpdateSubmission(ctx, sub); err != nil {
			return nil, err
		}
		res.Saved++
		if final && !wasGraded {
			res.Finalized++
		}
		if final {
			s.recordGrade(ctx, actor, sub, before, b.asm.Title, audit.OriginApp)
		}
		norm := opengrade.Normalize(answerText(sub, idx))
		cacheByNorm[norm] = opengrade.Entry{
			Key: opengrade.CacheKey(actor.TenantID, q, norm), TenantID: actor.TenantID, AssessmentID: b.asm.ID,
			ItemIndex: idx, Points: g.Points, Comment: comment, Source: opengrade.SourceTeacher, TeacherID: actor.UserID, UpdatedAt: now,
		}
	}
	s.saveTeacherEntries(ctx, cacheByNorm)
	return res, nil
}

func formatMax(v float64) string {
	return strings.TrimSuffix(strings.TrimSuffix(fmt.Sprintf("%.2f", v), "0"), ".0")
}

// allOpenReviewed diz se toda discursiva respondida da submissão está revisada.
// Em branco vale 0 sem revisão (RN-P3-06).
func allOpenReviewed(keys []correction.ItemKey, sub *correction.Submission, items []correction.ItemScore) bool {
	byIdx := map[int]correction.ItemScore{}
	for _, it := range items {
		byIdx[it.ItemIndex] = it
	}
	for _, k := range keys {
		if k.Type != string(question.TypeOpen) || answerText(sub, k.ItemIndex) == "" {
			continue
		}
		if !byIdx[k.ItemIndex].Reviewed {
			return false
		}
	}
	return true
}

// saveTeacherEntries grava a nota do professor no cache. Falha aqui não
// desfaz a correção: o cache é economia, não a nota.
func (s *Service) saveTeacherEntries(ctx context.Context, byNorm map[string]opengrade.Entry) {
	if s.cache == nil || len(byNorm) == 0 {
		return
	}
	entries := make([]opengrade.Entry, 0, len(byNorm))
	for _, e := range byNorm {
		entries = append(entries, e)
	}
	_ = s.cache.SaveOpenGrades(context.WithoutCancel(ctx), entries)
}

// teacherEntriesFor monta as notas do professor de uma submissão corrigida
// aluno a aluno, para o cache (RN-P3-13): só discursivas respondidas.
func teacherEntriesFor(tenantID, teacherID string, asm *assessment.Assessment, sub *correction.Submission, open map[int]float64, comments map[int]string, now time.Time) map[string]opengrade.Entry {
	out := map[string]opengrade.Entry{}
	for idx, p := range open {
		if idx < 0 || idx >= len(asm.Items) || asm.Items[idx].Type != question.TypeOpen {
			continue
		}
		text := answerText(sub, idx)
		if text == "" {
			continue
		}
		q := questionOf(asm.Items[idx])
		key := opengrade.CacheKey(tenantID, q, opengrade.Normalize(text))
		out[key] = opengrade.Entry{Key: key, TenantID: tenantID, AssessmentID: asm.ID, ItemIndex: idx, Points: p,
			Comment: comments[idx], Source: opengrade.SourceTeacher, TeacherID: teacherID, UpdatedAt: now}
	}
	return out
}

// errorMessage é a mensagem do erro para a tela, sem detalhe interno.
func errorMessage(err error) string {
	var e *lessonplan.Error
	if errors.As(err, &e) {
		return e.Message
	}
	return "a IA não respondeu"
}
