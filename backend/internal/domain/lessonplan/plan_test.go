package lessonplan

import (
	"testing"
	"time"
)

var (
	t0  = time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)
	ttl = 30 * 24 * time.Hour
)

func draft() *Plan {
	return &Plan{
		ID: "lp_1", TenantID: tenantA, OwnerID: "usr_ana",
		Status: StatusDraft, Origin: OriginManual, Version: 1, Revision: 1,
		Info: Info{Title: "Frações"}, CreatedAt: t0, UpdatedAt: t0,
	}
}

// -------------------------------------------------------------- transições ---

func TestNewPlanStartsAsDraft(t *testing.T) {
	// ST-01 — todo plano nasce em rascunho.
	p, err := NewPlan("lp_1", professor("usr_ana"), OriginManual, Info{Title: "Frações"}, Content{}, t0)
	if err != nil {
		t.Fatalf("NewPlan: %v", err)
	}
	if p.Status != StatusDraft {
		t.Errorf("status = %q, quer draft", p.Status)
	}
	if p.OwnerID != "usr_ana" || p.TenantID != tenantA {
		t.Errorf("dono/tenant errados: %s/%s", p.OwnerID, p.TenantID)
	}
	if p.Year != 2026 {
		t.Errorf("year = %d, quer 2026", p.Year)
	}
}

func TestNewPlanRequiresTitle(t *testing.T) {
	// FR-01 — só o título é obrigatório, e ele é obrigatório.
	if _, err := NewPlan("lp_1", professor("usr_ana"), OriginManual, Info{}, Content{}, t0); CodeOf(err) != CodeValidation {
		t.Errorf("quer validation_failed, veio %v", CodeOf(err))
	}
}

func TestPublishTransition(t *testing.T) {
	// ST-02 — draft → published, e publicar duas vezes conflita.
	p := draft()
	if err := p.Publish(t0); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if p.Status != StatusPublished || p.PublishedAt == nil {
		t.Fatalf("status = %q, publishedAt = %v", p.Status, p.PublishedAt)
	}
	if err := p.Publish(t0); CodeOf(err) != CodeConflict {
		t.Errorf("republicar: quer conflict, veio %v", CodeOf(err))
	}
}

func TestArchiveRoundTripPreservesOriginStatus(t *testing.T) {
	// ST-03 — desarquivar devolve ao estado de origem, não a draft por padrão.
	p := draft()
	if err := p.Publish(t0); err != nil {
		t.Fatal(err)
	}
	if err := p.Archive(t0); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	if p.Status != StatusArchived {
		t.Fatalf("status = %q, quer archived", p.Status)
	}
	if err := p.Unarchive(t0); err != nil {
		t.Fatalf("Unarchive: %v", err)
	}
	if p.Status != StatusPublished {
		t.Errorf("status = %q, quer published (era o estado antes de arquivar)", p.Status)
	}
}

func TestArchivedIsReadOnly(t *testing.T) {
	// ST-06 — arquivado rejeita edição e publicação.
	p := draft()
	if err := p.Archive(t0); err != nil {
		t.Fatal(err)
	}
	if err := p.EnsureMutable(); CodeOf(err) != CodeConflict {
		t.Errorf("EnsureMutable: quer conflict, veio %v", CodeOf(err))
	}
	if err := p.Publish(t0); CodeOf(err) != CodeConflict {
		t.Errorf("Publish em arquivado: quer conflict, veio %v", CodeOf(err))
	}
}

func TestTrashSchedulesPurgeAndRestoresOriginStatus(t *testing.T) {
	// ST-04, BR-07 — lixeira agenda purga; restaurar volta ao estado anterior.
	p := draft()
	if err := p.Publish(t0); err != nil {
		t.Fatal(err)
	}
	if err := p.Trash(t0, ttl); err != nil {
		t.Fatalf("Trash: %v", err)
	}
	if p.Status != StatusTrashed {
		t.Fatalf("status = %q, quer trashed", p.Status)
	}
	if p.PurgeAfter == nil || !p.PurgeAfter.Equal(t0.Add(ttl)) {
		t.Fatalf("purgeAfter = %v, quer %v", p.PurgeAfter, t0.Add(ttl))
	}
	if err := p.EnsureMutable(); CodeOf(err) != CodeConflict {
		t.Errorf("ST-05: lixeira deveria bloquear edição, veio %v", CodeOf(err))
	}
	if err := p.Restore(t0); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if p.Status != StatusPublished {
		t.Errorf("status = %q, quer published", p.Status)
	}
	if p.PurgeAfter != nil || p.TrashedAt != nil {
		t.Error("restaurar deveria limpar trashedAt e purgeAfter")
	}
}

func TestPurgeDue(t *testing.T) {
	// FR-25 — o prazo de 30 dias.
	p := draft()
	if err := p.Trash(t0, ttl); err != nil {
		t.Fatal(err)
	}
	if p.PurgeDue(t0.Add(29 * 24 * time.Hour)) {
		t.Error("no dia 29 ainda não deveria purgar")
	}
	if !p.PurgeDue(t0.Add(ttl)) {
		t.Error("no dia 30 deveria purgar")
	}
}

// ------------------------------------------------------------------ patch ----

func TestApplyPatchOnlyTouchesSentFields(t *testing.T) {
	// FR-13 — campo ausente permanece inalterado.
	p := draft()
	p.Info.Subject = "Matemática"
	p.Content.Syllabus = "Frações heterogêneas"

	dur := 100
	versioned, err := p.Apply(Patch{Info: &InfoPatch{DurationMinutes: &dur}}, t0)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if !versioned {
		t.Error("mudança de duração deveria versionar")
	}
	if p.Info.Subject != "Matemática" {
		t.Errorf("subject foi alterado sem ser enviado: %q", p.Info.Subject)
	}
	if p.Content.Syllabus != "Frações heterogêneas" {
		t.Errorf("syllabus foi alterado sem ser enviado: %q", p.Content.Syllabus)
	}
	if p.Info.DurationMinutes != 100 {
		t.Errorf("duração = %d, quer 100", p.Info.DurationMinutes)
	}
}

func TestApplyPatchWithoutChangeDoesNotVersion(t *testing.T) {
	// FR-14 — só alteração real de informações/conteúdo gera versão.
	p := draft()
	same := p.Info.Title
	versioned, err := p.Apply(Patch{Info: &InfoPatch{Title: &same}}, t0)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if versioned {
		t.Error("patch idêntico não deveria versionar")
	}
}

func TestFavoriteDoesNotVersion(t *testing.T) {
	// FR-22 — favoritar é preferência do usuário, não alteração do documento.
	p := draft()
	fav := true
	versioned, err := p.Apply(Patch{Favorite: &fav}, t0)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if versioned {
		t.Error("favoritar não deveria versionar")
	}
	if !p.Favorite {
		t.Error("favorite não foi aplicado")
	}
}

func TestApplyPatchValidatesResult(t *testing.T) {
	p := draft()
	empty := ""
	if _, err := p.Apply(Patch{Info: &InfoPatch{Title: &empty}}, t0); CodeOf(err) != CodeValidation {
		t.Errorf("título vazio: quer validation_failed, veio %v", CodeOf(err))
	}
	if p.Info.Title == "" {
		t.Error("patch inválido não deveria ter sido aplicado")
	}
}

func TestSnapshotIsIndependentOfPlan(t *testing.T) {
	// BR-09 — versões são imutáveis; mutar o plano não pode mudar o histórico.
	p := draft()
	p.Content.Stages = []Stage{{Name: "Introdução", Description: "original"}}
	snap := p.Snapshot()

	p.Content.Stages[0].Description = "alterado"

	if snap.Content.Stages[0].Description != "original" {
		t.Error("o snapshot compartilhou memória com o plano")
	}
}

// -------------------------------------------------------- compartilhamento ---

func TestAddShareIsIdempotentPerTarget(t *testing.T) {
	p := draft()
	if err := p.AddShare(Share{ID: "shr_1", Target: ShareTargetUser, TargetID: "usr_bruno", Access: ShareAccessView}, t0); err != nil {
		t.Fatal(err)
	}
	if err := p.AddShare(Share{ID: "shr_2", Target: ShareTargetUser, TargetID: "usr_bruno", Access: ShareAccessEdit}, t0); err != nil {
		t.Fatal(err)
	}
	if len(p.Shares) != 1 {
		t.Fatalf("len(shares) = %d, quer 1 (mesmo alvo substitui)", len(p.Shares))
	}
	if p.Shares[0].Access != ShareAccessEdit {
		t.Errorf("access = %q, quer edit", p.Shares[0].Access)
	}
	if p.Shares[0].ID != "shr_1" {
		t.Errorf("ID = %q, quer preservar shr_1", p.Shares[0].ID)
	}
}

func TestAddShareToSchoolDefaultsToTenant(t *testing.T) {
	p := draft()
	if err := p.AddShare(Share{ID: "shr_1", Target: ShareTargetSchool, Access: ShareAccessView}, t0); err != nil {
		t.Fatalf("AddShare: %v", err)
	}
	if p.Shares[0].TargetID != tenantA {
		t.Errorf("targetID = %q, quer %q", p.Shares[0].TargetID, tenantA)
	}
}

func TestAddShareRejectsOwnerAndInvalidInput(t *testing.T) {
	p := draft()
	cases := map[string]Share{
		"para o próprio dono": {Target: ShareTargetUser, TargetID: "usr_ana", Access: ShareAccessView},
		"alvo inválido":       {Target: "grupo", TargetID: "x", Access: ShareAccessView},
		"acesso inválido":     {Target: ShareTargetUser, TargetID: "usr_b", Access: "admin"},
		"sem alvo":            {Target: ShareTargetUser, Access: ShareAccessView},
	}
	for name, s := range cases {
		if err := p.AddShare(s, t0); CodeOf(err) != CodeValidation {
			t.Errorf("%s: quer validation_failed, veio %v", name, CodeOf(err))
		}
	}
}

func TestRemoveShareNotFound(t *testing.T) {
	p := draft()
	if err := p.RemoveShare("shr_inexistente", t0); CodeOf(err) != CodeNotFound {
		t.Errorf("quer not_found, veio %v", CodeOf(err))
	}
}

// ------------------------------------------------------------------ cópia ----

func TestDuplicateResetsOwnershipAndHistory(t *testing.T) {
	// FR-03 — a cópia é do ator, começa em draft e não herda compartilhamentos.
	src := draft()
	src.Version = 7
	src.Revision = 9
	src.Status = StatusPublished
	src.Favorite = true
	src.Shares = []Share{{ID: "shr_1", Target: ShareTargetUser, TargetID: "usr_bruno", Access: ShareAccessEdit}}

	dup := src.Duplicate("lp_2", professor("usr_bruno"), t0)

	if dup.OwnerID != "usr_bruno" {
		t.Errorf("dono = %q, quer usr_bruno", dup.OwnerID)
	}
	if dup.Status != StatusDraft {
		t.Errorf("status = %q, quer draft", dup.Status)
	}
	if dup.Origin != OriginDuplicate || dup.SourcePlanID != "lp_1" {
		t.Errorf("origem = %q, source = %q", dup.Origin, dup.SourcePlanID)
	}
	if dup.Version != 0 || dup.Revision != 0 {
		t.Errorf("version/revision = %d/%d, quer 0/0", dup.Version, dup.Revision)
	}
	if len(dup.Shares) != 0 {
		t.Error("a cópia não deveria herdar compartilhamentos")
	}
	if dup.Favorite {
		t.Error("a cópia não deveria herdar o favorito do original")
	}
	if dup.Info.Title != "Frações (cópia)" {
		t.Errorf("título = %q, quer sufixo (cópia)", dup.Info.Title)
	}
}

func TestDuplicateIsDeepCopy(t *testing.T) {
	src := draft()
	src.Content.Objectives = []string{"original"}
	dup := src.Duplicate("lp_2", professor("usr_bruno"), t0)

	dup.Content.Objectives[0] = "alterado"
	if src.Content.Objectives[0] != "original" {
		t.Error("a cópia compartilhou memória com o original")
	}
}

// ------------------------------------------------------------------ busca ----

func TestSearchTermsCoversProseAndBNCCCodes(t *testing.T) {
	// FR-20 — a busca precisa casar prosa e código BNCC no mesmo campo.
	info := Info{Title: "Revolução Francesa", Subject: "História"}
	content := Content{
		Objectives:   []string{"Identificar as causas"},
		Competencies: []BNCCRef{{Code: "ef09hi03", Description: "Analisar revoluções"}},
	}
	terms := SearchTerms(info, content, "iluminismo")

	for _, want := range []string{"revolução", "francesa", "história", "iluminismo", "causas", "EF09HI03"} {
		if !containsStr(terms, want) {
			t.Errorf("termos não contêm %q: %v", want, terms)
		}
	}
	// Tokens de menos de 3 caracteres são descartados: "as" não agrega.
	if containsStr(terms, "as") {
		t.Error("token curto não deveria entrar no índice")
	}
}

func containsStr(in []string, s string) bool {
	for _, v := range in {
		if v == s {
			return true
		}
	}
	return false
}

func TestPublishFromTrashedOrArchivedIsConflict(t *testing.T) {
	trashed := draft()
	_ = trashed.Trash(t0, ttl)
	if CodeOf(trashed.Publish(t0)) != CodeConflict {
		t.Fatal("publish trashed")
	}
	archived := draft()
	_ = archived.Archive(t0)
	if CodeOf(archived.Publish(t0)) != CodeConflict {
		t.Fatal("publish archived")
	}
}

func TestArchiveAndTrashIdempotentConflict(t *testing.T) {
	p := draft()
	_ = p.Archive(t0)
	if CodeOf(p.Archive(t0)) != CodeConflict {
		t.Fatal("archive twice")
	}
	q := draft()
	_ = q.Trash(t0, ttl)
	if CodeOf(q.Trash(t0, ttl)) != CodeConflict {
		t.Fatal("trash twice")
	}
}

func TestUnarchiveFallsBackToDraftWhenPreArchiveCorrupt(t *testing.T) {
	p := draft()
	_ = p.Archive(t0)
	p.PreArchiveStatus = Status("???")
	if err := p.Unarchive(t0); err != nil {
		t.Fatal(err)
	}
	if p.Status != StatusDraft {
		t.Fatalf("status = %q, quer draft", p.Status)
	}
}

func TestApplyRejectsYearOutOfRange(t *testing.T) {
	p := draft()
	bad := 1800
	if _, err := p.Apply(Patch{Year: &bad}, t0); CodeOf(err) != CodeValidation {
		t.Fatalf("year 1800: %v", err)
	}
	high := 9999
	if _, err := p.Apply(Patch{Year: &high}, t0); CodeOf(err) != CodeValidation {
		t.Fatalf("year 9999: %v", err)
	}
}

func TestApplyContentRejectsInvalid(t *testing.T) {
	p := draft()
	err := p.ApplyContent(Content{Stages: []Stage{{Name: "", DurationMinutes: 1}}}, t0)
	if CodeOf(err) != CodeValidation {
		t.Fatalf("ApplyContent: %v", err)
	}
}

func TestPurgeDueFalseForNonTrashed(t *testing.T) {
	p := draft()
	after := t0
	p.PurgeAfter = &after
	if p.PurgeDue(t0.Add(time.Hour)) {
		t.Fatal("draft com PurgeAfter não deveria ser due")
	}
}

func TestArchiveFromTrashedIsConflict(t *testing.T) {
	p := draft()
	_ = p.Trash(t0, ttl)
	if CodeOf(p.Archive(t0)) != CodeConflict {
		t.Fatal("archive trashed")
	}
}

func TestUnarchiveNotArchivedIsConflict(t *testing.T) {
	if CodeOf(draft().Unarchive(t0)) != CodeConflict {
		t.Fatal("unarchive draft")
	}
}

func TestRestoreNotTrashedIsConflict(t *testing.T) {
	if CodeOf(draft().Restore(t0)) != CodeConflict {
		t.Fatal("restore draft")
	}
}

func TestRestoreFallsBackToDraftWhenPreTrashCorrupt(t *testing.T) {
	p := draft()
	_ = p.Trash(t0, ttl)
	p.PreTrashStatus = Status("???")
	if err := p.Restore(t0); err != nil {
		t.Fatal(err)
	}
	if p.Status != StatusDraft {
		t.Fatalf("status = %q, quer draft", p.Status)
	}
}

func TestCopyTitleSkipsSuffixWhenTooLong(t *testing.T) {
	runes := make([]rune, maxTitleLen)
	for i := range runes {
		runes[i] = 'a'
	}
	got := copyTitle(string(runes))
	if got != string(runes) {
		t.Fatalf("deveria manter título longo sem sufixo, len=%d", len([]rune(got)))
	}
	if copyTitle("Curto") != "Curto (cópia)" {
		t.Fatalf("copyTitle curto = %q", copyTitle("Curto"))
	}
}
