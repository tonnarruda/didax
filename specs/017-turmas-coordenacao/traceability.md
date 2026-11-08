# Rastreabilidade — SPEC-017

| ID | Código | Testes |
|---|---|---|
| TU-01 | `app/classes/service.go` canAdminClasses | classes TestProfessorCannotManageClasses; httpapi TestProfessorCannotMutateClassesHTTP; E2E "professor só consulta…"; real: POST como professora → 403 |
| TU-02 | `service.go` Create, validOwner, linkUser | TestCoordinationCreatesClassWithOwner, TestCreateRejectsInvalidOwner |
| TU-03 | `service.go` Update | TestUpdateRenamesAndChangesOwner; E2E "troca o professor…" |
| TU-04 | `service.go` Delete | TestDeleteOnlyEmptyClass; httpapi TestDeleteClassWithStudentsHTTP; E2E "não exclui turma com alunos" |
| TU-05 | `service.go` AddStudent; `app/backoffice/provision.go`; `httpapi/classes.go` addStudent | TestEnrollExistingStudent, TestEnrollNewStudentProvisionsLogin; httpapi TestCoordinatorEnrollsNewStudentWithInvite (convite → login → vê a turma; auditoria); E2E smoke; real: Célia criou turma e matriculou aluno novo, que entrou |
| TU-06 | `service.go` RemoveStudent | TestRemoveStudentBothSides; E2E (modal de confirmação) |
| TU-07 | `service.go` People; `httpapi/classes.go` schoolPeople | TestPeople; httpapi TestSchoolPeopleHTTP |
| TU-08 | `pages/ClassesListPage.jsx`, `pages/ClassDetailPage.jsx`, `components/ConfirmDialog.jsx`, `components/InviteLink.jsx` | E2E `turmas_coordenacao.spec.ts` (4 cenários, falham com diálogo nativo) |
