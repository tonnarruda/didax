package literacy

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

func TestQueueAndSample(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	at := measuredReading(t, f, "antes")
	director := lessonplan.Actor{UserID: "usr_dir", Role: lessonplan.RoleDirector, TenantID: "sch_a"}
	otherSegment := coord
	otherSegment.Scope = &lessonplan.ViewScope{Classes: map[string]bool{"cls_9a": true}}

	for name, c := range map[string]struct {
		actor lessonplan.Actor
		want  int
	}{"professor dono": {prof, 1}, "outro professor": {prof2, 0}, "coordenação": {coord, 1}, "coordenação de outro segmento": {otherSegment, 0}, "direção": {director, 1}} {
		q, err := f.s.ReadingQueue(ctx, c.actor)
		if err != nil || len(q) != c.want {
			t.Errorf("fila de %s = %d %v, quer %d", name, len(q), err, c.want)
		}
	}
	if _, err := f.s.ReadingQueue(ctx, student("al6")); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Errorf("aluno vê a fila = %v", err)
	}
	if q, _ := f.s.ReadingQueue(ctx, prof); q[0].Title == "" || q[0].ClassName != "2º A" || len(q[0].Reasons) == 0 || q[0].Since.IsZero() {
		t.Fatalf("item = %+v", q[0])
	}
	if _, _, err := f.s.GetReadingAttempt(ctx, otherSegment, at.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("coordenação de outro segmento abre a leitura = %v", err)
	}

	if _, err := f.s.DrawReadingSample(ctx, coord); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("sorteio sem aprovadas = %v", err)
	}
	if _, err := f.s.PublishReading(ctx, prof, at.ID); err != nil {
		t.Fatal(err)
	}
	for _, a := range []lessonplan.Actor{prof, director} {
		if _, err := f.s.DrawReadingSample(ctx, a); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
			t.Errorf("%s sorteia = %v", a.Role, err)
		}
	}
	if _, err := f.s.DrawReadingSample(ctx, otherSegment); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("outro segmento sorteia = %v", err)
	}
	if v, err := f.s.ReadingSample(ctx, director); err != nil || v.Undrawn != 1 || v.CanManage {
		t.Fatalf("visão da direção = %+v %v", v, err)
	}
	if _, err := f.s.CheckReadingSample(ctx, coord, at.ID, true, ""); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("confere sem sorteio = %v", err)
	}
	d, err := f.s.DrawReadingSample(ctx, coord)
	if err != nil || d.Number != 1 || d.Classes[0].Chosen[0] != at.ID {
		t.Fatalf("sorteio = %+v %v", d, err)
	}
	if got, err := f.s.ReadingDraw(ctx, director, 1); err != nil || !got.Reproduces() {
		t.Fatalf("auditoria = %v", err)
	}
	if _, err := f.s.ReadingDraw(ctx, otherSegment, 1); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Errorf("outro segmento vê o sorteio = %v", err)
	}
	if v, _ := f.s.ReadingSample(ctx, coord); len(v.Items) != 1 || v.Items[0].State != lit.SamplePending || v.Undrawn != 0 {
		t.Fatalf("conferência = %+v", v)
	}

	if _, err := f.s.CheckReadingSample(ctx, prof, at.ID, true, ""); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Errorf("professor confere = %v", err)
	}
	if _, err := f.s.CheckReadingSample(ctx, coord, at.ID, false, "ouça de novo"); err != nil {
		t.Fatal(err)
	}
	if q, _ := f.s.ReadingQueue(ctx, prof); len(q) != 1 || q[0].Reasons[0] != "devolvida pela coordenação: ouça de novo" {
		t.Fatalf("fila depois de devolver = %+v", q)
	}
	if _, err := f.s.PublishReading(ctx, prof, at.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.CheckReadingSample(ctx, coord, at.ID, true, ""); err != nil {
		t.Fatal(err)
	}
	if v, _ := f.s.ReadingSample(ctx, coord); len(v.Items) != 0 || v.Done != 1 || v.Undrawn != 0 {
		t.Fatalf("no fim = %+v", v)
	}
}
