package classes_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// batchDir é um diretório que oferece a busca em lote, como o Mongo, e conta
// as idas: com o banco longe da API, cada uma custa ~180 ms.
type batchDir struct {
	ports.UserDirectory
	users        map[string]*domainid.User
	byID, batchN int
}

func (d *batchDir) FindUserByID(_ context.Context, id string) (*domainid.User, error) {
	d.byID++
	return d.users[id], nil
}

func (d *batchDir) FindUsersByIDs(_ context.Context, tenantID string, ids []string) ([]*domainid.User, error) {
	d.batchN++
	var out []*domainid.User
	for _, id := range ids {
		if u := d.users[id]; u != nil && u.TenantID == tenantID {
			out = append(out, u)
		}
	}
	return out, nil
}

// Vários professores em várias turmas da mesma escola: uma consulta só, e
// nunca uma por professor. Quem é de outra escola fica sem nome, como antes.
func TestTeacherNamesBuscaEmLote(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	dir := &batchDir{users: map[string]*domainid.User{
		"usr_ana":  {ID: "usr_ana", Name: "Ana", TenantID: "sch_a"},
		"usr_bia":  {ID: "usr_bia", Name: "Bia", TenantID: "sch_a"},
		"usr_caio": {ID: "usr_caio", Name: "Caio", TenantID: "sch_a"},
		"usr_out":  {ID: "usr_out", Name: "Outra escola", TenantID: "sch_b"},
	}}
	svc := classes.New(memrepo.New(), &sys.FixedClock{T: now}, &sys.SeqIDGen{}, nil).WithDirectory(dir)

	var list []*classroom.Class
	for i, teacher := range []string{"usr_ana", "usr_bia", "usr_ana", "usr_caio", "usr_out", "usr_sumiu"} {
		c, err := classroom.New("cls_"+string(rune('a'+i)), "sch_a", teacher, "Turma", "7º ano", "Ciências", now)
		if err != nil {
			t.Fatal(err)
		}
		list = append(list, c)
	}

	names := svc.TeacherNames(context.Background(), list...)

	if dir.batchN != 1 || dir.byID != 0 {
		t.Fatalf("idas ao banco: lote=%d, uma a uma=%d; quero 1 e 0", dir.batchN, dir.byID)
	}
	want := map[string]string{"usr_ana": "Ana", "usr_bia": "Bia", "usr_caio": "Caio", "usr_out": "", "usr_sumiu": ""}
	if len(names) != len(want) {
		t.Fatalf("nomes = %v; quero %v", names, want)
	}
	for id, n := range want {
		if got, ok := names[id]; !ok || got != n {
			t.Errorf("nome de %s = %q (presente=%v); quero %q", id, got, ok, n)
		}
	}
}
