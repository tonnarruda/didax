# Rastreabilidade — SPEC-025

Cada requisito → onde está no código → que teste o prova. Caminhos do backend relativos a `backend/internal/`; do front, a `frontend/src/`. Verificado em 16/12/2026: `go vet ./...` e `go test ./...` com `MONGO_URI` (Mongo real), `npm test` (484), `npm run lint`, os dois builds, e2e (`e2e/`) e QA no navegador (TC-01 a TC-21, casos no `tmp/claude/SPEC-025/` local).

## Turma (TU)

| ID | Código | Testes |
|---|---|---|
| TU-01 | `domain/access/access.go` (ações `Organize`, `Archive`; recurso `Student`); `domain/classroom/class.go` `CanEdit`, `CanEnroll`, `CanArchive` | `domain/access` TestMatrix; `domain/classroom` TestOrganizeEnrollArchive; `app/classes` TestProfessorCannotOrganizeClass; `httpapi` TestProfessorCannotManageByAPI; QA TC-12, TC-14, TC-16 |
| TU-02 | `domain/classroom/class.go` `CanEdit` sem a regra do único professor | `app/classes` TestCoordinatorOrganizesInScope |
| TU-03 | `app/classes/service.go` `Create` (Organize, D2), `CanCreate`; `pages/ClassesListPage.jsx` (`can_create`) | `app/classes` TestCoordinatorOrganizesInScope; QA TC-01, TC-11, TC-12 |
| TU-04 | `app/classes/service.go` `Update`, `changeTeachers`, `SetStatus` (CanEdit), arquivar com `CanArchive` | `httpapi` TestClassAdministration, TestClassStatus; QA TC-14 |
| TU-05 | `app/classes/service.go` `Delete`; `adapters/{memrepo,mongo}/students.go` `ClassHasRecords` | `app/classes` TestDeleteOnlyEmptyClass; `adapters/mongo` TestClassHasRecords |
| TU-06 | `httpapi/classes.go` `permissions` (edit, enroll, teachers, status, archive) e `can_create` | `httpapi` TestProfessorCannotManageByAPI; QA TC-01, TC-14 |
| TU-07 | `httpapi/auth.go` `resolveActor` (professor: `TeacherClassIDs`); `app/classes/service.go` `TeacherClassIDs` | `httpapi` TestShareWithClassFollowsTeacherLink (falsificado: sem a correção, falha) |

## Aluno (AL)

| ID | Código | Testes |
|---|---|---|
| AL-01 | `domain/student/student.go` (`New`, `Apply`, `NameKey`, `CodeKey`) | `app/classes` TestStudentIsSingleRecord; QA TC-03 |
| AL-02 | `adapters/mongo/students.go` índice `code_unique`; `app/classes/students.go` `ensureCodeFree` | `app/classes` TestStudentCodeAndHomonym; `adapters/mongo` TestStudentRegistrationCodeUnique |
| AL-03 | `app/classes/students.go` `CreateStudent` (`DuplicateError`); `httpapi/students.go` 409 `possible_duplicate`; `components/NewStudentForm.jsx` | `app/classes` TestStudentCodeAndHomonym; `httpapi` TestManagementEnrollsAndGivesAccess; QA TC-03 |
| AL-04 | `app/classes/students.go` `ListStudents`, `GetStudent`, `UpdateStudent`; `pages/StudentsPage.jsx`, `pages/StudentDetailPage.jsx` | `adapters/mongo` TestListStudentsFilters; QA TC-08, TC-09 |
| AL-05 | `app/classes/students.go` `applyStudentStatus` (encerra com `left_school`, suspende e devolve a conta) | `app/classes` TestInactivateStudent; QA TC-09 |
| AL-06 | `adapters/mongo/privacy.go` (pegada, anonimização e exclusão pelo cadastro e pelas matrículas) | `adapters/mongo` TestStudentFootprint, TestAnonymizeStudent, TestDeleteStudentWithoutHistory, TestPrivacyServiceExportAfterAnonymize |

## Matrícula (MT)

| ID | Código | Testes |
|---|---|---|
| MT-01 | `domain/student/student.go` `Enrollment`, `End`, `ValidReason`, `CountsForClass` | `app/classes` TestStudentIsSingleRecord; `front lib/enrollment.test.js` |
| MT-02 | `adapters/mongo/students.go` índice parcial `active_per_year_unique`; `enrollOne` trata o conflito | `adapters/mongo` TestEnrollmentActivePerYearConcurrent (T-06) |
| MT-03 | `app/classes/students.go` `EnrollStudents`; `httpapi/students.go` `enrollStudents`; `components/EnrollStudentsModal.jsx` | `httpapi` TestManagementEnrollsAndGivesAccess; QA TC-04 |
| MT-04 | `app/classes/students.go` `Transfer`; `components/EnrollmentActions.jsx` `TransferModal` | `httpapi` TestTransferredStudentSeesNewClass (T-09); QA TC-05 |
| MT-05 | `app/classes/students.go` `EndEnrollment`; `components/EnrollmentActions.jsx` `EndEnrollmentModal` | `httpapi` TestReadsFollowEnrollment; QA TC-06 |
| MT-06 | `app/classes/students.go` `ClassRoster`; `httpapi/students.go` `classRoster` (GET `/v1/classes/{id}/students`); `httpapi/classes.go` (professor sem e-mail) | `httpapi` TestStudentClassRosterOmitsEmail (T-10); QA TC-02, TC-12 |
| MT-07 | `httpapi/server.go` (rotas antigas de aluno removidas); `api/classes.js` sem `addStudent`/`removeStudent` | `arch` TestNoLegacyRosterWrites, TestNoLegacyRosterInFrontend (T-14); `httpapi` TestClassRoutesGap |
| MT-08 | `adapters/mongo/students.go` `hydrate`; `adapters/memrepo/students.go` `hydrateLocked` (desvio: visão de leitura) | `adapters/mongo` TestClassRosterFromEnrollments; `arch` TestNoLegacyRosterWrites |

## Acesso do aluno (AA)

| ID | Código | Testes |
|---|---|---|
| AA-01 | `app/classes/accounts.go` `createAccount` (conta com o ID do aluno, grava `Student.UserID`) | `httpapi` TestManagementEnrollsAndGivesAccess; QA TC-07 |
| AA-02 | `app/classes/accounts.go` `StudentAccessByID` (só `CanEnroll`); `httpapi/students.go` | `httpapi` TestProfessorCannotManageByAPI, TestStudentsAccessAllCreatesOnlyMissing |
| AA-03 | `app/classes/students.go` `EnrolledClassIDs` (`CountsForClass`); `httpapi/auth.go` | `httpapi` TestTransferredStudentSeesNewClass, TestReadsFollowEnrollment; QA TC-17 |
| AA-04 | `pages/ClassesListPage.jsx` (vazio do aluno); conta suspensa em `applyStudentStatus` | `app/classes` TestInactivateStudent |

## Professor (PF)

| ID | Código | Testes |
|---|---|---|
| PF-01 | `app/backoffice/adduser.go` `InviteTeacher`; `httpapi/students.go` `inviteTeacher`; `pages/TeachersPage.jsx` | `app/backoffice` TestInviteTeacherBySchool (T-11); `httpapi` TestSchoolInvitesTeacher; QA TC-10 |
| PF-02 | `app/backoffice/adduser.go` `addMember` → `ensureTeacherSeats` | `httpapi` TestTeacherLimit |
| PF-03 | `app/backoffice/adduser.go` `ReissueTeacherInvite`; `httpapi/classes.go` lista com `status` | `httpapi` TestSchoolInvitesTeacher; QA TC-10 |
| PF-04 | `app/classes/service.go` `ensureRole` (pendente aceito); `ClassesListPage.jsx` mostra "(convite pendente)" | `httpapi` TestSchoolInvitesTeacher; QA TC-11 |

## Virada (VA)

| ID | Código | Testes |
|---|---|---|
| VA-01 | `app/classes/year.go` `reenroll` (sem fechar o ano antigo) e `closeYearEnrollments` no `EndOld` (desvio registrado) | `app/classes` TestRolloverReenrolls (T-12); `httpapi` TestClassRollover; QA TC-18 |
| VA-02 | `app/classes/year.go` `SkipStudents`, `AlreadyEnrolled`; `pages/RolloverPage.jsx` | `app/classes` TestRolloverReenrolls; QA TC-18 |

## Backoffice (BO)

| ID | Código | Testes |
|---|---|---|
| BO-01 | `app/backoffice/import.go` e `csv.go` apagados; rota removida; `backoffice/SchoolPage.jsx` sem "Importar planilha" | `httpapi` TestBackofficeImportRemoved (T-13); e2e "importação não existe mais…"; `arch` (T-14) |
| BO-02 | `app/backoffice/adduser.go` `AddUser` (só gestão); `backoffice/AddUserForm.jsx` | `app/backoffice` TestAddUserOnlyStaff (T-13); e2e "Adicionar pessoa só tem a gestão…" |
| BO-03 | `app/backoffice/onboarding.go` (etapa `estrutura` exige matrícula) | `app/backoffice` TestOnboardingStageAdvances |
| BO-04 | `app/backoffice/views.go` (turmas e usuários pela turma); `backoffice/format.js` `classesById` | `backoffice/format.test.js` "classesById…" |

## Seed e dados (SD)

| ID | Código | Testes |
|---|---|---|
| SD-01 | `cmd/api/main.go` `seedDemoClasses`; `app/identity/service.go` `SeedDemoUsers`; `cmd/seed-letramento` (`enrollAll`) | `cmd/api` TestSeedDemoClasses (T-15, memrepo e Mongo); `app/identity` TestSeedDemoUsers |
| SD-02 | Sem migração (decisão D4) | — |
| SD-03 | Leitura pela matrícula em todos os módulos (via a visão `Class.Students` e `EnrolledClassIDs`) | `httpapi` TestReadsFollowEnrollment (T-16); `app/classes` TestAttendanceFollowsEnrollment; suíte completa |
| SD-04 | `lib/classGroups.js` sem `groupStudentClasses`; `backoffice/format.js` sem `groupClasses` | `arch` TestNoLegacyRosterInFrontend; QA TC-17 |

## Telas (UI)

| ID | Código | Evidência |
|---|---|---|
| UI-01 | `pages/ClassesListPage.jsx` | QA TC-12, TC-13 |
| UI-02 | `pages/ClassDetailPage.jsx` (permissões; ações da turma e da matrícula) | QA TC-02, TC-12, TC-14, TC-16 |
| UI-03 | `components/EnrollStudentsModal.jsx`, `NewStudentForm.jsx`, `EnrollmentActions.jsx`, `lib/enrollment.js` | `lib/enrollment.test.js`; QA TC-03 a TC-06, TC-19 |
| UI-04 | `pages/StudentsPage.jsx`, `pages/StudentDetailPage.jsx`; rotas e menus em `main.jsx` e `data/mock.js` | QA TC-08, TC-09, TC-15, TC-20 |
| UI-05 | `pages/TeachersPage.jsx` | QA TC-10, TC-19 |
| UI-06 | `pages/RolloverPage.jsx` | QA TC-18 |
| UI-07 | `backoffice/SchoolPage.jsx`, `backoffice/AddUserForm.jsx` | e2e `backoffice.spec.ts` (SPEC-025); QA TC-21 |
| UI-08 | `pages/ClassesListPage.jsx` (aluno) | QA TC-17 |
