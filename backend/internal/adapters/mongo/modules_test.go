package mongo_test

import (
	"context"
	"os"
	"reflect"
	"slices"
	"testing"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-022 MD-06: [] relê [] e não nil; documento antigo sem o campo relê
// nil. MD-04: a migração grava só onde falta e roda duas vezes sem efeito.
func TestSchoolModulesMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()

	essencial, _ := school.New("sch_ess", "Essencial", t0)
	some, _ := school.New("sch_some", "Algumas", t0)
	_ = some.SetModules([]school.Module{school.ModuleProducaoTextual, school.ModuleMateriais})
	for _, s := range []*school.School{essencial, some} {
		if err := repo.InsertSchool(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.FindSchool(ctx, "sch_ess")
	if err != nil || !reflect.DeepEqual(got.Modules, school.CoreModules()) {
		t.Fatalf("escola nova relida = %#v %v", got.Modules, err)
	}
	got, _ = repo.FindSchool(ctx, "sch_some")
	if want := []school.Module{school.ModuleMateriais, school.ModuleProducaoTextual}; !reflect.DeepEqual(got.Modules, want) {
		t.Fatalf("lista relida = %v", got.Modules)
	}

	// Documento gravado antes da SPEC-022 (sem o campo) e um com null.
	client, db, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(ctx)
	coll := db.Collection(mongoadapter.CollSchools)
	if _, err := coll.InsertMany(ctx, []any{
		bson.M{"_id": "sch_old", "name": "Antiga", "status": "active", "created_at": t0, "updated_at": t0},
		bson.M{"_id": "sch_null", "name": "Nula", "status": "active", "modules": nil, "created_at": t0, "updated_at": t0},
	}); err != nil {
		t.Fatal(err)
	}
	old, err := repo.FindSchool(ctx, "sch_old")
	if err != nil || old.Modules != nil {
		t.Fatalf("antiga relida = %#v %v", old.Modules, err)
	}
	for _, m := range school.AllModules() {
		if !old.HasModule(m) {
			t.Fatalf("antiga sem %s", m)
		}
	}

	migrated, err := repo.BackfillSchoolModules(ctx, school.AllModules())
	if err != nil || !reflect.DeepEqual(migrated, []string{"sch_null", "sch_old"}) {
		t.Fatalf("migradas = %v %v", migrated, err)
	}
	for _, id := range migrated {
		s, _ := repo.FindSchool(ctx, id)
		if !reflect.DeepEqual(s.Modules, school.AllModules()) {
			t.Fatalf("%s depois da migração = %v", id, s.Modules)
		}
	}
	got, _ = repo.FindSchool(ctx, "sch_ess")
	if !reflect.DeepEqual(got.Modules, school.CoreModules()) {
		t.Fatalf("a migração mexeu na escola nova: %#v", got.Modules)
	}
	again, err := repo.BackfillSchoolModules(ctx, school.AllModules())
	if err != nil || len(again) != 0 {
		t.Fatalf("segunda execução = %v %v", again, err)
	}
}

// SPEC-022 MD-40: a troca é condicional à versão; MD-42: contagem do que
// fica oculto, por escola, só do que conta (fora da lixeira, partida aberta,
// vínculo ativo).
func TestSchoolModulesVersionAndCountsMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	sc, _ := school.New("sch_v", "Versão", t0)
	if err := repo.InsertSchool(ctx, sc); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetSchoolModules(ctx, "sch_v", []school.Module{school.ModuleMateriais}, 0, t0); err != nil {
		t.Fatal(err)
	}
	sc.TeacherLimit = 30
	sc.ModulesVersion = 1
	sc.Modules = []school.Module{school.ModuleMateriais}
	if err := repo.UpdateSchool(ctx, sc); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.FindSchool(ctx, "sch_v")
	if got.TeacherLimit != 30 {
		t.Fatalf("limite de professores relido = %d", got.TeacherLimit)
	}
	if got.ModulesVersion != 1 || !reflect.DeepEqual(got.Modules, []school.Module{school.ModuleMateriais}) {
		t.Fatalf("depois da troca = %+v", got)
	}
	err := repo.SetSchoolModules(ctx, "sch_v", []school.Module{}, 0, t0)
	if lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("versão velha = %v", err)
	}
	if err := repo.SetSchoolModules(ctx, "sch_sumiu", nil, 0, t0); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("escola inexistente = %v", err)
	}

	client, db, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(ctx)
	ins := func(coll string, docs ...bson.M) {
		t.Helper()
		items := make([]any, len(docs))
		for i, d := range docs {
			items[i] = d
		}
		if _, err := db.Collection(coll).InsertMany(ctx, items); err != nil {
			t.Fatal(err)
		}
	}
	ins(mongoadapter.CollMaterials, bson.M{"_id": "m1", "tenant_id": "sch_v"}, bson.M{"_id": "m2", "tenant_id": "sch_v"}, bson.M{"_id": "m3", "tenant_id": "sch_outra"})
	ins(mongoadapter.CollQuizzes, bson.M{"_id": "q1", "tenant_id": "sch_v", "trashed": false}, bson.M{"_id": "q2", "tenant_id": "sch_v", "trashed": true})
	ins(mongoadapter.CollLiveSessions, bson.M{"_id": "l1", "tenant_id": "sch_v", "state": "lobby", "active": true}, bson.M{"_id": "l2", "tenant_id": "sch_v", "state": "finished", "active": false}, bson.M{"_id": "l3", "tenant_id": "sch_v", "state": "podium", "active": false})
	ins(mongoadapter.CollGuardianLinks, bson.M{"_id": "g1", "tenant_id": "sch_v", "status": "active"}, bson.M{"_id": "g2", "tenant_id": "sch_v", "status": "revoked"})
	ins(mongoadapter.CollLiteracyActivities, bson.M{"_id": "lac1", "tenant_id": "sch_v", "status": "draft"})

	counts, err := repo.ModuleContentCounts(ctx, "sch_v")
	if err != nil {
		t.Fatal(err)
	}
	want := ports.ModuleContentCounts{Materials: 2, Quizzes: 1, OpenLiveSessions: 1, GuardianLinks: 1, LiteracyActivities: 1}
	if counts != want {
		t.Fatalf("contagem = %+v, quer %+v", counts, want)
	}
}

// DIDAX-COM-004: listas no formato antigo (nomes de módulo, ou vazia = só o
// Core) viram recursos. A leitura traduz; a migração regrava só quem está no
// formato antigo e roda duas vezes sem efeito.
func TestMigrateLegacySchoolModulesMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	client, db, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(ctx)
	coll := db.Collection(mongoadapter.CollSchools)
	if _, err := coll.InsertMany(ctx, []any{
		bson.M{"_id": "sch_tres", "name": "Três", "status": "active", "modules": bson.A{"engajamento", "familia", "vida_escolar", "fluencia"}, "modules_version": 4, "created_at": t0, "updated_at": t0},
		bson.M{"_id": "sch_eng", "name": "Só gestão", "status": "active", "modules": bson.A{"gestao"}, "created_at": t0, "updated_at": t0},
		bson.M{"_id": "sch_core", "name": "Core", "status": "active", "modules": bson.A{}, "created_at": t0, "updated_at": t0},
		bson.M{"_id": "sch_radar", "name": "Só diagnóstico", "status": "active", "modules": bson.A{"diagnostico", "correcao", "intervencoes"}, "created_at": t0, "updated_at": t0},
		bson.M{"_id": "sch_novo", "name": "Só ENEM", "status": "active", "modules": bson.A{"redacao_enem"}, "created_at": t0, "updated_at": t0},
		bson.M{"_id": "sch_null", "name": "Nula", "status": "active", "modules": nil, "created_at": t0, "updated_at": t0},
	}); err != nil {
		t.Fatal(err)
	}
	// A Fluência Leitora é recurso próprio: nenhum nome antigo a liga.
	all := slices.DeleteFunc(school.AllModules(), func(m school.Module) bool { return m == school.ModuleFluenciaLeitora })
	// Antes da migração a leitura já mostra os recursos.
	tres, _ := repo.FindSchool(ctx, "sch_tres")
	if !reflect.DeepEqual(tres.Modules, all) {
		t.Fatalf("relida antes da migração = %v", tres.Modules)
	}
	core, _ := repo.FindSchool(ctx, "sch_core")
	if !reflect.DeepEqual(core.Modules, school.CoreModules()) {
		t.Fatalf("lista vazia relida = %v", core.Modules)
	}

	changes, err := repo.MigrateLegacySchoolModules(ctx)
	ids := []string{}
	for _, c := range changes {
		ids = append(ids, c.SchoolID)
	}
	if err != nil || !reflect.DeepEqual(ids, []string{"sch_core", "sch_eng", "sch_radar", "sch_tres"}) {
		t.Fatalf("migradas = %v %v", ids, err)
	}
	var raw struct {
		Modules []string `bson:"modules"`
		Version int      `bson:"modules_version"`
	}
	if err := coll.FindOne(ctx, bson.M{"_id": "sch_tres"}).Decode(&raw); err != nil {
		t.Fatal(err)
	}
	if len(raw.Modules) != len(all) || raw.Version != 4 {
		t.Fatalf("gravado = %+v", raw)
	}
	if err := coll.FindOne(ctx, bson.M{"_id": "sch_radar"}).Decode(&raw); err != nil || !reflect.DeepEqual(raw.Modules, []string{"correcao", "radar"}) {
		t.Fatalf("diagnóstico e intervenções não viraram o radar: %+v %v", raw, err)
	}
	if err := coll.FindOne(ctx, bson.M{"_id": "sch_novo"}).Decode(&raw); err != nil || !reflect.DeepEqual(raw.Modules, []string{"redacao_enem"}) {
		t.Fatalf("a migração mexeu na escola nova: %+v %v", raw, err)
	}
	if err := coll.FindOne(ctx, bson.M{"_id": "sch_null"}).Decode(&raw); err != nil || raw.Modules != nil {
		t.Fatalf("a migração mexeu na escola sem lista: %+v %v", raw, err)
	}
	again, err := repo.MigrateLegacySchoolModules(ctx)
	if err != nil || len(again) != 0 {
		t.Fatalf("segunda execução = %+v %v", again, err)
	}
}
