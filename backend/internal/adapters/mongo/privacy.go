package mongo

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// StudentFootprint lê tudo o que a escola guarda de um aluno (F4-03).
func (r *Repo) StudentFootprint(ctx context.Context, tenantID, studentID string) (*ports.StudentFootprint, error) {
	fail := func(what string, err error) (*ports.StudentFootprint, error) {
		return nil, lessonplan.Internal("falha ao ler "+what+" do aluno", err)
	}
	f := &ports.StudentFootprint{StudentID: studentID}

	// Cadastro do aluno e as turmas das matrículas dele (SPEC-025).
	if st, err := r.FindStudent(ctx, tenantID, studentID); err == nil {
		f.Name, f.Email = st.Name, st.Email
	} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return fail("o cadastro", err)
	}
	enr, err := r.ListEnrollmentsByStudent(ctx, tenantID, studentID)
	if err != nil {
		return fail("as matrículas", err)
	}
	classIDs := []string{}
	for _, e := range enr {
		classIDs = append(classIDs, e.ClassID)
	}
	if len(classIDs) > 0 {
		cur, err := r.classes.Find(ctx, bson.M{"tenant_id": tenantID, "_id": bson.M{"$in": classIDs}})
		if err != nil {
			return fail("as turmas", err)
		}
		var classes []classDoc
		if err := cur.All(ctx, &classes); err != nil {
			return fail("as turmas", err)
		}
		for _, d := range classes {
			f.Classes = append(f.Classes, fromClassDoc(d))
		}
		if err := r.hydrate(ctx, f.Classes); err != nil {
			return fail("as turmas", err)
		}
	}

	var u userDoc
	err = r.users.FindOne(ctx, bson.M{"_id": studentID, "tenant_id": tenantID, "role": string(lessonplan.RoleStudent)}).Decode(&u)
	switch {
	case err == nil:
		f.Account = u.toDomain()
		if f.Name == "" {
			f.Name = u.Name
		}
		if f.Email == "" {
			f.Email = u.Email
		}
	case !errors.Is(err, mongo.ErrNoDocuments):
		return fail("a conta", err)
	}

	cur, err := r.submissions.Find(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return fail("as correções", err)
	}
	var subs []submissionDoc
	if err := cur.All(ctx, &subs); err != nil {
		return fail("as correções", err)
	}
	for _, d := range subs {
		f.Submissions = append(f.Submissions, fromSubmissionDoc(d))
	}
	sort.Slice(f.Submissions, func(i, j int) bool { return f.Submissions[i].CreatedAt.Before(f.Submissions[j].CreatedAt) })

	cur, err = r.attendance.Find(ctx, bson.M{"tenant_id": tenantID, "marks.student_id": studentID})
	if err != nil {
		return fail("a frequência", err)
	}
	var sessions []attendanceDoc
	if err := cur.All(ctx, &sessions); err != nil {
		return fail("a frequência", err)
	}
	for _, s := range sessions {
		for _, m := range s.Marks {
			if m.StudentID == studentID {
				f.Attendance = append(f.Attendance, ports.AttendanceMark{ClassID: s.ClassID, Subject: s.Subject, Date: s.Date, Present: m.Present})
			}
		}
	}
	sort.Slice(f.Attendance, func(i, j int) bool { return f.Attendance[i].Date < f.Attendance[j].Date })

	cur, err = r.legacyReadings.Find(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return fail("as leituras antigas", err)
	}
	var attempts []legacyReadingDoc
	if err := cur.All(ctx, &attempts); err != nil {
		return fail("as leituras antigas", err)
	}
	for _, d := range attempts {
		f.LegacyReadings = append(f.LegacyReadings, ports.LegacyReading{TaskID: d.TaskID, ClassID: d.ClassID, Transcript: d.Transcript,
			LevelLabel: d.LevelLabel, Feedback: d.Feedback, AudioKey: d.AudioKey, Score: d.Score, CreatedAt: d.CreatedAt})
	}

	cur, err = r.observations.Find(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}}))
	if err != nil {
		return fail("as observações", err)
	}
	var obs []observationDoc
	if err := cur.All(ctx, &obs); err != nil {
		return fail("as observações", err)
	}
	for _, d := range obs {
		f.Observations = append(f.Observations, fromObservationDoc(d))
	}

	cur, err = r.interventions.Find(ctx, bson.M{"tenant_id": tenantID, "student_ids": studentID},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}}))
	if err != nil {
		return fail("as intervenções", err)
	}
	var itvs []interventionDoc
	if err := cur.All(ctx, &itvs); err != nil {
		return fail("as intervenções", err)
	}
	for _, d := range itvs {
		f.Interventions = append(f.Interventions, fromInterventionDoc(d))
	}

	cur, err = r.results.Find(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return fail("o boletim", err)
	}
	var results []resultDoc
	if err := cur.All(ctx, &results); err != nil {
		return fail("o boletim", err)
	}
	for _, d := range results {
		f.Results = append(f.Results, ports.PeriodResultRow{ClassID: d.ClassID, Subject: d.Subject, PeriodID: d.PeriodID,
			Average: d.Average, Attendance: d.Attendance, Present: d.Present, Sessions: d.Sessions, Version: d.Version})
	}

	works, err := r.literacyWorksOf(ctx, tenantID, studentID)
	if err != nil {
		return nil, err
	}
	f.LiteracyWorks = works.count()
	return f, nil
}

// AnonymizeStudent troca o nome pelo código e apaga o que não é registro da
// vida escolar. As notas, a frequência e o boletim ficam, sob o código.
func (r *Repo) AnonymizeStudent(ctx context.Context, tenantID, studentID, name, alias string) (ports.ErasureReport, error) {
	var rep ports.ErasureReport
	fail := func(what string, err error) (ports.ErasureReport, error) {
		return rep, lessonplan.Internal("falha ao anonimizar "+what, err)
	}

	works, err := r.literacyWorksOf(ctx, tenantID, studentID)
	if err != nil {
		return rep, err
	}
	// Antes de mudar qualquer coisa: com tarefa em andamento, nada é alterado.
	if err := r.stopLiteracyJobs(ctx, tenantID, works); err != nil {
		return rep, err
	}

	// Arquivos antes de apagar as referências: o serviço apaga depois.
	cur, err := r.submissions.Find(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return fail("as correções", err)
	}
	var subs []submissionDoc
	if err := cur.All(ctx, &subs); err != nil {
		return fail("as correções", err)
	}
	subTargets := make([]string, 0, len(subs))
	for _, s := range subs {
		subTargets = append(subTargets, "submission:"+s.ID)
		for _, a := range s.Attachments {
			if a.StorageKey != "" {
				rep.ScanFiles = append(rep.ScanFiles, a.StorageKey)
			}
		}
	}
	cur, err = r.legacyReadings.Find(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID, "audio_key": bson.M{"$gt": ""}})
	if err != nil {
		return fail("as leituras antigas", err)
	}
	var attempts []legacyReadingDoc
	if err := cur.All(ctx, &attempts); err != nil {
		return fail("as leituras antigas", err)
	}
	for _, a := range attempts {
		rep.AudioFiles = append(rep.AudioFiles, a.AudioKey)
	}

	if rep.SheetPages, err = r.eraseStudentSheets(ctx, tenantID, studentID, &rep.ScanFiles); err != nil {
		return rep, err
	}

	// O nome some do cadastro do aluno; as turmas o leem pela matrícula
	// (SPEC-025), então todas mostram o código.
	res, err := r.studentsColl().UpdateOne(ctx, bson.M{"_id": studentID, "tenant_id": tenantID},
		bson.M{"$set": bson.M{"name": alias, "name_key": student.Key(alias), "email": ""}})
	if err != nil {
		return fail("o cadastro", err)
	}
	if res.ModifiedCount > 0 {
		classes, err := r.enrollmentsColl().Distinct(ctx, "class_id", bson.M{"tenant_id": tenantID, "student_id": studentID})
		if err != nil {
			return fail("as matrículas", err)
		}
		rep.Classes = len(classes)
	}

	res, err = r.submissions.UpdateMany(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID}, bson.A{
		bson.M{"$set": bson.M{"student_name": alias, "answers": bson.A{}, "feedback": "", "attachments": bson.A{},
			// Mantém pontos e habilidades por questão; apaga só o comentário.
			"item_scores": bson.M{"$map": bson.M{"input": bson.M{"$ifNull": bson.A{"$item_scores", bson.A{}}}, "as": "it",
				"in": bson.M{"$mergeObjects": bson.A{"$$it", bson.M{"comment": ""}}}}}}},
	})
	if err != nil {
		return fail("as correções", err)
	}
	rep.Submissions = int(res.ModifiedCount)

	res, err = r.legacyReadings.UpdateMany(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID},
		bson.M{"$set": bson.M{"student_name": alias, "transcript": "", "feedback": "", "errors": bson.A{}, "audio_key": ""}})
	if err != nil {
		return fail("as leituras antigas", err)
	}
	rep.LegacyReadings = int(res.ModifiedCount)

	res, err = r.results.UpdateMany(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID},
		bson.M{"$set": bson.M{"student_name": alias}})
	if err != nil {
		return fail("o boletim", err)
	}
	rep.Results = int(res.ModifiedCount)

	// Observações pedagógicas (F2-05): dado sensível, não registro escolar.
	del, err := r.observations.DeleteMany(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return fail("as observações", err)
	}
	rep.Observations = int(del.DeletedCount)

	name = strings.TrimSpace(name)
	litTargets, err := r.anonymizeLiteracy(ctx, tenantID, studentID, name, alias, works, &rep)
	if err != nil {
		return rep, err
	}

	// Histórico: o nome no rótulo das notas do aluno e das operações sobre ele.
	if name != "" && name != alias {
		targets := append(append(subTargets, litTargets...), "student:"+studentID)
		cur, err = r.schoolAudit.Find(ctx, bson.M{"tenant_id": tenantID, "target": bson.M{"$in": targets}, "target_label": bson.M{"$regex": regexQuote(name)}})
		if err != nil {
			return fail("o histórico", err)
		}
		var entries []schoolAuditDoc
		if err := cur.All(ctx, &entries); err != nil {
			return fail("o histórico", err)
		}
		for _, e := range entries {
			if _, err := r.schoolAudit.UpdateOne(ctx, bson.M{"_id": e.ID, "tenant_id": tenantID},
				bson.M{"$set": bson.M{"target_label": strings.ReplaceAll(e.TargetLabel, name, alias)}}); err != nil {
				return fail("o histórico", err)
			}
			rep.AuditEntries++
		}
	}

	if rep.GuardianLinks, err = r.deleteGuardianLinks(ctx, tenantID, studentID); err != nil {
		return rep, err
	}
	n, sessions, err := r.deleteStudentAccount(ctx, tenantID, studentID)
	if err != nil {
		return rep, err
	}
	rep.Account, rep.Sessions = n, sessions
	return rep, nil
}

// DeleteStudent tira o aluno das turmas e apaga a conta dele.
func (r *Repo) DeleteStudent(ctx context.Context, tenantID, studentID string) (ports.ErasureReport, error) {
	var rep ports.ErasureReport
	var err error
	if rep.SheetPages, err = r.eraseStudentSheets(ctx, tenantID, studentID, &rep.ScanFiles); err != nil {
		return rep, err
	}
	// Sai das turmas: as matrículas e o cadastro do aluno são apagados.
	classes, err := r.enrollmentsColl().Distinct(ctx, "class_id", bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return rep, lessonplan.Internal("falha ao ler as matrículas do aluno", err)
	}
	rep.Classes = len(classes)
	if _, err := r.enrollmentsColl().DeleteMany(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID}); err != nil {
		return rep, lessonplan.Internal("falha ao tirar o aluno das turmas", err)
	}
	if _, err := r.studentsColl().DeleteOne(ctx, bson.M{"_id": studentID, "tenant_id": tenantID}); err != nil {
		return rep, lessonplan.Internal("falha ao apagar o cadastro do aluno", err)
	}
	del, err := r.observations.DeleteMany(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return rep, lessonplan.Internal("falha ao apagar as observações do aluno", err)
	}
	rep.Observations = int(del.DeletedCount)
	if rep.GuardianLinks, err = r.deleteGuardianLinks(ctx, tenantID, studentID); err != nil {
		return rep, err
	}
	n, sessions, err := r.deleteStudentAccount(ctx, tenantID, studentID)
	if err != nil {
		return rep, err
	}
	rep.Account, rep.Sessions = n, sessions
	return rep, nil
}

// eraseStudentSheets apaga as folhas de resposta e as páginas lidas do aluno
// (SPEC-021): a folha traz o nome e a página, a imagem da prova. A nota lançada
// fica na correção; as imagens vão para files, que o serviço apaga.
func (r *Repo) eraseStudentSheets(ctx context.Context, tenantID, studentID string, files *[]string) (int, error) {
	cur, err := r.scanPages.Find(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return 0, lessonplan.Internal("falha ao ler as folhas lidas do aluno", err)
	}
	var pages []scanPageDoc
	if err := cur.All(ctx, &pages); err != nil {
		return 0, lessonplan.Internal("falha ao ler as folhas lidas do aluno", err)
	}
	for _, p := range pages {
		if p.ImageKey != "" {
			*files = append(*files, p.ImageKey)
		}
	}
	del, err := r.scanPages.DeleteMany(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return 0, lessonplan.Internal("falha ao apagar as folhas lidas do aluno", err)
	}
	sheets, err := r.answerSheets.DeleteMany(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return int(del.DeletedCount), lessonplan.Internal("falha ao apagar as folhas de resposta do aluno", err)
	}
	return int(del.DeletedCount + sheets.DeletedCount), nil
}

// deleteGuardianLinks apaga os vínculos do aluno com responsáveis (F4-02):
// depois da anonimização ou da exclusão, nenhum responsável lê mais nada dele.
// Vem antes da conta, porque o aluno só com matrícula não tem conta.
func (r *Repo) deleteGuardianLinks(ctx context.Context, tenantID, studentID string) (int, error) {
	res, err := r.guardianLinks.DeleteMany(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return 0, lessonplan.Internal("falha ao apagar os vínculos com responsáveis", err)
	}
	return int(res.DeletedCount), nil
}

// deleteStudentAccount apaga a conta de aluno (só papel aluno, da escola) e o
// que pende dela: sessões, convites, foto, preferências e leituras de aviso.
func (r *Repo) deleteStudentAccount(ctx context.Context, tenantID, studentID string) (account, sessions int, err error) {
	res, err := r.users.DeleteOne(ctx, bson.M{"_id": studentID, "tenant_id": tenantID, "role": string(lessonplan.RoleStudent)})
	if err != nil {
		return 0, 0, lessonplan.Internal("falha ao apagar a conta do aluno", err)
	}
	if res.DeletedCount == 0 {
		return 0, 0, nil
	}
	s, err := r.refresh.DeleteMany(ctx, bson.M{"user_id": studentID})
	if err != nil {
		return 1, 0, lessonplan.Internal("falha ao encerrar as sessões do aluno", err)
	}
	for _, del := range []struct {
		coll   *mongo.Collection
		filter bson.M
	}{
		{r.invites, bson.M{"user_id": studentID}},
		{r.avatars, bson.M{"tenant_id": tenantID, "user_id": studentID}},
		{r.settings, bson.M{"tenant_id": tenantID, "user_id": studentID}},
		{r.notificationReads, bson.M{"tenant_id": tenantID, "owner_id": studentID}},
		{r.notifications, bson.M{"tenant_id": tenantID, "user_id": studentID}},
	} {
		if _, err := del.coll.DeleteMany(ctx, del.filter); err != nil {
			return 1, int(s.DeletedCount), lessonplan.Internal("falha ao apagar dados da conta do aluno", err)
		}
	}
	return 1, int(s.DeletedCount), nil
}

// optionsArrayFilter aplica o $[s] do update só ao elemento do aluno.
func optionsArrayFilter(filter bson.M) *options.UpdateOptions {
	return options.Update().SetArrayFilters(options.ArrayFilters{Filters: []any{filter}})
}

// CollLegacyReadings é a coleção da Fluência antiga (removida). Fica só para a
// LGPD (exportar e anonimizar) enquanto houver dado; nada novo é gravado nela.
const CollLegacyReadings = "fluency_attempts"

// legacyReadingDoc lê o que a LGPD precisa de uma leitura antiga.
type legacyReadingDoc struct {
	TaskID     string    `bson:"task_id"`
	ClassID    string    `bson:"class_id"`
	AudioKey   string    `bson:"audio_key"`
	Transcript string    `bson:"transcript"`
	LevelLabel string    `bson:"level_label"`
	Score      *float64  `bson:"score,omitempty"`
	Feedback   string    `bson:"feedback"`
	CreatedAt  time.Time `bson:"created_at"`
}
