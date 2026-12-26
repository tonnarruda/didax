package mongo_test

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	appliteracy "github.com/tonnarruda/didax/backend/internal/app/literacy"
	appprivacy "github.com/tonnarruda/didax/backend/internal/app/privacy"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/privacy"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// secret marca todo texto livre: nada com ele pode sobrar da Ana.
const secret = "SEGREDO"

// seedLiteracy dá a cada aluno uma redação publicada e uma em rascunho, uma
// leitura publicada (com versão anterior) e uma em revisão, e uma intervenção.
func seedLiteracy(t *testing.T, repo *mongoadapter.Repo, id, name string) {
	t.Helper()
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	text := secret + " de " + name
	ev := literacy.Evaluation{Strengths: []string{text}, Difficulties: []string{text}, NextSteps: []string{text}, RewriteGuidance: text,
		Criteria: []literacy.CriterionResult{{Key: "coesao", Name: "Coesão", LevelCode: "2", LevelLabel: "Básico", Points: 2, Justification: text, Feedback: text,
			Evidence: []literacy.Evidence{{Quote: text, Comment: text}}}}}
	for _, pub := range []bool{true, false} {
		sid := "wsb_" + id
		status, review := literacy.SubmissionCompleted, literacy.ReviewPublished
		if !pub {
			sid, status, review = sid+"_rasc", literacy.SubmissionEvaluating, literacy.ReviewPending
		}
		must(repo.InsertWritingSubmission(ctx, &literacy.Submission{ID: sid, TenantID: tenant, ActivityID: "act_" + sid, StudentID: id, StudentName: name, ClassID: "cls_7a",
			Status: status, DraftContent: text, Transcription: text, FailureReason: text, FileKeys: []string{"foto/" + sid}, FileTypes: []string{"image/png"}, CreatedAt: t0, UpdatedAt: t0}))
		must(repo.InsertWritingVersion(ctx, &literacy.Version{ID: "ver_" + sid, TenantID: tenant, SubmissionID: sid, Number: 1, Content: text, CreatedAt: t0}))
		must(repo.InsertLiteracyResult(ctx, &literacy.AssessmentResult{ID: "res_" + sid, TenantID: tenant, SubmissionID: sid, VersionID: "ver_" + sid, StudentID: id, AI: ev, Final: ev,
			Score: 7.5, Mastery: "basico", AttentionReasons: []string{text}, TeacherComment: text, ReviewStatus: review, Revisions: []literacy.Revision{{At: t0, By: "usr_prof", Reason: text}}, CreatedAt: t0, UpdatedAt: t0}))
		if _, err := repo.AddNotification(ctx, &notification.Notification{TenantID: tenant, UserID: "usr_prof", Key: "literacy_failed:" + sid, Kind: notification.KindLiteracyPending, Title: "A IA não conseguiu corrigir uma redação", Body: "Proposta · " + name, CreatedAt: t0, UpdatedAt: t0}); err != nil {
			t.Fatal(err)
		}
	}
	yes, choice := true, 2
	part := func(key string) literacy.ReadingPartResult {
		return literacy.ReadingPartResult{Part: literacy.PartText, AudioKey: key, AudioSeconds: 9, Words: []literacy.RecognizedWord{{Text: text}},
			Reviewed: []literacy.AlignedWord{{Op: literacy.OpSubstitution, Ref: "canoa", Read: text}},
			Analysis: &literacy.ReadingAnalysis{Model: "m", Version: "3", Transcript: text, At: t0}, Metrics: &literacy.ReadingMetrics{Correct: 16, WCPM: 90, Accuracy: 0.9}}
	}
	for _, st := range []literacy.ReadingAttemptStatus{literacy.ReadingPublished, literacy.ReadingCompleted} {
		rid := "rat_" + id + "_" + string(st)
		must(repo.InsertReadingAttempt(ctx, &literacy.ReadingAttempt{ID: rid, TenantID: tenant, ActivityID: "rac_" + rid, StudentID: id, StudentName: name, ClassID: "cls_7a", Status: st,
			Parts: []literacy.ReadingPartResult{part("audio/" + rid)}, Answers: []literacy.ReadingAnswer{{QuestionID: "q1", Choice: &choice, Text: text, Correct: &yes}},
			Adjustments: []literacy.Adjustment{{At: t0, By: "usr_prof", Field: "palavra:texto:1", Before: text, After: text, Reason: text}},
			// A versão 1 é da mesma gravação; a 2, de outra.
			Versions:  []literacy.ReadingVersion{{Number: 1, Reason: text, Parts: []literacy.ReadingPartResult{part("audio/" + rid)}}, {Number: 2, Reason: text, Parts: []literacy.ReadingPartResult{part("audio/" + rid + "/v2")}}},
			Checks:    []literacy.SampleCheck{{DrawID: "d1", At: t0, By: "usr_coord", Note: text}},
			CreatedAt: t0, UpdatedAt: t0}))
	}
	must(repo.InsertLiteracyIntervention(ctx, &literacy.Intervention{ID: "liv_" + id, TenantID: tenant, StudentIDs: []string{id}, ClassID: "cls_7a", Status: literacy.InterventionPlanned,
		Recommendation: literacy.Recommendation{Skill: "Coesão", Evidence: "Coesão: básico." + literacy.EvidenceQuotePrefix + text + "”.", Justification: name + " precisa de apoio", Goal: "Ligar frases"},
		History:        []literacy.InterventionEvent{{At: t0, By: "usr_prof", Note: name + " faltou"}}, CreatedAt: t0, UpdatedAt: t0}))
}

func literacyDump(t *testing.T, id string) string {
	t.Helper()
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, coll := range []string{mongoadapter.CollWritingSubmissions, mongoadapter.CollWritingVersions, mongoadapter.CollAssessmentResults, mongoadapter.CollReadingAttempts,
		mongoadapter.CollLiteracyInterventions, mongoadapter.CollNotifications, mongoadapter.CollSchoolAudit} {
		cur, err := raw.Collection(coll).Find(ctx, bson.M{})
		if err != nil {
			t.Fatal(err)
		}
		var docs []bson.D // ordenado: o texto é comparado antes e depois
		if err := cur.All(ctx, &docs); err != nil {
			t.Fatal(err)
		}
		for _, d := range docs {
			if j, _ := bson.MarshalExtJSON(d, false, false); strings.Contains(string(j), id) {
				b.WriteString(coll + " " + string(j) + "\n")
			}
		}
	}
	return b.String()
}

func TestAnonymizeLiteracy(t *testing.T) {
	repo := setup(t)
	seedPrivacyStudent(t, repo)
	seedLiteracy(t, repo, "usr_ana_aluna", "Ana Souza")
	seedLiteracy(t, repo, "stu_bia", "Bia Lima")
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Collection(mongoadapter.CollSchoolAudit).InsertOne(ctx, bson.M{"_id": "aud_lit", "tenant_id": tenant, "target": "literacy_result:res_wsb_usr_ana_aluna", "target_label": "Proposta · Ana Souza", "at": t0}); err != nil {
		t.Fatal(err)
	}
	bia := literacyDump(t, "stu_bia")
	f, err := repo.StudentFootprint(ctx, tenant, "usr_ana_aluna")
	if err != nil || f.LiteracyWorks != 5 {
		t.Fatalf("trabalhos = %+v %v", f, err)
	}

	// Com tarefa em andamento, nada muda.
	job := literacy.NewJob("ljb_1", tenant, literacy.JobRecognize, "wsb_usr_ana_aluna_rasc", "", "k1", "trc", time.Now())
	if _, _, err := repo.EnqueueLiteracyJob(ctx, job); err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimLiteracyJob(ctx, time.Now().Add(time.Second), time.Hour)
	if err != nil || claimed == nil {
		t.Fatalf("tarefa = %v %v", claimed, err)
	}
	alias := privacy.Alias(tenant, "usr_ana_aluna")
	if _, err := repo.AnonymizeStudent(ctx, tenant, "usr_ana_aluna", "Ana Souza", alias); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("com tarefa em andamento = %v", err)
	}
	if f, _ := repo.StudentFootprint(ctx, tenant, "usr_ana_aluna"); f.Name != "Ana Souza" || f.LiteracyWorks != 5 {
		t.Fatalf("mudou com tarefa em andamento: %+v", f)
	}
	claimed.Status, claimed.LeaseUntil = literacy.JobQueued, nil
	if err := repo.UpdateLiteracyJob(ctx, claimed); err != nil {
		t.Fatal(err)
	}

	rep, err := repo.AnonymizeStudent(ctx, tenant, "usr_ana_aluna", "Ana Souza", alias)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Writings != 2 || rep.Readings != 2 || len(rep.HandwritingFiles) != 2 {
		t.Fatalf("relatório = %+v", rep)
	}
	slices.Sort(rep.ReadingAudioFiles)
	if got := strings.Join(rep.ReadingAudioFiles, ","); got != "audio/rat_usr_ana_aluna_completed,audio/rat_usr_ana_aluna_completed/v2,audio/rat_usr_ana_aluna_published,audio/rat_usr_ana_aluna_published/v2" {
		t.Fatalf("áudios = %s", got)
	}
	left := literacyDump(t, "usr_ana_aluna")
	for _, leak := range []string{secret, "Ana Souza", "foto/", "audio/", "_rasc\"", "_completed"} {
		for line := range strings.Lines(left) {
			if strings.Contains(line, leak) && !strings.HasPrefix(line, mongoadapter.CollNotifications) {
				t.Errorf("sobrou %q: %s", leak, line)
			}
		}
	}
	if strings.Contains(left, "Ana Souza") {
		t.Errorf("nome em aviso ou histórico: %s", left)
	}
	if n, _ := raw.Collection(mongoadapter.CollProcessingJobs).CountDocuments(ctx, bson.M{"tenant_id": tenant}); n != 0 {
		t.Errorf("sobraram %d tarefas na fila", n)
	}

	// O registro escolar fica sob o código.
	res, err := repo.FindLiteracyResultByVersion(ctx, tenant, "ver_wsb_usr_ana_aluna")
	if err != nil || res.Score != 7.5 || res.Final.Criteria[0].LevelLabel != "Básico" || res.Final.Criteria[0].Points != 2 {
		t.Fatalf("nota da redação = %+v %v", res, err)
	}
	at, err := repo.FindReadingAttempt(ctx, tenant, "rat_usr_ana_aluna_published")
	if err != nil || at.StudentName != alias || at.Parts[0].Metrics.WCPM != 90 || *at.ComprehensionScore() != 1 || at.Parts[0].Analysis.Model != "m" || at.Revision() != 1 {
		t.Fatalf("leitura = %+v %v", at, err)
	}
	// Sem palavras guardadas, a tela não pode mostrar o texto todo como omissão.
	if al := at.Parts[0].Alignment(&literacy.ReadingActivity{Text: literacy.ReadingText{Content: "A canoa era pequena"}}); al != nil {
		t.Fatalf("alinhamento de leitura anonimizada = %+v", al)
	}
	if got := literacyDump(t, "stu_bia"); got != bia {
		t.Fatalf("a Bia mudou:\n%s\n%s", bia, got)
	}
	if again, err := repo.AnonymizeStudent(ctx, tenant, "usr_ana_aluna", alias, alias); err != nil || len(again.HandwritingFiles)+len(again.ReadingAudioFiles) != 0 {
		t.Fatalf("segunda anonimização = %+v %v", again, err)
	}
}

func TestExportLiteracy(t *testing.T) {
	repo := setup(t)
	seedPrivacyStudent(t, repo)
	seedLiteracy(t, repo, "usr_ana_aluna", "Ana Souza")
	seedLiteracy(t, repo, "stu_bia", "Bia Lima")
	ctx := context.Background()
	clock := &sys.FixedClock{T: t0}
	svc := appprivacy.New(repo, repo, nil, nil, clock).
		WithLiteracy(appliteracy.New(appliteracy.Deps{Activities: repo, Submissions: repo, Results: repo, Reading: repo, Interventions: repo, Clock: clock}))
	admin := lessonplan.Actor{UserID: "usr_dir", Name: "Dir.", Role: lessonplan.RoleAdmin, TenantID: tenant}
	got, err := svc.Export(ctx, admin, "usr_ana_aluna")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Writings) != 2 || got.Writings[0].Draft == "" || len(got.Readings) != 2 || len(got.LiteracyInterventions) != 1 {
		t.Fatalf("exportação = %+v", got)
	}
	if r := got.Readings[0]; !r.Parts[0].HasAudio || !strings.Contains(r.Parts[0].Transcript, secret) || *r.Parts[0].WCPM != 90 || len(r.Versions) != 2 {
		t.Fatalf("leitura exportada = %+v", r)
	}
	if b, _ := json.Marshal(got); strings.Contains(string(b), "Bia") {
		t.Fatal("dado de colega na exportação")
	}
	if _, err := svc.Anonymize(ctx, admin, "usr_ana_aluna", "Ana Souza"); err != nil {
		t.Fatal(err)
	}
	after, err := svc.Export(ctx, admin, "usr_ana_aluna")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(after); strings.Contains(string(b), secret) || strings.Contains(string(b), "Ana Souza") || len(after.Readings) != 1 || len(after.Writings) != 1 {
		t.Fatalf("exportação depois = %s", b)
	}
}
