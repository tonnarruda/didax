package backoffice

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Situações de cada linha no relatório.
const (
	OutcomeCreated  = "criado"
	OutcomeClassNew = "criada"
	OutcomeExisting = "existente"
	OutcomeUpdated  = "atualizada"
	OutcomeWouldAdd = "seria criado"
	OutcomeWouldUpd = "seria atualizada"
)

const maxCodeLen = 40

// ImportInput é uma importação de uma escola (IM-01..IM-14).
type ImportInput struct {
	SchoolID       string
	Classes        []ClassRow
	Users          []UserRow
	DryRun         bool
	InviteTTL      time.Duration
	ReissuePending bool
	// auditAction troca a ação auditada (adição manual de um usuário).
	auditAction string
}

// UserResult é o resultado de uma linha de usuarios.csv.
type UserResult struct {
	Line  int
	Role  lessonplan.Role
	Name  string
	Login string
	// Username é o usuário de acesso (obrigatório): para quem tem e-mail, Login
	// mostra o e-mail e este campo diz o usuário gerado.
	Username        string
	Outcome         string
	InviteToken     string
	InviteExpiresAt time.Time
}

// ClassResult é o resultado de uma linha de turmas.csv.
type ClassResult struct {
	Line    int
	Code    string
	Name    string
	ID      string
	Outcome string
}

// ImportReport descreve o que a importação fez (ou faria, em dry-run).
type ImportReport struct {
	SchoolID    string
	DryRun      bool
	Errors      []RowError
	Users       []UserResult
	Classes     []ClassResult
	Enrollments int
}

// HasErrors indica que nada foi gravado por erro de validação (IM-03).
func (r *ImportReport) HasErrors() bool { return len(r.Errors) > 0 }

type plannedUser struct {
	row       UserRow
	role      lessonplan.Role
	email     string
	username  string
	generated bool
	existing  *domainid.User
	id        string
	classIDs  []string
	// fillEmail / fillUsername completam o cadastro existente que não tinha o campo.
	fillEmail    bool
	fillUsername bool
}

func (p *plannedUser) login() string {
	if p.email != "" {
		return p.email
	}
	return p.username
}

type plannedClass struct {
	row      ClassRow
	id       string
	ownerID  string
	existing *classroom.Class
}

// Import valida tudo e só então grava (IM-03). Reexecutar é seguro (IM-05):
// se a gravação falhar no meio, rodar de novo completa o que faltou.
func (s *Service) Import(ctx context.Context, in ImportInput) (*ImportReport, error) {
	sc, err := s.schools.FindSchool(ctx, in.SchoolID)
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return nil, lessonplan.Invalid(fmt.Sprintf("escola %q não cadastrada: rode antes `school create`", in.SchoolID))
		}
		return nil, err
	}
	tenant := sc.ID
	rep := &ImportReport{SchoolID: tenant, DryRun: in.DryRun}
	addErr := func(file string, line int, format string, args ...any) {
		rep.Errors = append(rep.Errors, RowError{File: file, Line: line, Message: fmt.Sprintf(format, args...)})
	}

	existingClasses := map[string]*classroom.Class{}
	list, err := s.classes.ListClasses(ctx, tenant, "")
	if err != nil {
		return nil, err
	}
	for _, c := range list {
		existingClasses[c.ID] = c
	}

	users := s.planUsers(ctx, tenant, in.Users, addErr)
	classes := s.planClasses(ctx, tenant, in.Classes, users, existingClasses, addErr)

	// IM-10: toda turma do aluno precisa existir no arquivo ou na escola.
	inFile := map[string]bool{}
	for _, c := range classes {
		inFile[c.id] = true
	}
	for _, p := range users {
		for _, code := range p.row.Classes {
			id := ClassIDForYear(tenant, code, s.importYear())
			if !inFile[id] && existingClasses[id] == nil {
				addErr(FileUsers, p.row.Line, "turma %q não está em turmas.csv nem cadastrada na escola", code)
				continue
			}
			p.classIDs = appendUnique(p.classIDs, id)
		}
		for _, id := range p.row.ClassIDs {
			if existingClasses[id] == nil {
				addErr(FileUsers, p.row.Line, "turma não encontrada nesta escola")
				continue
			}
			p.classIDs = appendUnique(p.classIDs, id)
		}
	}

	// IM-03: as regras de domínio de turma e matrícula rodam aqui, numa cópia,
	// para que nenhum erro apareça só depois de começar a gravar.
	sim := s.simulate(tenant, users, classes, existingClasses, addErr)

	if rep.HasErrors() {
		return rep, nil
	}
	// Limite de professores (SPEC-022 LP-04): professor novo ocupa vaga, na
	// simulação também, para o erro aparecer antes de gravar.
	if err := s.ensureTeacherSeats(ctx, tenant, newTeachers(users)); err != nil {
		return rep, err
	}
	rep.Enrollments = sim.enrollments
	if in.DryRun {
		fillDryRun(rep, users, classes)
		return rep, nil
	}
	applyErr := s.apply(ctx, tenant, in, rep, users, classes, sim)
	if newTeachers(users) > 0 {
		s.warnTeacherLimit(ctx, tenant)
	}
	detail := fmt.Sprintf("%d usuário(s), %d turma(s), %d matrícula(s)", len(rep.Users), len(rep.Classes), rep.Enrollments)
	if applyErr != nil {
		detail = "interrompida: " + applyErr.Error()
	}
	action, target := operator.ActionImport, tenant
	if in.auditAction != "" {
		action, detail = in.auditAction, ""
		if len(rep.Users) == 1 {
			target = rep.Users[0].Login
		}
	}
	if err := s.record(ctx, action, tenant, target, detail); err != nil {
		return rep, errors.Join(applyErr, err)
	}
	return rep, applyErr
}

// simulation é o estado final das turmas, calculado antes de gravar.
type simulation struct {
	classes     map[string]*classroom.Class
	order       []string
	isNew       map[string]bool
	changed     map[string]bool
	enrollments int
}

func (s *Service) simulate(tenant string, users []*plannedUser, classes []*plannedClass, existing map[string]*classroom.Class, addErr func(string, int, string, ...any)) *simulation {
	now := s.clock.Now()
	sim := &simulation{classes: map[string]*classroom.Class{}, isNew: map[string]bool{}, changed: map[string]bool{}}
	track := func(id string, c *classroom.Class) {
		if _, ok := sim.classes[id]; !ok {
			sim.order = append(sim.order, id)
		}
		sim.classes[id] = c
	}
	for _, pc := range classes {
		if pc.existing != nil {
			c := cloneClass(pc.existing)
			if err := c.Rename(pc.row.Name, pc.row.Grade, now); err != nil {
				addErr(FileClasses, pc.row.Line, "%s", errText(err))
				continue
			}
			// A linha diz quem dá esta disciplina: cria o vínculo ou troca o
			// professor dela, sem mexer nas outras disciplinas (F1-02).
			if pc.ownerID != "" {
				if err := c.SetTeacher(pc.ownerID, pc.row.Subject, now); err != nil {
					addErr(FileClasses, pc.row.Line, "%s", errText(err))
					continue
				}
			}
			track(pc.id, c)
			sim.changed[pc.id] = true
			continue
		}
		c, err := classroom.New(pc.id, tenant, pc.ownerID, pc.row.Name, pc.row.Grade, pc.row.Subject, now)
		if err != nil {
			addErr(FileClasses, pc.row.Line, "%s", errText(err))
			continue
		}
		track(pc.id, c)
		sim.isNew[pc.id] = true
	}
	for _, p := range users {
		if p.role != lessonplan.RoleStudent {
			continue
		}
		for _, id := range p.classIDs {
			c, ok := sim.classes[id]
			if !ok {
				ex := existing[id]
				if ex == nil {
					continue // a turma já falhou na validação acima
				}
				c = cloneClass(ex)
				track(id, c)
			}
			if c.HasStudent(p.id) {
				continue
			}
			if _, err := c.AddStudent(p.id, p.row.Name, p.email, now); err != nil {
				addErr(FileUsers, p.row.Line, "turma %q: %s", c.Name, errText(err))
				continue
			}
			sim.changed[id] = true
			sim.enrollments++
		}
	}
	return sim
}

func cloneClass(c *classroom.Class) *classroom.Class {
	cp := *c
	cp.Students = append([]classroom.Student(nil), c.Students...)
	cp.Teachers = append([]classroom.Assignment(nil), c.Teachers...)
	cp.Coordinators = append([]string(nil), c.Coordinators...)
	return &cp
}

// errText devolve a mensagem de domínio sem o prefixo do código.
func errText(err error) string {
	var e *lessonplan.Error
	if errors.As(err, &e) {
		return e.Message
	}
	return err.Error()
}

// planUsers aplica IM-06, IM-07, IM-08 sem gravar nada.
func (s *Service) planUsers(ctx context.Context, tenant string, rows []UserRow, addErr func(string, int, string, ...any)) []*plannedUser {
	var out []*plannedUser
	seen := map[string]int{}
	for _, row := range rows {
		role, ok := parseRole(row.Role)
		if !ok {
			addErr(FileUsers, row.Line, "papel inválido %q: use professor, coordenador, administrador ou aluno", row.Role)
			continue
		}
		name := strings.TrimSpace(row.Name)
		if name == "" {
			addErr(FileUsers, row.Line, "nome é obrigatório")
			continue
		}
		if utf8.RuneCountInString(name) > 120 {
			addErr(FileUsers, row.Line, "nome muito longo (máximo 120 caracteres)")
			continue
		}
		p := &plannedUser{
			row: row, role: role,
			email:    domainid.NormalizeEmail(row.Email),
			username: domainid.NormalizeUsername(row.Username),
		}
		p.row.Name = name
		if p.email != "" && !strings.Contains(p.email, "@") {
			addErr(FileUsers, row.Line, "e-mail inválido %q", row.Email)
			continue
		}
		if p.username != "" && !domainid.ValidUsername(p.username) {
			addErr(FileUsers, row.Line, "usuario inválido %q: use 3 a 64 caracteres entre letras minúsculas, números, ponto, _ ou -, sem @", row.Username)
			continue
		}
		if role == lessonplan.RoleStudent && len(row.Classes)+len(row.ClassIDs) == 0 {
			addErr(FileUsers, row.Line, "aluno precisa de pelo menos uma turma")
			continue
		}
		if p.email == "" && p.username == "" && role != lessonplan.RoleStudent {
			addErr(FileUsers, row.Line, "%s precisa de email ou usuario", role)
			continue
		}

		// Duplicidade no arquivo pelo que veio na linha; o usuário gerado é
		// conferido na hora de escolher (homônimos ganham sufixo).
		dup := false
		for _, key := range loginKeys(p.email, p.username) {
			if first, ok := seen[key]; ok {
				addErr(FileUsers, row.Line, "login repetido: já aparece na linha %d", first)
				dup = true
				break
			}
		}
		if dup {
			continue
		}

		existing, err := s.findExisting(ctx, p.email, p.username)
		if err != nil {
			addErr(FileUsers, row.Line, "%s", err.Error())
			continue
		}
		if existing != nil {
			switch {
			case existing.TenantID != tenant:
				addErr(FileUsers, row.Line, "login %q já pertence a outra escola", p.login())
				continue
			case existing.Role != role:
				addErr(FileUsers, row.Line, "login %q já está cadastrado com o papel %s", p.login(), existing.Role)
				continue
			}
			if p.username != "" && existing.Username != "" && existing.Username != p.username {
				addErr(FileUsers, row.Line, "login %q já está cadastrado com o usuario %q", p.login(), existing.Username)
				continue
			}
			if p.email != "" && existing.Email != "" && existing.Email != p.email {
				addErr(FileUsers, row.Line, "login %q já está cadastrado com o e-mail %q", p.login(), existing.Email)
				continue
			}
		}

		// Usuário é obrigatório e, sem a coluna usuario, sai do nome:
		// "nome.sobrenome" (com sufixo se já estiver em uso).
		if p.username == "" {
			if existing != nil && existing.Username != "" {
				p.username = existing.Username
			} else {
				generated, found, err := s.generateUsername(ctx, tenant, role, name, p.email == "", seen)
				if err != nil {
					addErr(FileUsers, row.Line, "não foi possível gerar um usuario a partir do nome: informe a coluna usuario")
					continue
				}
				p.username, p.generated = generated, true
				if existing == nil {
					existing = found
				}
			}
		}
		for _, key := range loginKeys(p.email, p.username) {
			seen[key] = row.Line
		}

		if existing != nil {
			p.fillUsername = p.username != "" && existing.Username == ""
			p.fillEmail = p.email != "" && existing.Email == ""
			p.existing = existing
			p.id = existing.ID
		} else {
			prefix := "usr"
			if role == lessonplan.RoleStudent {
				prefix = "stu"
			}
			p.id = s.ids.NewID(prefix)
		}
		out = append(out, p)
	}
	return out
}

// findExisting busca por e-mail e por usuário; os dois precisam apontar para a
// mesma pessoa (IM-08).
func (s *Service) findExisting(ctx context.Context, email, username string) (*domainid.User, error) {
	var byEmail, byUsername *domainid.User
	if email != "" {
		u, err := s.users.FindUserByEmail(ctx, email)
		if err != nil && lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return nil, err
		}
		byEmail = u
	}
	if username != "" {
		u, err := s.users.FindUserByUsername(ctx, username)
		if err != nil && lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return nil, err
		}
		byUsername = u
	}
	if byEmail != nil && byUsername != nil && byEmail.ID != byUsername.ID {
		return nil, fmt.Errorf("email e usuario pertencem a pessoas diferentes já cadastradas")
	}
	if byEmail != nil {
		return byEmail, nil
	}
	return byUsername, nil
}

// generateUsername escolhe o usuário "nome.sobrenome" livre, pulando o que já
// está no arquivo (seen) ou no diretório. Sem e-mail (reuse), o usuário é a
// própria identidade do aluno: um candidato que já pertence a um aluno de mesmo
// nome nesta escola é ele mesmo, e reimportar não duplica (IM-05). Nesse caso
// devolve o cadastro encontrado.
func (s *Service) generateUsername(ctx context.Context, tenant string, role lessonplan.Role, name string, reuse bool, seen map[string]int) (string, *domainid.User, error) {
	var found *domainid.User
	username, err := domainid.PickUsername(name, func(c string) (bool, error) {
		if _, inFile := seen[loginKey(c)]; inFile {
			return true, nil
		}
		u, err := s.users.FindUserByUsername(ctx, c)
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if reuse && u.TenantID == tenant && u.Role == role && u.Name == name && u.Email == "" {
			found = u
			return false, nil
		}
		return true, nil
	})
	if err != nil {
		return "", nil, err
	}
	return username, found, nil
}

// planClasses aplica IM-05 e IM-09 sem gravar nada.
func (s *Service) planClasses(ctx context.Context, tenant string, rows []ClassRow, users []*plannedUser, existing map[string]*classroom.Class, addErr func(string, int, string, ...any)) []*plannedClass {
	byLogin := map[string]*plannedUser{}
	for _, p := range users {
		for _, key := range loginKeys(p.email, p.username) {
			byLogin[key] = p
		}
	}
	var out []*plannedClass
	seen := map[string]int{}
	for _, row := range rows {
		code := strings.TrimSpace(row.Code)
		if code == "" {
			addErr(FileClasses, row.Line, "codigo é obrigatório")
			continue
		}
		if utf8.RuneCountInString(code) > maxCodeLen || strings.Contains(code, "|") {
			addErr(FileClasses, row.Line, "codigo inválido %q: até %d caracteres, sem |", code, maxCodeLen)
			continue
		}
		if first, ok := seen[classKey(code)]; ok {
			addErr(FileClasses, row.Line, "codigo %q repete o da linha %d", code, first)
			continue
		}
		seen[classKey(code)] = row.Line
		if strings.TrimSpace(row.Name) == "" {
			addErr(FileClasses, row.Line, "nome é obrigatório")
			continue
		}
		prof := strings.TrimSpace(row.Professor)
		if prof == "" {
			addErr(FileClasses, row.Line, "professor é obrigatório")
			continue
		}
		ownerID, err := s.resolveOwner(ctx, tenant, prof, byLogin)
		if err != "" {
			addErr(FileClasses, row.Line, "%s", err)
			continue
		}
		id := ClassIDForYear(tenant, code, s.importYear())
		out = append(out, &plannedClass{row: row, id: id, ownerID: ownerID, existing: existing[id]})
	}
	return out
}

func (s *Service) resolveOwner(ctx context.Context, tenant, login string, byLogin map[string]*plannedUser) (string, string) {
	canOwn := func(r lessonplan.Role) bool { return r == lessonplan.RoleProfessor || r == lessonplan.RoleAdmin }
	key := loginKey(login)
	if p, ok := byLogin[key]; ok {
		if !canOwn(p.role) {
			return "", fmt.Sprintf("%q não é professor nem administrador em usuarios.csv", login)
		}
		return p.id, ""
	}
	u, err := s.identity.FindByLogin(ctx, login)
	if err != nil || u.TenantID != tenant {
		return "", fmt.Sprintf("professor %q não está em usuarios.csv nem cadastrado nesta escola", login)
	}
	if !canOwn(u.Role) {
		return "", fmt.Sprintf("%q está cadastrado como %s, não como professor", login, u.Role)
	}
	return u.ID, ""
}

// apply grava usuários, turmas, matrículas e convites (IM-11, IM-12). Só
// falha por erro de infraestrutura: as regras já rodaram em simulate.
func (s *Service) apply(ctx context.Context, tenant string, in ImportInput, rep *ImportReport, users []*plannedUser, classes []*plannedClass, sim *simulation) error {
	// 1. usuários novos, pendentes (US-05); existentes completam e-mail/usuário.
	for _, p := range users {
		res := UserResult{Line: p.row.Line, Role: p.role, Name: p.row.Name, Login: p.login(), Username: p.username, Outcome: OutcomeExisting}
		if p.existing == nil {
			if _, err := s.identity.CreatePendingUser(ctx, domainid.User{
				ID: p.id, Email: p.email, Username: p.username, Name: p.row.Name,
				Role: p.role, TenantID: tenant,
			}); err != nil {
				return fmt.Errorf("%s linha %d: %w", FileUsers, p.row.Line, err)
			}
			res.Outcome = OutcomeCreated
		} else if p.fillEmail || p.fillUsername {
			if err := s.fillLogin(ctx, p); err != nil {
				return fmt.Errorf("%s linha %d: %w", FileUsers, p.row.Line, err)
			}
		}
		rep.Users = append(rep.Users, res)
	}

	// 2. turmas e matrículas: grava o estado simulado.
	for _, pc := range classes {
		res := ClassResult{Line: pc.row.Line, Code: pc.row.Code, Name: pc.row.Name, ID: pc.id, Outcome: OutcomeUpdated}
		if sim.isNew[pc.id] {
			res.Outcome = OutcomeClassNew
		}
		rep.Classes = append(rep.Classes, res)
	}
	for _, id := range sim.order {
		c := sim.classes[id]
		switch {
		case sim.isNew[id]:
			if err := s.classes.InsertClass(ctx, c); err != nil {
				return fmt.Errorf("gravar turma %s: %w", c.Name, err)
			}
		case sim.changed[id]:
			if err := s.classes.UpdateClass(ctx, c); err != nil {
				return fmt.Errorf("gravar turma %s: %w", c.Name, err)
			}
		}
	}

	// 3. ClassIDs nos usuários: aluno e dono da turma (IM-11).
	owned := map[string][]string{}
	for _, pc := range classes {
		owned[pc.ownerID] = appendUnique(owned[pc.ownerID], pc.id)
	}
	for _, p := range users {
		want := append(append([]string{}, p.classIDs...), owned[p.id]...)
		if err := s.mergeClassIDs(ctx, p.id, want); err != nil {
			return fmt.Errorf("%s linha %d: %w", FileUsers, p.row.Line, err)
		}
	}
	for ownerID, ids := range owned {
		if !planned(users, ownerID) {
			if err := s.mergeClassIDs(ctx, ownerID, ids); err != nil {
				return fmt.Errorf("turmas do professor %s: %w", ownerID, err)
			}
		}
	}

	// 4. convites (IM-12). Pendente existente sem convite válido também recebe:
	// é o que torna seguro reexecutar depois de uma falha no meio.
	now := s.clock.Now()
	for i, p := range users {
		if p.existing != nil {
			if p.existing.Status.Effective() != domainid.StatusPending {
				continue
			}
			if !in.ReissuePending {
				has, err := s.invites.HasUsableInvite(ctx, p.id, now)
				if err != nil {
					return fmt.Errorf("%s linha %d: convite: %w", FileUsers, p.row.Line, err)
				}
				if has {
					continue
				}
			}
		}
		inv, err := s.identity.IssueInvite(ctx, p.id, in.InviteTTL)
		if err != nil {
			return fmt.Errorf("%s linha %d: convite: %w", FileUsers, p.row.Line, err)
		}
		rep.Users[i].InviteToken = inv.Token
		rep.Users[i].InviteExpiresAt = inv.ExpiresAt
	}
	return nil
}

func (s *Service) fillLogin(ctx context.Context, p *plannedUser) error {
	u, err := s.users.FindUserByID(ctx, p.id)
	if err != nil {
		return err
	}
	if p.fillEmail && u.Email == "" {
		u.Email = p.email
	}
	if p.fillUsername && u.Username == "" {
		u.Username = p.username
	}
	return s.users.UpdateUser(ctx, u)
}

func (s *Service) mergeClassIDs(ctx context.Context, userID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil {
		return err
	}
	merged := append([]string{}, u.ClassIDs...)
	for _, id := range ids {
		merged = appendUnique(merged, id)
	}
	if len(merged) == len(u.ClassIDs) {
		return nil
	}
	u.ClassIDs = merged
	return s.users.UpdateUser(ctx, u)
}

func fillDryRun(rep *ImportReport, users []*plannedUser, classes []*plannedClass) {
	for _, p := range users {
		out := OutcomeWouldAdd
		if p.existing != nil {
			out = OutcomeExisting
		}
		rep.Users = append(rep.Users, UserResult{Line: p.row.Line, Role: p.role, Name: p.row.Name, Login: p.login(), Username: p.username, Outcome: out})
	}
	for _, pc := range classes {
		out := "seria criada"
		if pc.existing != nil {
			out = OutcomeWouldUpd
		}
		rep.Classes = append(rep.Classes, ClassResult{Line: pc.row.Line, Code: pc.row.Code, Name: pc.row.Name, ID: pc.id, Outcome: out})
	}
}

func planned(users []*plannedUser, id string) bool {
	for _, p := range users {
		if p.id == id {
			return true
		}
	}
	return false
}

func loginKey(login string) string {
	if domainid.IsEmailLogin(login) {
		return "e:" + domainid.NormalizeEmail(login)
	}
	return "u:" + domainid.NormalizeUsername(login)
}

func loginKeys(email, username string) []string {
	var keys []string
	if email != "" {
		keys = append(keys, "e:"+email)
	}
	if username != "" {
		keys = append(keys, "u:"+username)
	}
	return keys
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// importYear é o ano letivo das turmas da importação: o atual, no fuso da
// escola (F1-18). A turma nova nasce com ele (classroom.New).
func (s *Service) importYear() int { return classroom.YearOf(s.clock.Now()) }

// newTeachers conta os professores que a importação cria.
func newTeachers(users []*plannedUser) int {
	n := 0
	for _, p := range users {
		if p.role == lessonplan.RoleProfessor && p.existing == nil {
			n++
		}
	}
	return n
}
