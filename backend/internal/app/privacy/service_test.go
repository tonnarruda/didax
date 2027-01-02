package privacy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domain "github.com/tonnarruda/didax/backend/internal/domain/privacy"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const tenant = "sch_a"

var admin = lessonplan.Actor{UserID: "usr_dir", Name: "Dir. Davi", Role: lessonplan.RoleAdmin, TenantID: tenant}

type fakeStore struct {
	footprints map[string]*ports.StudentFootprint
	anonymized []string
	deleted    []string
}

func (f *fakeStore) StudentFootprint(_ context.Context, tenantID, id string) (*ports.StudentFootprint, error) {
	if fp, ok := f.footprints[tenantID+"/"+id]; ok {
		return fp, nil
	}
	return &ports.StudentFootprint{StudentID: id}, nil
}

func (f *fakeStore) AnonymizeStudent(_ context.Context, tenantID, id, name, alias string) (ports.ErasureReport, error) {
	f.anonymized = append(f.anonymized, id+"|"+name+"|"+alias)
	return ports.ErasureReport{Submissions: 1, ScanFiles: []string{"scan/1", "scan/2", "scan/3"},
		WritingFiles: []string{"foto/1"}, ReadingFiles: []string{"voz/1"}}, nil
}

func (f *fakeStore) DeleteStudent(_ context.Context, tenantID, id string) (ports.ErasureReport, error) {
	f.deleted = append(f.deleted, id)
	return ports.ErasureReport{Classes: 1}, nil
}

type fakeBlobs struct {
	deleted []string
	fail    string
}

func (b *fakeBlobs) Put(context.Context, string, []byte, string) error   { return nil }
func (b *fakeBlobs) Get(context.Context, string) ([]byte, string, error) { return nil, "", nil }
func (b *fakeBlobs) Delete(_ context.Context, k string) error {
	if k == b.fail {
		return errors.New("disco indisponível")
	}
	b.deleted = append(b.deleted, k)
	return nil
}

type fakeAudit struct{ entries []audit.Entry }

func (a *fakeAudit) Record(_ context.Context, _ lessonplan.Actor, e audit.Entry) {
	a.entries = append(a.entries, e)
}

func fixture() (*Service, *fakeStore, *fakeBlobs, *fakeAudit) {
	score := 7.0
	class := &classroom.Class{ID: "cls_7a", Name: "7º A", Grade: "7º ano"}
	store := &fakeStore{footprints: map[string]*ports.StudentFootprint{
		tenant + "/stu_ana": {StudentID: "stu_ana", Name: "Ana Souza", Email: "ana@aluno", Classes: []*classroom.Class{class},
			Submissions: []*correction.Submission{{AssessmentID: "asm_1", ClassID: "cls_7a", Status: correction.StatusGraded, Score: &score,
				Answers: []correction.Answer{{ItemIndex: 0, Text: "resposta"}}, Feedback: "Muito bem",
				ItemScores:  []correction.ItemScore{{ItemIndex: 0, Points: 1, Max: 2, Comment: "ok", SkillCodes: []string{"EF07CI01"}}},
				Attachments: []correction.Attachment{{Name: "prova.pdf", StorageKey: "scan/1"}}}},
			Attendance: []ports.AttendanceMark{{ClassID: "cls_7a", Date: "2026-03-10", Present: true}},
			Interventions: []*intervention.Intervention{{ID: "itv_1", ClassID: "cls_7a", Title: "Reforço de calor", SkillCodes: []string{"EF07CI02"},
				StudentIDs: []string{"stu_ana", "stu_bia"}, Notes: "Bia falta muito", ResponsibleName: "Prof. Rui", Status: intervention.StatusActive,
				ActivityIDs: []string{"asm_r"},
				Baseline: &diagnosis.Snapshot{Students: []diagnosis.SnapshotStudent{
					{StudentID: "stu_ana", SkillCode: "EF07CI02", Status: diagnosis.StatusDifficulty, Percent: 25},
					{StudentID: "stu_bia", SkillCode: "EF07CI02", Status: diagnosis.StatusHypothesis, Percent: 60},
				}}}}},
		tenant + "/stu_dup": {StudentID: "stu_dup", Name: "Caio Duplicado", Classes: []*classroom.Class{class}},
		// Só participou de uma intervenção (F2-08): também é registro escolar.
		tenant + "/stu_itv": {StudentID: "stu_itv", Name: "Iara Torres", Classes: []*classroom.Class{class},
			Interventions: []*intervention.Intervention{{ID: "itv_9", ClassID: "cls_7a", StudentIDs: []string{"stu_itv"}}}},
	}}
	scans, rec := &fakeBlobs{fail: "scan/2"}, &fakeAudit{}
	svc := New(store, nil, scans, &sys.FixedClock{T: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)}).WithAudit(rec)
	return svc, store, scans, rec
}

func TestOnlySchoolAdmin(t *testing.T) {
	svc, store, _, _ := fixture()
	ctx := context.Background()
	for _, role := range []lessonplan.Role{lessonplan.RoleProfessor, lessonplan.RoleCoordinator, lessonplan.RoleDirector, lessonplan.RoleStudent} {
		actor := lessonplan.Actor{UserID: "u", Name: "U", Role: role, TenantID: tenant}
		if _, err := svc.Export(ctx, actor, "stu_ana"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Errorf("%s exportou: %v", role, err)
		}
		if _, err := svc.Anonymize(ctx, actor, "stu_ana", "Ana Souza"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Errorf("%s anonimizou: %v", role, err)
		}
		if _, err := svc.Catalog(actor); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Errorf("%s leu o catálogo: %v", role, err)
		}
	}
	if len(store.anonymized) != 0 {
		t.Fatal("algum papel sem permissão chegou a anonimizar")
	}
}

func TestExport(t *testing.T) {
	svc, _, _, rec := fixture()
	got, err := svc.Export(context.Background(), admin, "stu_ana")
	if err != nil {
		t.Fatal(err)
	}
	if got.Student.Name != "Ana Souza" || len(got.Student.Classes) != 1 || len(got.Answers) != 1 || got.Answers[0].Answers[0].Text != "resposta" ||
		got.Answers[0].Items[0].Question != 1 || got.Answers[0].Attachments[0] != "prova.pdf" || len(got.Attendance) != 1 ||
		got.Catalog == nil || !got.Catalog.LegalReviewPending || got.Account != nil {
		t.Fatalf("exportação = %+v", got)
	}
	// Da intervenção vai só a parte da Ana: nem a situação da Bia, nem as
	// anotações do grupo.
	if len(got.Interventions) != 1 || len(got.Interventions[0].Diagnosis) != 1 || got.Interventions[0].Diagnosis[0].Percent != 25 ||
		got.Interventions[0].Responsible != "Prof. Rui" || got.Interventions[0].Activities[0] != "asm_r" {
		t.Fatalf("intervenções = %+v", got.Interventions)
	}
	if raw := fmt.Sprintf("%+v", got.Interventions); strings.Contains(raw, "Bia") || strings.Contains(raw, "stu_bia") {
		t.Fatalf("dado de colega na exportação: %s", raw)
	}
	if len(rec.entries) != 1 || rec.entries[0].Action != audit.PrivacyExport || rec.entries[0].Target != "student:stu_ana" {
		t.Fatalf("histórico = %+v", rec.entries)
	}
	if _, err := svc.Export(context.Background(), admin, "stu_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno inexistente: %v", err)
	}
	other := admin
	other.TenantID = "sch_b"
	if _, err := svc.Export(context.Background(), other, "stu_ana"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra escola: %v", err)
	}
}

func TestAnonymize(t *testing.T) {
	svc, store, scans, rec := fixture()
	writings, readings := &fakeBlobs{}, &fakeBlobs{}
	svc.WithFiles(writings, readings)
	ctx := context.Background()
	if _, err := svc.Anonymize(ctx, admin, "stu_ana", "Ana"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("confirmação errada: %v", err)
	}
	if len(store.anonymized) != 0 {
		t.Fatal("anonimizou sem confirmação")
	}
	got, err := svc.Anonymize(ctx, admin, "stu_ana", " ana souza ")
	if err != nil {
		t.Fatal(err)
	}
	alias := domain.Alias(tenant, "stu_ana")
	if got.Alias != alias || store.anonymized[0] != "stu_ana|Ana Souza|"+alias {
		t.Fatalf("anonimização = %+v, loja %v", got, store.anonymized)
	}
	// Um arquivo falhou: os outros quatro foram apagados, cada um no armazenamento dele.
	if got.Report.FilesDeleted != 4 || strings.Join(scans.deleted, ",") != "scan/1,scan/3" {
		t.Fatalf("arquivos: relatório %d, scans %v", got.Report.FilesDeleted, scans.deleted)
	}
	if strings.Join(writings.deleted, ",") != "foto/1" || strings.Join(readings.deleted, ",") != "voz/1" {
		t.Fatalf("fotos %v, áudios %v", writings.deleted, readings.deleted)
	}
	if strings.Join(got.Kept, ",") != "Identificação,Intervenções pedagógicas,Investigações de aprendizagem,Notas, frequência e boletim,Desempenho por habilidade,Histórico de alterações" {
		t.Fatalf("mantidos = %v", got.Kept)
	}
	// O histórico da anonimização leva o código, nunca o nome.
	e := rec.entries[len(rec.entries)-1]
	if e.Action != audit.PrivacyAnonymize || e.TargetLabel != alias || strings.Contains(e.TargetLabel, "Ana") {
		t.Fatalf("histórico = %+v", e)
	}
}

func TestDeleteOnlyWithoutHistory(t *testing.T) {
	svc, store, _, rec := fixture()
	ctx := context.Background()
	_, err := svc.Delete(ctx, admin, "stu_ana", "Ana Souza")
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict || !strings.Contains(err.Error(), "anonimização") {
		t.Fatalf("aluno com histórico: %v", err)
	}
	if len(store.deleted) != 0 {
		t.Fatal("excluiu aluno com histórico")
	}
	got, err := svc.Delete(ctx, admin, "stu_dup", "Caio Duplicado")
	if err != nil || got.Mode != "deleted" || store.deleted[0] != "stu_dup" {
		t.Fatalf("exclusão = %+v, %v", got, err)
	}
	if e := rec.entries[len(rec.entries)-1]; e.Action != audit.PrivacyDelete || strings.Contains(e.TargetLabel, "Caio") {
		t.Fatalf("histórico da exclusão = %+v", e)
	}
}

// F2-08: aluno cuja única pegada é uma intervenção não é excluído por
// inteiro (a intervenção ficaria com um aluno solto); é anonimizado.
func TestInterventionCountsAsSchoolRecord(t *testing.T) {
	svc, store, _, _ := fixture()
	_, err := svc.Delete(context.Background(), admin, "stu_itv", "Iara Torres")
	if lessonplan.CodeOf(err) != lessonplan.CodeConflict || len(store.deleted) != 0 {
		t.Fatalf("exclusão de aluno com intervenção: %v, apagados %v", err, store.deleted)
	}
}

// Só escreveu um texto ou só leu em voz alta: também é registro escolar.
func TestWritingsAndReadingsCountAsSchoolRecord(t *testing.T) {
	svc, store, _, _ := fixture()
	store.footprints[tenant+"/stu_txt"] = &ports.StudentFootprint{StudentID: "stu_txt", Name: "Téo Lins", Writings: 1}
	store.footprints[tenant+"/stu_voz"] = &ports.StudentFootprint{StudentID: "stu_voz", Name: "Vera Paz",
		Readings: []*fluency.Session{{MaterialTitle: "O gato", State: fluency.StateConsolidated, FinalSnapshot: &fluency.Analysis{Metrics: fluency.Metrics{PCPM: 80}},
			AIDraft: &fluency.Analysis{Tokens: []fluency.Token{{Spoken: "gatu"}}}}}}
	for id, name := range map[string]string{"stu_txt": "Téo Lins", "stu_voz": "Vera Paz"} {
		if _, err := svc.Delete(context.Background(), admin, id, name); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
			t.Fatalf("%s: %v", id, err)
		}
	}
	got, err := svc.Export(context.Background(), admin, "stu_voz")
	if err != nil || len(got.Readings) != 1 || got.Readings[0].PCPM == nil || *got.Readings[0].PCPM != 80 {
		t.Fatalf("leituras = %+v, %v", got, err)
	}
}
