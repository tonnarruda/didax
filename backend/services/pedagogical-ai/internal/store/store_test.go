package store

import (
	"context"
	"encoding/base64"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func newRepo(t *testing.T) (*Repo, *mongo.Database) {
	t.Helper()
	db := mongotest.Database(t)
	r := New(db)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatalf("2ª execução: %v", err)
	}
	return r, db
}

func newID() string { return bson.NewObjectID().Hex() }

func kindOf(t *testing.T, err error, k errs.Kind) {
	t.Helper()
	if !errs.Is(err, k) {
		t.Fatalf("erro = %v, quero %v", err, k)
	}
}

func TestIntegrationIndexes(t *testing.T) {
	_, db := newRepo(t)
	want := map[string][]string{
		CollWallets: {"schoolId_1 unique", "reservations.at_1 partial"},
		CollLedger:  {"schoolId_1_createdAt_-1", "schoolId_1_userId_1_createdAt_-1"},
		CollCalls:   {"schoolId_1_createdAt_-1", "createdAt_-1"},
		CollPlans: {"schoolId_1_classGroupId_1_subjectId_1_createdAt_-1", "schoolId_1_authorUserId_1_createdAt_-1",
			"schoolId_1_authorUserId_1_idempotencyKey_1 unique partial", "sourcePlanId_1_adaptation_1_authorUserId_1 unique partial"},
	}
	for coll, idx := range want {
		cur, _ := db.Collection(coll).Indexes().List(context.Background())
		var specs []bson.M
		_ = cur.All(context.Background(), &specs)
		got := map[string]bool{}
		for _, s := range specs {
			name := s["name"].(string)
			if u, _ := s["unique"].(bool); u {
				name += " unique"
			}
			if _, ok := s["partialFilterExpression"]; ok {
				name += " partial"
			}
			got[name] = true
		}
		for _, w := range idx {
			if !got[w] {
				t.Errorf("%s: falta %q (%v)", coll, w, got)
			}
		}
	}
}

func wallet(t *testing.T, r *Repo, school string, allowance int) domain.Wallet {
	t.Helper()
	w, err := domain.NewWallet("", school, allowance, t0)
	if err != nil {
		t.Fatal(err)
	}
	if created, err := r.CreateWallet(context.Background(), w); err != nil || !created {
		t.Fatalf("criar: %v %v", created, err)
	}
	got, err := r.WalletBySchool(context.Background(), school)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// FR-57, BR-41: criação idempotente; CAS pela versão.
func TestIntegrationWallet(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	school := newID()
	w := wallet(t, r, school, 600)
	if w.MonthlyRemaining != 600 || w.Version != 0 || w.Period != "2026-12" {
		t.Fatalf("= %+v", w)
	}
	again, _ := domain.NewWallet("", school, 999, t0)
	if created, err := r.CreateWallet(ctx, again); err != nil || created {
		t.Fatalf("2ª entrega: %v %v", created, err)
	}
	if _, err := w.Reserve("op1", domain.ActionGenerateLesson, t0); err != nil {
		t.Fatal(err)
	}
	saved, err := r.SaveWallet(ctx, w, 0)
	if err != nil || saved.Version != 1 {
		t.Fatal(saved, err)
	}
	got, _ := r.WalletBySchool(ctx, school)
	if got.Version != 1 || got.MonthlyRemaining != 594 || len(got.Reservations) != 1 || got.Reservations[0].OperationID != "op1" ||
		!got.Reservations[0].At.Equal(t0) || got.Reservations[0].Action != domain.ActionGenerateLesson {
		t.Fatalf("gravada = %+v", got)
	}
	// Escrita com a versão velha → conflito do CAS.
	_, err = r.SaveWallet(ctx, w, 0)
	if !IsStale(err) {
		t.Fatalf("versão velha: %v", err)
	}
	if IsStale(errs.NewConflict("outro")) || IsStale(nil) {
		t.Fatal("IsStale")
	}
	for _, id := range []string{newID(), "x"} {
		_, err := r.WalletBySchool(ctx, id)
		kindOf(t, err, errs.NotFound)
	}
	_, err = r.CreateWallet(ctx, domain.Wallet{SchoolID: "x"})
	kindOf(t, err, errs.Invalid)
	_, err = r.SaveWallet(ctx, domain.Wallet{ID: "x"}, 0)
	kindOf(t, err, errs.Invalid)
}

// reserve é o laço que o caso de uso fará: lê, reserva no domínio, grava pela versão; conflito → de novo.
func reserve(ctx context.Context, r *Repo, school, op string) error {
	for attempt := 0; attempt < 50; attempt++ {
		w, err := r.WalletBySchool(ctx, school)
		if err != nil {
			return err
		}
		v := w.Version
		if _, err := w.Reserve(op, domain.ActionClarify, t0); err != nil {
			return err
		}
		if _, err := r.SaveWallet(ctx, w, v); IsStale(err) {
			continue
		} else {
			return err
		}
	}
	return fmt.Errorf("desistiu")
}

// T-08, AC-64: 20 reservas simultâneas com saldo para 5 → 5 vencem, saldo nunca negativo.
func TestIntegrationConcurrentReservations(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	school := newID()
	wallet(t, r, school, 5)
	var wg sync.WaitGroup
	results := make([]error, 20)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = reserve(ctx, r, school, fmt.Sprintf("op%d", i))
		}()
	}
	wg.Wait()
	ok, paid := 0, 0
	for _, err := range results {
		switch {
		case err == nil:
			ok++
		case errs.Is(err, errs.PaymentRequired):
			paid++
		default:
			t.Fatalf("erro inesperado: %v", err)
		}
	}
	w, _ := r.WalletBySchool(ctx, school)
	if ok != 5 || paid != 15 || w.MonthlyRemaining != 0 || len(w.Reservations) != 5 || w.Available() < 0 {
		t.Fatalf("venceram %d, 402 %d, carteira %+v", ok, paid, w)
	}
}

// BR-44: carteiras com reserva velha para o varredor.
func TestIntegrationStaleWallets(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	old, fresh, empty := newID(), newID(), newID()
	for _, s := range []string{old, fresh, empty} {
		wallet(t, r, s, 100)
	}
	for s, at := range map[string]time.Time{old: t0.Add(-time.Hour), fresh: t0} {
		w, _ := r.WalletBySchool(ctx, s)
		_, _ = w.Reserve("op-"+s, domain.ActionClarify, at)
		_, _ = r.SaveWallet(ctx, w, 0)
	}
	got, err := r.WalletsWithReservationsBefore(ctx, t0.Add(-10*time.Minute))
	if err != nil || len(got) != 1 || got[0].SchoolID != old {
		t.Fatalf("= %+v %v", got, err)
	}
}

// BR-45: ledger só de inserção, _id idempotente, mais novo primeiro.
func TestIntegrationLedger(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	school := newID()
	res := domain.Reservation{OperationID: "op1", Action: domain.ActionGenerateLesson, Monthly: 3, Extra: 3, Period: "2026-12"}
	d := domain.DebitEntry(school, "u1", res, "p1", t0)
	if ins, err := r.InsertLedger(ctx, d); err != nil || !ins {
		t.Fatal(ins, err)
	}
	if ins, err := r.InsertLedger(ctx, d); err != nil || ins {
		t.Fatalf("débito repetido: %v %v", ins, err)
	}
	if ok, _ := r.LedgerExists(ctx, "op1"); !ok {
		t.Fatal("débito não achado")
	}
	if ok, _ := r.LedgerExists(ctx, "op2"); ok {
		t.Fatal("débito fantasma")
	}
	_, _ = r.InsertLedger(ctx, domain.GrantEntry("", school, "ops", 100, "pacote", "2026-12", t0.Add(time.Hour)))
	_, _ = r.InsertLedger(ctx, domain.ResetEntry(school, "2027-01", 600, t0.Add(2*time.Hour)))
	if ins, _ := r.InsertLedger(ctx, domain.ResetEntry(school, "2027-01", 600, t0.Add(3*time.Hour))); ins {
		t.Fatal("renovação gravada duas vezes")
	}
	list, err := r.LedgerOfSchool(ctx, school, 10)
	if err != nil || len(list) != 3 || list[0].Kind != domain.LedgerMonthlyReset || list[2] != d {
		t.Fatalf("= %+v %v", list, err)
	}
	if list, _ := r.LedgerOfSchool(ctx, school, 1); len(list) != 1 {
		t.Fatal("limite")
	}
	_, err = r.InsertLedger(ctx, domain.LedgerEntry{SchoolID: "x"})
	kindOf(t, err, errs.Invalid)
}

// BR-47, FR-60: chamadas e custo do período.
func TestIntegrationCalls(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	school := newID()
	for i, c := range []CallRecord{
		{CostMicroUSD: 1000, Priced: true, OK: true},
		{CostMicroUSD: 500, Priced: true, OK: false, ErrorKind: "timeout", Partial: true},
		{CostMicroUSD: 0, Priced: false},
	} {
		c.SchoolID, c.UserID, c.Action, c.Model, c.CreatedAt = school, "u", domain.ActionGenerateLesson, "claude-sonnet-5", t0.Add(time.Duration(i)*time.Hour)
		if err := r.InsertCall(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	_ = r.InsertCall(ctx, CallRecord{SchoolID: school, CostMicroUSD: 9999, Priced: true, CreatedAt: t0.AddDate(0, 1, 0)})
	micro, unpriced, err := r.CostBetween(ctx, school, t0.Add(-time.Hour), t0.Add(24*time.Hour))
	if err != nil || micro != 1500 || unpriced != 1 {
		t.Fatalf("= %d %d %v", micro, unpriced, err)
	}
	if micro, _, _ := r.CostBetween(ctx, newID(), t0, t0.Add(time.Hour)); micro != 0 {
		t.Fatal("escola sem chamadas")
	}
	kindOf(t, r.InsertCall(ctx, CallRecord{SchoolID: "x"}), errs.Invalid)
}

func plan(school, author string, at time.Time) domain.Plan {
	return domain.Plan{SchoolID: school, ClassGroupID: newID(), SubjectID: newID(), AuthorUserID: author, AcademicYearID: newID(), GradeLevelID: newID(),
		Kind: domain.KindLesson, Origin: domain.OriginAI, Title: "Frações", DurationMinutes: 50, Version: 1, CreatedAt: at, UpdatedAt: at,
		Content: domain.Content{Objectives: []string{"o"}, Skills: []domain.BNCCRef{{Code: "EF05MA03", Description: "d"}},
			Stages: []domain.Stage{{Name: "A", DurationMinutes: 50, Description: "x", Skills: []string{"EF05MA03"}}}},
		Wizard: &domain.Briefing{ClassGroupID: "c", Theme: "Frações", Kind: domain.KindLesson, BookFile: &domain.File{Name: "l.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	}
}

// Plano: ida e volta completa, briefing sem bytes, versão, exclusão.
func TestIntegrationPlans(t *testing.T) {
	r, db := newRepo(t)
	ctx := context.Background()
	school, author := newID(), newID()
	p := plan(school, author, t0)
	p.Annual = &domain.Annual{PeriodKind: domain.PeriodBimester, Periods: []domain.AnnualPeriod{{Name: "1º bimestre", Units: []domain.AnnualUnit{{Title: "U", Skills: []domain.BNCCRef{{Code: "EF05MA04"}}}}}}}
	p.Kind = domain.KindAnnual
	saved, err := r.InsertPlan(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.PlanByID(ctx, school, saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	p.ID, p.Wizard.BookFile.Data = saved.ID, nil
	if !reflect.DeepEqual(got, p) {
		t.Fatalf("ida e volta:\n%+v\n%+v", got, p)
	}
	raw, err := db.Collection(CollPlans).FindOne(ctx, bson.M{}).Raw()
	if err != nil {
		t.Fatal(err)
	}
	if codes, _ := raw.Lookup("bnccSkillCodes").Array().Values(); len(codes) != 2 {
		t.Fatalf("códigos = %v", codes)
	}
	if _, err := raw.LookupErr("wizardInput", "bookFile", "name"); err != nil {
		t.Fatal("nome do arquivo não gravado")
	}
	if _, err := raw.LookupErr("wizardInput", "bookFile", "data"); err == nil {
		t.Fatal("bytes do arquivo gravados")
	}
	// Versão concorrente.
	got.Title, got.Version = "Novo", 2
	if err := r.UpdatePlan(ctx, got, 1); err != nil {
		t.Fatal(err)
	}
	kindOf(t, r.UpdatePlan(ctx, got, 1), errs.Conflict)
	if again, _ := r.PlanByID(ctx, school, saved.ID); again.Title != "Novo" || again.Version != 2 {
		t.Fatalf("= %+v", again)
	}
	// De outra escola, inexistente, mal formado → 404.
	for _, c := range [][2]string{{newID(), saved.ID}, {school, newID()}, {school, "x"}, {"x", saved.ID}} {
		_, err := r.PlanByID(ctx, c[0], c[1])
		kindOf(t, err, errs.NotFound)
	}
	kindOf(t, r.DeletePlan(ctx, newID(), saved.ID), errs.NotFound)
	if err := r.DeletePlan(ctx, school, saved.ID); err != nil {
		t.Fatal(err)
	}
	kindOf(t, r.DeletePlan(ctx, school, saved.ID), errs.NotFound)
	_, err = r.InsertPlan(ctx, domain.Plan{SchoolID: "x"})
	kindOf(t, err, errs.Invalid)
}

// FR-70, FR-73: idempotência e adaptação única pelo índice.
func TestIntegrationPlanUniqueness(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	school, author := newID(), newID()
	p := plan(school, author, t0)
	p.IdempotencyKey = "k1"
	first, err := r.InsertPlan(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.InsertPlan(ctx, plan(school, author, t0))
	if err != nil {
		t.Fatalf("sem chave não colide: %v", err)
	}
	dup := plan(school, author, t0)
	dup.IdempotencyKey = "k1"
	_, err = r.InsertPlan(ctx, dup)
	kindOf(t, err, errs.Conflict)
	other := plan(school, newID(), t0)
	other.IdempotencyKey = "k1"
	if _, err := r.InsertPlan(ctx, other); err != nil {
		t.Fatalf("mesma chave de outro autor: %v", err)
	}
	if got, err := r.PlanByIdempotencyKey(ctx, school, author, "k1"); err != nil || got.ID != first.ID {
		t.Fatalf("pela chave: %+v %v", got, err)
	}
	_, err = r.PlanByIdempotencyKey(ctx, school, author, "k2")
	kindOf(t, err, errs.NotFound)

	ad := plan(school, author, t0)
	ad.Origin, ad.SourcePlanID, ad.Adaptation = domain.OriginAdaptation, first.ID, string(domain.AIAdaptASD)
	saved, err := r.InsertPlan(ctx, ad)
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.InsertPlan(ctx, ad)
	e, _ := errs.As(err)
	if e == nil || e.Kind != errs.Conflict || e.Message != MsgDuplicateAdaptation {
		t.Fatalf("adaptação repetida: %v", err)
	}
	if got, err := r.AdaptationOf(ctx, school, first.ID, string(domain.AIAdaptASD), author); err != nil || got.ID != saved.ID {
		t.Fatalf("adaptação: %+v %v", got, err)
	}
	_, err = r.AdaptationOf(ctx, school, first.ID, string(domain.AIAdaptADHD), author)
	kindOf(t, err, errs.NotFound)
}

// FR-75: filtros, página por cursor, sem o conteúdo.
func TestIntegrationListPlans(t *testing.T) {
	r, _ := newRepo(t)
	ctx := context.Background()
	school, ana, bia := newID(), newID(), newID()
	var anaIDs []string
	for i := 0; i < 5; i++ {
		p, _ := r.InsertPlan(ctx, plan(school, ana, t0.Add(time.Duration(i)*time.Minute)))
		anaIDs = append([]string{p.ID}, anaIDs...) // mais novo primeiro
	}
	biaPlan := plan(school, bia, t0.Add(10*time.Minute))
	biaPlan.Kind, biaPlan.Origin = domain.KindAnnual, domain.OriginManual
	bp, _ := r.InsertPlan(ctx, biaPlan)
	_, _ = r.InsertPlan(ctx, plan(newID(), ana, t0)) // outra escola

	all, next, err := r.ListPlans(ctx, PlanFilter{SchoolID: school})
	if err != nil || len(all) != 6 || next != "" || all[0].ID != bp.ID || all[0].Content.Stages != nil || all[0].Wizard != nil {
		t.Fatalf("todos = %d %q %v", len(all), next, err)
	}
	page1, next, _ := r.ListPlans(ctx, PlanFilter{SchoolID: school, AuthorUserID: ana, Limit: 2})
	page2, next2, _ := r.ListPlans(ctx, PlanFilter{SchoolID: school, AuthorUserID: ana, Limit: 2, Cursor: next})
	page3, next3, _ := r.ListPlans(ctx, PlanFilter{SchoolID: school, AuthorUserID: ana, Limit: 2, Cursor: next2})
	var ids []string
	for _, pg := range [][]domain.Plan{page1, page2, page3} {
		for _, p := range pg {
			ids = append(ids, p.ID)
		}
	}
	if !reflect.DeepEqual(ids, anaIDs) || next == "" || next2 == "" || next3 != "" {
		t.Fatalf("páginas = %v (%q %q %q)", ids, next, next2, next3)
	}
	for f, want := range map[string]PlanFilter{
		"tipo":   {SchoolID: school, Kind: domain.KindAnnual},
		"origem": {SchoolID: school, Origin: domain.OriginManual},
		"turma":  {SchoolID: school, ClassGroupID: biaPlan.ClassGroupID},
	} {
		if got, _, _ := r.ListPlans(ctx, want); len(got) != 1 || got[0].ID != bp.ID {
			t.Errorf("%s: %d", f, len(got))
		}
	}
	// Vários planos no mesmo instante: o desempate pelo _id não pula nem repete nenhum.
	same := newID()
	var sameIDs []string
	for i := 0; i < 5; i++ {
		p, _ := r.InsertPlan(ctx, plan(same, ana, t0))
		sameIDs = append([]string{p.ID}, sameIDs...)
	}
	var seen []string
	cursor := ""
	for {
		pg, next, err := r.ListPlans(ctx, PlanFilter{SchoolID: same, Limit: 2, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range pg {
			seen = append(seen, p.ID)
		}
		if next == "" {
			break
		}
		cursor = next
	}
	if !reflect.DeepEqual(seen, sameIDs) {
		t.Fatalf("mesmo instante: %v, quero %v", seen, sameIDs)
	}
	if got, _, _ := r.ListPlans(ctx, PlanFilter{SchoolID: school, Limit: 1000}); len(got) != 6 {
		t.Fatal("limite máximo")
	}
	_, _, err = r.ListPlans(ctx, PlanFilter{SchoolID: school, Cursor: "!!!"})
	kindOf(t, err, errs.Invalid)
	_, _, err = r.ListPlans(ctx, PlanFilter{SchoolID: school, AuthorUserID: "x"})
	kindOf(t, err, errs.Invalid)
	for _, bad := range []string{encode("sem-barra"), encode("x|" + newID()), encode("1|zz")} {
		_, _, err = r.ListPlans(ctx, PlanFilter{SchoolID: school, Cursor: bad})
		kindOf(t, err, errs.Invalid)
	}
}

func encode(s string) string { return base64Raw(s) }

func base64Raw(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
