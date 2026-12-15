package e2e

import (
	"fmt"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Roteiro da escola (T-13, DO-03..DO-06): backoffice cria a escola → admin e
// coordenador aceitam → coordenador cria turmas com disciplinas e professores →
// cada professor vê só as próprias turmas e disciplinas. Pelo caminho, os
// critérios de aceite da escola pela API (ver traceability.md).

func TestIntegrationSchoolHTTP(t *testing.T) {
	e := newE2E(t)
	ef1 := e.grades["EF1_01"]
	mat, por, fis, ing := e.subs["MAT"], e.subs["POR"], e.subs["FIS"], e.subs["ING"]
	if ef1 == "" || mat == "" || por == "" || fis == "" || ing == "" {
		t.Fatalf("catálogo incompleto: %v %v", e.grades, e.subs)
	}

	// AC-41 (HTTP): 201 com escola, ano corrente ACTIVE e dois convites com link.
	r := e.want(e.do("POST", "/api/v1/backoffice/schools", e.ops, "", `{"name":"Colégio Ágape","document":"11.222.333/0001-81","teacherSeats":10,"aiMonthlyCredits":600,"admin":{"name":"Diretora Ana","email":"ana@agape.test"},"coordinator":{"name":"Coord Bia","email":"bia@agape.test"}}`), 201)
	if r.str("school", "document") != "11222333000181" || r.str("school", "status") != "ACTIVE" || r.str("academicYear", "status") != "ACTIVE" ||
		!strings.HasPrefix(r.str("invites", "1", "link"), "https://app.didax.test/") || r.str("inviteErrors") != "[]" {
		t.Fatalf("cadastro: %s", r.raw)
	}
	// AC-43: CNPJ com verificador errado; CNPJ repetido.
	bad := e.want(e.do("POST", "/api/v1/backoffice/schools", e.ops, "", `{"name":"X Y","document":"11.222.333/0001-80","teacherSeats":1,"aiMonthlyCredits":600,"admin":{"name":"A B","email":"a@b.test"}}`), 422)
	if !strings.Contains(bad.raw, `"field":"document"`) {
		t.Fatal(bad.raw)
	}
	e.want(e.do("POST", "/api/v1/backoffice/schools", e.ops, "", `{"name":"X Y","document":"11222333000181","teacherSeats":1,"aiMonthlyCredits":600,"admin":{"name":"A B","email":"a@b.test"}}`), 409)
	// Corpo: teacherSeats, aiMonthlyCredits (SPEC-004 FR-62) e admin obrigatórios; campo desconhecido 422.
	req := e.want(e.do("POST", "/api/v1/backoffice/schools", e.ops, "", `{"name":"X Y"}`), 422)
	if !strings.Contains(req.raw, `"teacherSeats"`) || !strings.Contains(req.raw, `"admin"`) || !strings.Contains(req.raw, `"aiMonthlyCredits"`) {
		t.Fatal(req.raw)
	}
	e.want(e.do("POST", "/api/v1/backoffice/schools", e.ops, "", `{"name":"X Y","teacherSeats":1,"aiMonthlyCredits":600,"admin":{"name":"A","email":"a@b.test"},"trial":true}`), 422)

	s := e.newSchool("Escola Norte", "norte.test")
	other := e.newSchool("Escola Sul", "sul.test")

	// Backoffice: só platform admin; listagem com busca sem acento.
	e.want(e.do("GET", "/api/v1/backoffice/schools", s.admin, "", ""), 403)
	list := e.want(e.do("GET", "/api/v1/backoffice/schools?q=colegio", e.ops, "", ""), 200).items()
	if len(list) != 1 || list[0].(map[string]any)["subscription"].(map[string]any)["teacherSeats"] != float64(10) {
		t.Fatalf("listagem: %v", list)
	}
	if used := list[0].(map[string]any)["usedSeats"]; used != float64(0) {
		t.Fatalf("usedSeats = %v", used)
	}
	e.want(e.do("GET", "/api/v1/backoffice/schools?status=TRIAL", e.ops, "", ""), 422)

	// FR-37: escola atual.
	if got := e.want(e.do("GET", "/api/v1/schools/current", s.teacher, s.id, ""), 200); got.str("name") != "Escola Norte" {
		t.Fatal(got.raw)
	}
	e.want(e.do("GET", "/api/v1/schools/current", s.teacher, "", ""), 422)       // sem X-School-Id
	e.want(e.do("GET", "/api/v1/schools/current", s.teacher, other.id, ""), 403) // escola de que não é membro
	e.want(e.do("GET", "/api/v1/schools/current", "", s.id, ""), 401)
	e.want(e.do("PATCH", "/api/v1/schools/current", s.coord, s.id, `{"name":"Outra"}`), 403)
	if got := e.want(e.do("PATCH", "/api/v1/schools/current", s.admin, s.id, `{"name":"Escola Norte II","document":"11444777000161"}`), 200); got.str("document") != "11444777000161" {
		t.Fatal(got.raw)
	}

	// AC-44, AC-56: anos letivos.
	e.want(e.do("POST", "/api/v1/schools/current/academic-years", s.admin, s.id, `{"year":2026}`), 409)
	e.want(e.do("POST", "/api/v1/schools/current/academic-years", s.coord, s.id, `{"year":2027}`), 403)
	e.want(e.do("POST", "/api/v1/schools/current/academic-years", s.admin, s.id, `{}`), 422)
	y27 := e.want(e.do("POST", "/api/v1/schools/current/academic-years", s.admin, s.id, `{"year":2027}`), 201).str("id")
	e.want(e.do("POST", "/api/v1/schools/current/academic-years/"+y27+"/activate", s.admin, s.id, ""), 409)
	if years := e.want(e.do("GET", "/api/v1/schools/current/academic-years", s.teacher, s.id, ""), 200).items(); len(years) != 2 {
		t.Fatalf("anos: %v", years)
	}

	// AC-45: Física fora da matriz e Inglês inativo.
	e.want(e.do("PUT", "/api/v1/backoffice/curriculum/subjects/ING", e.ops, "", `{"name":"Língua Inglesa","isActive":false}`), 200)
	bad = e.want(e.do("POST", "/api/v1/schools/current/class-groups", s.coord, s.id, fmt.Sprintf(
		`{"academicYearId":%q,"gradeLevelId":%q,"name":"1º A","shift":"MORNING","subjects":[{"subjectId":%q},{"subjectId":%q}]}`, s.year, ef1, fis, ing)), 422)
	if !strings.Contains(bad.raw, `{"field":"subjects[0].subjectId","reason":"NOT_IN_MATRIX"}`) || !strings.Contains(bad.raw, `{"field":"subjects[1].subjectId","reason":"INACTIVE"}`) {
		t.Fatalf("AC-45: %s", bad.raw)
	}

	// AC-47: coordenador e professor de outra escola como professor.
	bad = e.want(e.do("POST", "/api/v1/schools/current/class-groups", s.coord, s.id, fmt.Sprintf(
		`{"academicYearId":%q,"gradeLevelId":%q,"name":"1º A","shift":"MORNING","subjects":[{"subjectId":%q,"teacherUserId":%q},{"subjectId":%q,"teacherUserId":%q}]}`,
		s.year, ef1, mat, s.coordID, por, other.teacherID)), 422)
	if !strings.Contains(bad.raw, "NOT_TEACHER") || !strings.Contains(bad.raw, "NOT_MEMBER") {
		t.Fatalf("AC-47: %s", bad.raw)
	}

	// Turmas: A com Caio em MAT e Duda em POR; B só com Duda.
	ga := e.want(e.do("POST", "/api/v1/schools/current/class-groups", s.coord, s.id, fmt.Sprintf(
		`{"academicYearId":%q,"gradeLevelId":%q,"name":"1º A","shift":"MORNING","subjects":[{"subjectId":%q,"teacherUserId":%q},{"subjectId":%q,"teacherUserId":%q,"weeklyLessons":3}]}`,
		s.year, ef1, mat, s.teacherID, por, s.t2ID)), 201)
	if ga.str("gradeLevel", "code") != "EF1_01" || ga.str("subjects", "0", "code") != "MAT" || ga.str("subjects", "0", "teacher", "name") != "Prof caio" ||
		ga.str("subjects", "1", "weeklyLessons") != "3" {
		t.Fatalf("turma: %s", ga.raw)
	}
	gaID := ga.str("id")
	gbID := e.want(e.do("POST", "/api/v1/schools/current/class-groups", s.admin, s.id, fmt.Sprintf(
		`{"academicYearId":%q,"gradeLevelId":%q,"name":"1º B","shift":"MORNING","subjects":[{"subjectId":%q,"teacherUserId":%q}]}`, s.year, ef1, mat, s.t2ID)), 201).str("id")
	// AC-46: mesma turma com outra caixa e espaços; disciplina repetida.
	e.want(e.do("POST", "/api/v1/schools/current/class-groups", s.coord, s.id, fmt.Sprintf(`{"academicYearId":%q,"gradeLevelId":%q,"name":" 1º   a ","shift":"MORNING"}`, s.year, ef1)), 409)
	e.want(e.do("POST", "/api/v1/schools/current/class-groups", s.coord, s.id, fmt.Sprintf(`{"academicYearId":%q,"gradeLevelId":%q,"name":"1º C","shift":"MORNING","subjects":[{"subjectId":%q},{"subjectId":%q}]}`, s.year, ef1, mat, mat)), 422)
	// AC-56: professor não cria; coordenador não arquiva.
	e.want(e.do("POST", "/api/v1/schools/current/class-groups", s.teacher, s.id, fmt.Sprintf(`{"academicYearId":%q,"gradeLevelId":%q,"name":"X","shift":"MORNING"}`, s.year, ef1)), 403)
	e.want(e.do("PATCH", "/api/v1/schools/current/class-groups/"+gbID, s.coord, s.id, `{"status":"ARCHIVED"}`), 403)

	// AC-48: Caio vê só a turma A e só Matemática; a B por ID → 404.
	mine := e.want(e.do("GET", "/api/v1/schools/current/class-groups", s.teacher, s.id, ""), 200).items()
	if len(mine) != 1 || mine[0].(map[string]any)["id"] != gaID || len(mine[0].(map[string]any)["subjects"].([]any)) != 1 {
		t.Fatalf("AC-48: %v", mine)
	}
	e.want(e.do("GET", "/api/v1/schools/current/class-groups/"+gbID, s.teacher, s.id, ""), 404)
	if all := e.want(e.do("GET", "/api/v1/schools/current/class-groups", s.coord, s.id, ""), 200).items(); len(all) != 2 {
		t.Fatalf("coordenador: %v", all)
	}
	// AC-49: membro da outra escola pede a turma A.
	e.want(e.do("GET", "/api/v1/schools/current/class-groups/"+gaID, other.admin, other.id, ""), 404)

	// AC-50: PUT tira Matemática e devolve; mesmo conjunto final.
	put := e.want(e.do("PUT", "/api/v1/schools/current/class-groups/"+gaID+"/subjects", s.coord, s.id, fmt.Sprintf(`{"subjects":[{"subjectId":%q,"teacherUserId":%q}]}`, por, s.t2ID)), 200)
	if put.str("subjects", "0", "code") != "POR" || len(put.body["subjects"].([]any)) != 1 {
		t.Fatal(put.raw)
	}
	e.want(e.do("GET", "/api/v1/schools/current/class-groups/"+gaID, s.teacher, s.id, ""), 404) // Caio saiu da turma
	e.want(e.do("PUT", "/api/v1/schools/current/class-groups/"+gaID+"/subjects", s.coord, s.id, fmt.Sprintf(`{"subjects":[{"subjectId":%q,"teacherUserId":%q},{"subjectId":%q,"teacherUserId":%q}]}`, mat, s.teacherID, por, s.t2ID)), 200)
	e.want(e.do("GET", "/api/v1/schools/current/class-groups/"+gaID, s.teacher, s.id, ""), 200)
	e.want(e.do("PUT", "/api/v1/schools/current/class-groups/"+gaID+"/subjects", s.coord, s.id, `{}`), 422)

	// FR-47: renomear (coordenador), arquivar (admin), filtrar arquivadas.
	if got := e.want(e.do("PATCH", "/api/v1/schools/current/class-groups/"+gbID, s.coord, s.id, `{"name":"1º Z","shift":"AFTERNOON"}`), 200); got.str("shift") != "AFTERNOON" {
		t.Fatal(got.raw)
	}
	e.want(e.do("PATCH", "/api/v1/schools/current/class-groups/"+gbID, s.admin, s.id, `{"status":"ARCHIVED"}`), 200)
	if arch := e.want(e.do("GET", "/api/v1/schools/current/class-groups?status=ARCHIVED", s.coord, s.id, ""), 200).items(); len(arch) != 1 || arch[0].(map[string]any)["id"] != gbID {
		t.Fatalf("arquivadas: %v", arch)
	}
	e.want(e.do("GET", "/api/v1/schools/current/class-groups?academicYearId="+other.year, s.coord, s.id, ""), 404)

	// FR-55: vagas (10 contratadas no cadastro, 2 professores).
	seats := e.want(e.do("GET", "/api/v1/schools/current/seats", s.coord, s.id, ""), 200)
	if strings.TrimSpace(seats.raw) != `{"teacherSeats":10,"used":2,"available":8}` {
		t.Fatalf("vagas: %s", seats.raw)
	}
	e.want(e.do("GET", "/api/v1/schools/current/seats", s.teacher, s.id, ""), 403)

	// AC-44: fecha o ano, ativa o 2027; turma no ano fechado → 409.
	e.want(e.do("POST", "/api/v1/schools/current/academic-years/"+s.year+"/close", s.admin, s.id, ""), 200)
	e.want(e.do("POST", "/api/v1/schools/current/academic-years/"+y27+"/activate", s.admin, s.id, ""), 200)
	e.want(e.do("POST", "/api/v1/schools/current/class-groups", s.coord, s.id, fmt.Sprintf(`{"academicYearId":%q,"gradeLevelId":%q,"name":"1º Y","shift":"MORNING"}`, s.year, ef1)), 409)

	// AC-53 e AC-54 (assinatura suspensa) ficam em billing_test.go.

	// AC-55: convite do backoffice para escola inexistente.
	e.want(e.do("POST", "/api/v1/backoffice/schools/"+bson.NewObjectID().Hex()+"/invites", e.ops, "", `{"email":"x@y.test","name":"X Y","role":"TEACHER"}`), 404)
}
