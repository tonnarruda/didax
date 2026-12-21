package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/organization"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// D-23: o cadastro genérico do backoffice guarda o struct inteiro (com o
// perfil embutido, datas e ponteiros) e devolve igual; ID repetido é conflito.
func TestRecordStoreMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	end := t0.Add(time.Hour)
	o := organization.Organization{ID: "org_1", Profile: organization.Profile{Name: "Rede", CNPJ: "11222333000181", Address: school.Address{UF: "SP"}}, Status: organization.StatusActive, CreatedAt: t0, SuspendedSchools: []string{"a"}}
	if err := repo.InsertRecord(ctx, "organizations", o.ID, o); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertRecord(ctx, "organizations", o.ID, o); err == nil {
		t.Fatal("ID repetido aceito")
	}
	l := organization.Link{ID: "lnk_1", SchoolID: "sch", OrganizationID: "org_1", StartedAt: t0, EndedAt: &end}
	if err := repo.PutRecord(ctx, "organization_links", l.ID, l); err != nil {
		t.Fatal(err)
	}
	var got organization.Organization
	if err := repo.GetRecord(ctx, "organizations", "org_1", &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "Rede" || got.Address.UF != "SP" || !got.CreatedAt.Equal(t0) || len(got.SuspendedSchools) != 1 {
		t.Fatalf("relido = %+v", got)
	}
	var links []organization.Link
	if err := repo.ListRecords(ctx, "organization_links", &links); err != nil || len(links) != 1 || links[0].EndedAt == nil || !links[0].EndedAt.Equal(end) {
		t.Fatalf("links = %+v %v", links, err)
	}
	var none []organization.Link
	if err := repo.ListRecords(ctx, "vazio", &none); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("lista vazia = %v %v", none, err)
	}
	if err := repo.DeleteRecord(ctx, "organizations", "org_1"); err != nil {
		t.Fatal(err)
	}
	if err := repo.GetRecord(ctx, "organizations", "org_1", &got); err == nil {
		t.Fatal("apagado ainda existe")
	}
}
