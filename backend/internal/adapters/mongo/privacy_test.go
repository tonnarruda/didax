package mongo_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	appprivacy "github.com/tonnarruda/didax/backend/internal/app/privacy"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
	"github.com/tonnarruda/didax/backend/internal/domain/privacy"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F4-03. Ana Souza (usr_ana_aluna, com conta) está na 7º A e na 7º B; tem
// correção com resposta, comentário, devolutiva e digitalização, leitura com
// áudio, chamada, boletim e uma linha no histórico. Bia Lima, na mesma turma,
// não pode ser tocada.
func seedPrivacyStudent(t *testing.T, repo *mongoadapter.Repo) {
	t.Helper()
	ctx := context.Background()
	for _, id := range []string{"cls_7a", "cls_7b"} {
		c, err := classroom.New(id, tenant, "usr_prof", strings.ToUpper(id[4:]), "7º ano", "Ciências", t0)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
		if id == "cls_7b" {
			// Uma matrícula ativa por ano (MT-02): a 7º B é do ano anterior.
			c.SchoolYear--
		}
		enrollRoster(t, repo, c, classroom.Student{ID: "usr_ana_aluna", Name: "Ana Souza", Email: "ana.souza@aluno.didax"}, classroom.Student{ID: "stu_bia", Name: "Bia Lima"})
	}
	if err := repo.InsertUser(ctx, &identity.User{ID: "usr_ana_aluna", Email: "ana.souza@aluno.didax", Username: "ana.souza",
		Name: "Ana Souza", Role: lessonplan.RoleStudent, TenantID: tenant, Status: identity.StatusActive, CreatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	for i, st := range []struct{ id, name string }{{"usr_ana_aluna", "Ana Souza"}, {"stu_bia", "Bia Lima"}} {
		s, err := correction.New("sub_p"+string(rune('0'+i)), tenant, "usr_prof", correction.Input{AssessmentID: "asm_1", ClassID: "cls_7a",
			StudentID: st.id, StudentName: st.name, Answers: []correction.Answer{{ItemIndex: 0, Text: "minha resposta"}},
			Attachments: []correction.Attachment{{Name: "prova.pdf", ContentType: "application/pdf", StorageKey: "scan/" + st.id}}}, t0)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.GradeItems([]correction.ItemScore{{ItemIndex: 0, Points: 1, Max: 2, Comment: "faltou a unidade", QuestionID: "q1", SkillCodes: []string{"EF07CI01"}}},
			"Bom trabalho, "+st.name, true, t0); err != nil {
			t.Fatal(err)
		}
		if err := repo.InsertSubmission(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	for _, st := range []string{"usr_ana_aluna", "stu_bia"} {
		o, err := observation.New("obs_"+st, tenant, "cls_7a", st, lessonplan.Actor{UserID: "usr_prof", Name: "Prof. Rui", Role: lessonplan.RoleProfessor, TenantID: tenant},
			"Precisa de apoio na leitura", "EF07LP01", t0)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.InsertObservation(ctx, o); err != nil {
			t.Fatal(err)
		}
	}
	// Intervenção (F2-08) com a Ana e a Bia.
	itv, err := intervention.New("itv_1", tenant, &diagnosis.Snapshot{ClassID: "cls_7a", Subject: "Ciências", SkillCodes: []string{"EF07LP01"},
		Students: []diagnosis.SnapshotStudent{
			{StudentID: "usr_ana_aluna", SkillCode: "EF07LP01", Status: diagnosis.StatusDifficulty, Percent: 20},
			{StudentID: "stu_bia", SkillCode: "EF07LP01", Status: diagnosis.StatusHypothesis, Percent: 60},
		}}, []string{"usr_ana_aluna", "stu_bia"}, "", "Grupo de leitura às terças", "usr_prof", "Prof. Rui", "usr_prof", t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertIntervention(ctx, itv); err != nil {
		t.Fatal(err)
	}
	sess, err := attendance.New("att_1", tenant, "cls_7a", "Ciências", "usr_prof", "2026-03-10",
		[]attendance.Mark{{StudentID: "usr_ana_aluna", Present: false}, {StudentID: "stu_bia", Present: true}}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertAttendance(ctx, sess); err != nil {
		t.Fatal(err)
	}
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	avg := 6.5
	for _, doc := range []struct {
		coll string
		v    bson.M
	}{
		{mongoadapter.CollPeriodResults, bson.M{"tenant_id": tenant, "class_id": "cls_7a", "subject": "Ciências", "period_id": "2026-1", "student_id": "usr_ana_aluna", "student_name": "Ana Souza", "average": avg, "version": 1}},
		{mongoadapter.CollPeriodResults, bson.M{"tenant_id": tenant, "class_id": "cls_7a", "subject": "Ciências", "period_id": "2026-1", "student_id": "stu_bia", "student_name": "Bia Lima", "average": 8.0, "version": 1}},
		{mongoadapter.CollSchoolAudit, bson.M{"_id": "aud_1", "tenant_id": tenant, "action": "grade.change", "target": "submission:sub_p0", "target_label": "Prova 1 · Ana Souza", "at": t0}},
		{mongoadapter.CollSchoolAudit, bson.M{"_id": "aud_2", "tenant_id": tenant, "action": "grade.change", "target": "submission:sub_p1", "target_label": "Prova 1 · Bia Lima", "at": t0}},
		{mongoadapter.CollSchoolAudit, bson.M{"_id": "aud_3", "tenant_id": tenant, "action": "lgpd.exportar", "target": "student:usr_ana_aluna", "target_label": "Ana Souza", "at": t0}},
		{mongoadapter.CollRefreshSessions, bson.M{"_id": "tok_1", "user_id": "usr_ana_aluna", "family_id": "f1"}},
		{mongoadapter.CollAvatars, bson.M{"tenant_id": tenant, "user_id": "usr_ana_aluna", "content_type": "image/png"}},
	} {
		if _, err := raw.Collection(doc.coll).InsertOne(ctx, doc.v); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStudentFootprint(t *testing.T) {
	repo := setup(t)
	seedPrivacyStudent(t, repo)
	f, err := repo.StudentFootprint(context.Background(), tenant, "usr_ana_aluna")
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "Ana Souza" || f.Email != "ana.souza@aluno.didax" || len(f.Classes) != 2 || f.Account == nil ||
		len(f.Submissions) != 1 || len(f.Attendance) != 1 || f.Attendance[0].Present || len(f.Results) != 1 || !f.HasHistory() ||
		len(f.Observations) != 1 || f.Observations[0].StudentID != "usr_ana_aluna" ||
		len(f.Interventions) != 1 || f.Interventions[0].ID != "itv_1" {
		t.Fatalf("pegada = %+v", f)
	}
	if f.Submissions[0].StudentID != "usr_ana_aluna" {
		t.Fatal("dado de outro aluno na pegada")
	}
	// Outra escola não vê o aluno.
	other, err := repo.StudentFootprint(context.Background(), "sch_outra", "usr_ana_aluna")
	if err != nil || other.Name != "" || other.HasHistory() || other.Account != nil {
		t.Fatalf("outra escola = %+v, %v", other, err)
	}
}

func TestAnonymizeStudent(t *testing.T) {
	repo := setup(t)
	seedPrivacyStudent(t, repo)
	ctx := context.Background()
	alias := privacy.Alias(tenant, "usr_ana_aluna")
	rep, err := repo.AnonymizeStudent(ctx, tenant, "usr_ana_aluna", "Ana Souza", alias)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Classes != 2 || rep.Submissions != 1 || rep.Results != 1 || rep.AuditEntries != 2 || rep.Account != 1 || rep.Sessions != 1 || rep.Observations != 1 {
		t.Fatalf("relatório = %+v", rep)
	}
	if strings.Join(rep.ScanFiles, ",") != "scan/usr_ana_aluna" {
		t.Fatalf("arquivos a apagar = %v", rep.ScanFiles)
	}

	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	// Nenhum documento da escola guarda mais o nome ou o e-mail da Ana.
	for _, coll := range []string{mongoadapter.CollClasses, mongoadapter.CollSubmissions,
		mongoadapter.CollPeriodResults, mongoadapter.CollSchoolAudit, mongoadapter.CollUsers} {
		cur, err := raw.Collection(coll).Find(ctx, bson.M{})
		if err != nil {
			t.Fatal(err)
		}
		var docs []bson.M
		if err := cur.All(ctx, &docs); err != nil {
			t.Fatal(err)
		}
		for _, d := range docs {
			b, _ := bson.MarshalExtJSON(d, false, false)
			if s := string(b); strings.Contains(s, "Ana Souza") || strings.Contains(s, "ana.souza") {
				t.Errorf("%s ainda guarda a Ana: %s", coll, s)
			}
		}
	}
	f, err := repo.StudentFootprint(ctx, tenant, "usr_ana_aluna")
	if err != nil {
		t.Fatal(err)
	}
	sub := f.Submissions[0]
	// O registro da vida escolar fica, sob o código: nota, pontos e habilidade.
	if f.Name != alias || f.Email != "" || f.Account != nil || len(f.Results) != 1 || *f.Results[0].Average != 6.5 ||
		len(f.Attendance) != 1 || sub.Score == nil || *sub.Score != 5 || sub.ItemScores[0].Points != 1 || sub.ItemScores[0].SkillCodes[0] != "EF07CI01" {
		t.Fatalf("registro escolar depois de anonimizar = %+v / %+v", f, sub)
	}
	// O que não é registro escolar sai.
	if len(sub.Answers) != 0 || sub.Feedback != "" || sub.ItemScores[0].Comment != "" || len(sub.Attachments) != 0 || sub.StudentName != alias {
		t.Fatalf("correção depois de anonimizar = %+v", sub)
	}
	for coll, filter := range map[string]bson.M{
		mongoadapter.CollRefreshSessions: {"user_id": "usr_ana_aluna"},
		mongoadapter.CollAvatars:         {"tenant_id": tenant, "user_id": "usr_ana_aluna"},
	} {
		if n, _ := raw.Collection(coll).CountDocuments(ctx, filter); n != 0 {
			t.Errorf("%s: %d documentos da conta apagada", coll, n)
		}
	}
	var audit bson.M
	if err := raw.Collection(mongoadapter.CollSchoolAudit).FindOne(ctx, bson.M{"_id": "aud_1"}).Decode(&audit); err != nil || audit["target_label"] != "Prova 1 · "+alias {
		t.Fatalf("histórico = %v, %v", audit, err)
	}

	// A Bia não foi tocada.
	bia, err := repo.StudentFootprint(ctx, tenant, "stu_bia")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Observations) != 0 {
		t.Fatalf("observações depois de anonimizar = %+v", f.Observations)
	}
	if bia.Name != "Bia Lima" || len(bia.Observations) != 1 || len(bia.Submissions[0].Answers) != 1 || bia.Submissions[0].Feedback == "" || len(bia.Results) != 1 {
		t.Fatalf("Bia mudou: %+v", bia)
	}
	if err := raw.Collection(mongoadapter.CollSchoolAudit).FindOne(ctx, bson.M{"_id": "aud_2"}).Decode(&audit); err != nil || audit["target_label"] != "Prova 1 · Bia Lima" {
		t.Fatalf("histórico da Bia = %v", audit)
	}

	// Rodar de novo não quebra nem acha arquivo.
	again, err := repo.AnonymizeStudent(ctx, tenant, "usr_ana_aluna", alias, alias)
	if err != nil || len(again.ScanFiles) != 0 || again.Account != 0 {
		t.Fatalf("segunda anonimização = %+v, %v", again, err)
	}
}

func TestDeleteStudentWithoutHistory(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	c, err := classroom.New("cls_9a", tenant, "usr_prof", "9º A", "9º ano", "Ciências", t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	enrollRoster(t, repo, c, classroom.Student{ID: "stu_dup", Name: "Caio Duplicado"}, classroom.Student{ID: "stu_ok", Name: "Caio Certo"})
	f, err := repo.StudentFootprint(ctx, tenant, "stu_dup")
	if err != nil || f.HasHistory() || f.Name != "Caio Duplicado" {
		t.Fatalf("pegada = %+v, %v", f, err)
	}
	rep, err := repo.DeleteStudent(ctx, tenant, "stu_dup")
	if err != nil || rep.Classes != 1 || rep.Account != 0 {
		t.Fatalf("exclusão = %+v, %v", rep, err)
	}
	got, err := repo.FindClassByID(ctx, tenant, "cls_9a")
	if err != nil || len(got.Students) != 1 || got.Students[0].ID != "stu_ok" {
		t.Fatalf("turma depois da exclusão = %+v, %v", got, err)
	}
}

// Ponta a ponta: o serviço sobre o Mongo real. Antes de anonimizar, a
// exportação traz o nome, a resposta e a devolutiva; depois, nada que
// identifique a Ana, mas as notas continuam.
func TestPrivacyServiceExportAfterAnonymize(t *testing.T) {
	repo := setup(t)
	seedPrivacyStudent(t, repo)
	ctx := context.Background()
	svc := appprivacy.New(repo, repo, nil, &sys.FixedClock{T: t0})
	admin := lessonplan.Actor{UserID: "usr_dir", Name: "Dir.", Role: lessonplan.RoleAdmin, TenantID: tenant}
	before, err := svc.Export(ctx, admin, "usr_ana_aluna")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(before)
	if !strings.Contains(string(b), "Ana Souza") || !strings.Contains(string(b), "minha resposta") || before.Account == nil {
		t.Fatalf("exportação antes = %s", b)
	}
	if _, err := svc.Anonymize(ctx, admin, "usr_ana_aluna", "ana souza"); err != nil {
		t.Fatal(err)
	}
	after, err := svc.Export(ctx, admin, "usr_ana_aluna")
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(after)
	for _, leak := range []string{"Ana Souza", "ana.souza", "minha resposta", "Bom trabalho", "faltou a unidade", "prova.pdf"} {
		if strings.Contains(string(a), leak) {
			t.Errorf("a exportação depois da anonimização ainda traz %q", leak)
		}
	}
	if after.Student.Name != privacy.Alias(tenant, "usr_ana_aluna") || len(after.Answers) != 1 || *after.Answers[0].Score != 5 || len(after.ReportCards) != 1 {
		t.Fatalf("exportação depois = %s", a)
	}
	if _, err := svc.Delete(ctx, admin, "usr_ana_aluna", after.Student.Name); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("excluir aluno com histórico: %v", err)
	}
}

// Letramento e Fluência: o texto, a foto e a voz da Ana saem; a nota, o nível
// e os indicadores ficam. O que é da Bia não muda.
func TestAnonymizeWritingsAndReadings(t *testing.T) {
	repo := setup(t)
	seedPrivacyStudent(t, repo)
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	eval := bson.M{"strengths": bson.A{"cita segredo"}, "difficulties": bson.A{}, "next_steps": bson.A{}, "rewrite_guidance": "segredo",
		"criteria": bson.A{bson.M{"key": "c1", "level_code": "N2", "points": 2, "evidence": bson.A{bson.M{"quote": "segredo", "comment": "x"}}, "justification": "segredo", "feedback": "segredo"}}}
	for _, st := range []struct{ id, name string }{{"usr_ana_aluna", "Ana Souza"}, {"stu_bia", "Bia Lima"}} {
		for coll, v := range map[string]bson.M{
			mongoadapter.CollWritingSubmissions: {"_id": "wsub_" + st.id, "tenant_id": tenant, "activity_id": "act_1", "student_id": st.id, "student_name": st.name, "class_id": "cls_7a",
				"draft_content": "segredo", "transcription": "segredo", "file_keys": bson.A{"foto/" + st.id}, "file_types": bson.A{"image/png"}, "status": "completed"},
			mongoadapter.CollWritingVersions:       {"_id": "wver_" + st.id, "tenant_id": tenant, "submission_id": "wsub_" + st.id, "number": 1, "content": "segredo", "word_count": 1},
			mongoadapter.CollProcessingJobs:        {"_id": "job_" + st.id, "tenant_id": tenant, "submission_id": "wsub_" + st.id, "idempotency_key": st.id, "status": "queued"},
			mongoadapter.CollAssessmentResults:     {"_id": "res_" + st.id, "tenant_id": tenant, "student_id": st.id, "submission_id": "wsub_" + st.id, "version_id": "wver_" + st.id, "ai_output": eval, "final": eval, "overall_score": 7.5, "teacher_comment": "segredo"},
			mongoadapter.CollLiteracyInterventions: {"_id": "lit_" + st.id, "tenant_id": tenant, "student_ids": bson.A{st.id}, "class_id": "cls_7a", "evidence": "segredo", "justification": "segredo", "goal": "pontuar"},
		} {
			if _, err := raw.Collection(coll).InsertOne(ctx, v); err != nil {
				t.Fatal(coll, err)
			}
		}
		an := func() *fluency.Analysis {
			return &fluency.Analysis{Metrics: fluency.Metrics{PCPM: 80}, Tokens: []fluency.Token{{Expected: "gato", Spoken: "segredo"}}}
		}
		if err := repo.InsertFluencySession(ctx, &fluency.Session{ID: "flu_" + st.id, TenantID: tenant, ClassID: "cls_7a", StudentRef: st.id, IdempotencyKey: st.id,
			State: fluency.StateConsolidated, AudioMeta: fluency.AudioMeta{ObjectKey: "voz/" + st.id, Checksum: "abc", DurationS: 60},
			AIDraft: an(), Current: an(), FinalSnapshot: an(), CreatedAt: t0}); err != nil {
			t.Fatal(err)
		}
	}
	f, err := repo.StudentFootprint(ctx, tenant, "usr_ana_aluna")
	if err != nil || f.Writings != 1 || len(f.Readings) != 1 {
		t.Fatalf("pegada = %+v, %v", f, err)
	}
	alias := privacy.Alias(tenant, "usr_ana_aluna")
	rep, err := repo.AnonymizeStudent(ctx, tenant, "usr_ana_aluna", "Ana Souza", alias)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Writings != 1 || rep.Readings != 1 || strings.Join(rep.WritingFiles, ",") != "foto/usr_ana_aluna" || strings.Join(rep.ReadingFiles, ",") != "voz/usr_ana_aluna" {
		t.Fatalf("relatório = %+v", rep)
	}
	for _, coll := range []string{mongoadapter.CollWritingSubmissions, mongoadapter.CollWritingVersions, mongoadapter.CollProcessingJobs,
		mongoadapter.CollAssessmentResults, mongoadapter.CollLiteracyInterventions, mongoadapter.CollFluencySessions} {
		cur, err := raw.Collection(coll).Find(ctx, bson.M{})
		if err != nil {
			t.Fatal(err)
		}
		var docs []bson.M
		if err := cur.All(ctx, &docs); err != nil {
			t.Fatal(err)
		}
		bia := false
		for _, d := range docs {
			b, _ := bson.MarshalExtJSON(d, false, false)
			s := string(b)
			if strings.Contains(s, "stu_bia") {
				bia = bia || strings.Contains(s, "segredo") || coll == mongoadapter.CollProcessingJobs
				continue
			}
			for _, leak := range []string{"segredo", "Ana Souza", "foto/", "voz/"} {
				if strings.Contains(s, leak) {
					t.Errorf("%s ainda guarda %q: %s", coll, leak, s)
				}
			}
		}
		if !bia {
			t.Errorf("%s: o dado da Bia mudou", coll)
		}
	}
	var res bson.M
	if err := raw.Collection(mongoadapter.CollAssessmentResults).FindOne(ctx, bson.M{"_id": "res_usr_ana_aluna"}).Decode(&res); err != nil || res["overall_score"] != 7.5 {
		t.Fatalf("a nota saiu junto: %v %v", res, err)
	}
	s, err := repo.FindFluencySession(ctx, tenant, "flu_usr_ana_aluna")
	if err != nil || s.State != fluency.StateAudioPurged || s.FinalSnapshot == nil || s.FinalSnapshot.Metrics.PCPM != 80 {
		t.Fatalf("leitura = %+v, %v", s, err)
	}
	again, err := repo.AnonymizeStudent(ctx, tenant, "usr_ana_aluna", alias, alias)
	if err != nil || len(again.WritingFiles)+len(again.ReadingFiles) != 0 {
		t.Fatalf("segunda anonimização = %+v, %v", again, err)
	}
}
