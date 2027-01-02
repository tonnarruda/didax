package mongo

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	CollUsers           = "users"
	CollRefreshSessions = "refresh_sessions"
	CollAccessDenylist  = "access_denylist"
	CollInvites         = "invites"
	CollSchools         = "schools"
)

// Nomes dos índices de unicidade do diretório (SPEC-015 US-01). Parciais: só
// indexam documentos em que o campo existe, então e-mail e usuário são opcionais.
const (
	idxUsersEmail    = "email_unique"
	idxUsersUsername = "username_unique"
	idxSchoolsCNPJ   = "cnpj_unique"
	// idxUsersEmailLegacy é o índice único não parcial anterior à SPEC-015.
	idxUsersEmailLegacy = "email_1"
)

// inviteRetention mantém o convite expirado por mais 30 dias antes do TTL apagar.
const inviteRetention = 30 * 24 * time.Hour

type userDoc struct {
	ID           string     `bson:"_id"`
	Email        string     `bson:"email,omitempty"`
	Username     string     `bson:"username,omitempty"`
	PasswordHash string     `bson:"password_hash,omitempty"`
	Name         string     `bson:"name"`
	Role         string     `bson:"role"`
	TenantID     string     `bson:"tenant_id"`
	ClassIDs     []string   `bson:"class_ids,omitempty"`
	Status       string     `bson:"status,omitempty"`
	CreatedAt    time.Time  `bson:"created_at"`
	LastLoginAt  *time.Time `bson:"last_login_at,omitempty"`
	Reach        string     `bson:"reach,omitempty"`
}

type inviteDoc struct {
	TokenHash string     `bson:"_id"`
	UserID    string     `bson:"user_id"`
	TenantID  string     `bson:"tenant_id"`
	CreatedAt time.Time  `bson:"created_at"`
	ExpiresAt time.Time  `bson:"expires_at"`
	UsedAt    *time.Time `bson:"used_at,omitempty"`
	RevokedAt *time.Time `bson:"revoked_at,omitempty"`
}

type addressDoc struct {
	CEP        string `bson:"cep,omitempty"`
	Street     string `bson:"street,omitempty"`
	Number     string `bson:"number,omitempty"`
	Complement string `bson:"complement,omitempty"`
	District   string `bson:"district,omitempty"`
	City       string `bson:"city,omitempty"`
	UF         string `bson:"uf,omitempty"`
}

type contactDoc struct {
	Name  string `bson:"name,omitempty"`
	Email string `bson:"email,omitempty"`
	Phone string `bson:"phone,omitempty"`
}

type schoolDoc struct {
	ID        string     `bson:"_id"`
	Slug      string     `bson:"slug,omitempty"`
	Name      string     `bson:"name"`
	LegalName string     `bson:"legal_name,omitempty"`
	CNPJ      string     `bson:"cnpj,omitempty"`
	Address   addressDoc `bson:"address,omitempty"`
	Contact   contactDoc `bson:"contact,omitempty"`
	Status    string     `bson:"status"`
	// Módulos (SPEC-022 MD-06). Sem omitempty: [] (só o Essencial) precisa
	// ficar diferente de ausente/null (escola anterior = todos ligados).
	Modules         []string  `bson:"modules"`
	ModulesVersion  int       `bson:"modules_version,omitempty"`
	TeacherLimit    int       `bson:"teacher_limit,omitempty"`
	FluencyLimit    int       `bson:"fluency_limit,omitempty"`
	FluencyTeachers []string  `bson:"fluency_teachers,omitempty"`
	LiteracyWriting bool      `bson:"literacy_writing,omitempty"`
	CreatedAt       time.Time `bson:"created_at"`
	UpdatedAt       time.Time `bson:"updated_at"`
}

type refreshDoc struct {
	TokenHash string     `bson:"_id"`
	UserID    string     `bson:"user_id"`
	FamilyID  string     `bson:"family_id"`
	ExpiresAt time.Time  `bson:"expires_at"`
	RevokedAt *time.Time `bson:"revoked_at,omitempty"`
	Rotated   bool       `bson:"rotated,omitempty"`
}

type denyDoc struct {
	JTI   string    `bson:"_id"`
	Until time.Time `bson:"until"`
	// Cutoff só existe na marca por usuário (_id "usr:<id>"): access emitido
	// antes dele está revogado.
	Cutoff *time.Time `bson:"cutoff,omitempty"`
}

func toUserDoc(u *identity.User) userDoc {
	return userDoc{
		ID: u.ID, Email: identity.NormalizeEmail(u.Email), Username: identity.NormalizeUsername(u.Username),
		PasswordHash: u.PasswordHash, Name: u.Name, Role: string(u.Role), TenantID: u.TenantID,
		ClassIDs: u.ClassIDs, Status: string(u.Status), CreatedAt: u.CreatedAt, LastLoginAt: u.LastLoginAt,
		Reach: string(u.Reach),
	}
}

func (d userDoc) toDomain() *identity.User {
	return &identity.User{
		ID: d.ID, Email: d.Email, Username: d.Username, PasswordHash: d.PasswordHash, Name: d.Name,
		Role: lessonplan.Role(d.Role), TenantID: d.TenantID, ClassIDs: d.ClassIDs,
		Status: identity.Status(d.Status), CreatedAt: d.CreatedAt.UTC(), LastLoginAt: utcPtr(d.LastLoginAt),
		Reach: identity.Reach(d.Reach),
	}
}

// ensureIdentityIndexes cria os índices do diretório e migra o índice único de
// e-mail não parcial (anterior à SPEC-015), que impediria usuários sem e-mail.
func (r *Repo) ensureIdentityIndexes(ctx context.Context) error {
	if err := r.dropLegacyEmailIndex(ctx); err != nil {
		return fmt.Errorf("mongo: migrar índice de e-mail: %w", err)
	}
	if _, err := r.users.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetName(idxUsersEmail).SetUnique(true).
				SetPartialFilterExpression(bson.M{"email": bson.M{"$type": "string"}}),
		},
		{
			Keys: bson.D{{Key: "username", Value: 1}},
			Options: options.Index().SetName(idxUsersUsername).SetUnique(true).
				SetPartialFilterExpression(bson.M{"username": bson.M{"$type": "string"}}),
		},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollUsers, err)
	}
	if _, err := r.schools.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "cnpj", Value: 1}},
		Options: options.Index().SetName(idxSchoolsCNPJ).SetUnique(true).
			SetPartialFilterExpression(bson.M{"cnpj": bson.M{"$type": "string"}}),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollSchools, err)
	}
	if _, err := r.invites.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "user_id", Value: 1}}},
		{
			Keys:    bson.D{{Key: "expires_at", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(int32(inviteRetention.Seconds())),
		},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollInvites, err)
	}
	return nil
}

func (r *Repo) dropLegacyEmailIndex(ctx context.Context) error {
	cur, err := r.users.Indexes().List(ctx)
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var spec struct {
			Name    string `bson:"name"`
			Partial bson.M `bson:"partialFilterExpression"`
		}
		if err := cur.Decode(&spec); err != nil {
			return err
		}
		if spec.Name == idxUsersEmailLegacy && spec.Partial == nil {
			_, err := r.users.Indexes().DropOne(ctx, idxUsersEmailLegacy)
			return err
		}
	}
	return cur.Err()
}

// InsertUser grava um usuário no diretório.
func (r *Repo) InsertUser(ctx context.Context, u *identity.User) error {
	_, err := r.users.InsertOne(ctx, toUserDoc(u))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("usuário já existe")
	}
	return err
}

// UpdateUser substitui o registro.
func (r *Repo) UpdateUser(ctx context.Context, u *identity.User) error {
	res, err := r.users.ReplaceOne(ctx, bson.M{"_id": u.ID}, toUserDoc(u))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("usuário já existe")
	}
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("usuário não encontrado")
	}
	return nil
}

// FindUserByEmail busca pelo e-mail normalizado.
func (r *Repo) FindUserByEmail(ctx context.Context, email string) (*identity.User, error) {
	e := identity.NormalizeEmail(email)
	if e == "" {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	var d userDoc
	err := r.users.FindOne(ctx, bson.M{"email": e}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

// FindUserByUsername busca pelo usuário normalizado.
func (r *Repo) FindUserByUsername(ctx context.Context, username string) (*identity.User, error) {
	n := identity.NormalizeUsername(username)
	if n == "" {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	var d userDoc
	err := r.users.FindOne(ctx, bson.M{"username": n}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

// ListUsersByTenant devolve os usuários da escola, ordenados por ID.
func (r *Repo) ListUsersByTenant(ctx context.Context, tenantID string) ([]*identity.User, error) {
	cur, err := r.users.Find(ctx, bson.M{"tenant_id": tenantID}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]*identity.User, 0)
	for cur.Next(ctx) {
		var d userDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// FindUserByID busca pelo ID.
func (r *Repo) FindUserByID(ctx context.Context, id string) (*identity.User, error) {
	var d userDoc
	err := r.users.FindOne(ctx, bson.M{"_id": id}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

// FindUsersByIDs busca vários usuários da escola numa consulta só. IDs que
// não existem ou são de outra escola ficam de fora. Existe para trocar
// laços de FindUserByID: com o banco longe da API, cada ida custa ~180 ms.
func (r *Repo) FindUsersByIDs(ctx context.Context, tenantID string, ids []string) ([]*identity.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	cur, err := r.users.Find(ctx, bson.M{"_id": bson.M{"$in": ids}, "tenant_id": tenantID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]*identity.User, 0, len(ids))
	for cur.Next(ctx) {
		var d userDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// CountUsers conta o diretório.
func (r *Repo) CountUsers(ctx context.Context) (int64, error) {
	return r.users.CountDocuments(ctx, bson.M{})
}

// InsertRefresh grava um refresh token (hash).
func (r *Repo) InsertRefresh(ctx context.Context, s ports.RefreshSession) error {
	_, err := r.refresh.InsertOne(ctx, refreshDoc{
		TokenHash: s.TokenHash, UserID: s.UserID, FamilyID: s.FamilyID,
		ExpiresAt: s.ExpiresAt, RevokedAt: s.RevokedAt,
	})
	return err
}

// FindRefresh busca o refresh pelo hash.
func (r *Repo) FindRefresh(ctx context.Context, tokenHash string) (*ports.RefreshSession, error) {
	var d refreshDoc
	err := r.refresh.FindOne(ctx, bson.M{"_id": tokenHash}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("sessão não encontrada")
	}
	if err != nil {
		return nil, err
	}
	return &ports.RefreshSession{
		TokenHash: d.TokenHash, UserID: d.UserID, FamilyID: d.FamilyID,
		ExpiresAt: d.ExpiresAt.UTC(), RevokedAt: d.RevokedAt, Rotated: d.Rotated,
	}, nil
}

// RevokeRefresh marca um refresh como revogado.
func (r *Repo) RevokeRefresh(ctx context.Context, tokenHash string, at time.Time) error {
	_, err := r.refresh.UpdateOne(ctx, bson.M{"_id": tokenHash}, bson.M{"$set": bson.M{"revoked_at": at, "rotated": true}})
	return err
}

// RevokeRefreshFamily revoga todos os refresh da família.
func (r *Repo) RevokeRefreshFamily(ctx context.Context, familyID string, at time.Time) error {
	_, err := r.refresh.UpdateMany(ctx, bson.M{"family_id": familyID}, bson.M{"$set": bson.M{"revoked_at": at, "rotated": false}})
	return err
}

// RevokeUserRefresh revoga todos os refresh do usuário e tira a tolerância de
// rotação dos já rotacionados (M9). $min preserva a data de quem já estava
// revogado e grava at em quem não estava.
func (r *Repo) RevokeUserRefresh(ctx context.Context, userID string, at time.Time) error {
	_, err := r.refresh.UpdateMany(ctx,
		bson.M{"user_id": userID},
		bson.M{"$min": bson.M{"revoked_at": at}, "$set": bson.M{"rotated": false}})
	return err
}

// RevokeAccess coloca o jti na denylist.
func (r *Repo) RevokeAccess(ctx context.Context, jti string, until time.Time) error {
	_, err := r.accessDeny.UpdateOne(ctx, bson.M{"_id": jti}, bson.M{"$set": bson.M{"until": until}}, options.Update().SetUpsert(true))
	return err
}

func userDenyKey(userID string) string { return "usr:" + userID }

// RevokeUserAccess grava o corte do usuário; o TTL de "until" limpa sozinho.
func (r *Repo) RevokeUserAccess(ctx context.Context, userID string, cutoff, until time.Time) error {
	_, err := r.accessDeny.UpdateOne(ctx, bson.M{"_id": userDenyKey(userID)},
		bson.M{"$set": bson.M{"until": until, "cutoff": cutoff}}, options.Update().SetUpsert(true))
	return err
}

// AccessRevokedFor: jti na denylist ou token anterior ao corte do usuário.
func (r *Repo) AccessRevokedFor(ctx context.Context, jti, userID string, issuedAt time.Time) (bool, error) {
	cur, err := r.accessDeny.Find(ctx, bson.M{"_id": bson.M{"$in": []string{jti, userDenyKey(userID)}}})
	if err != nil {
		return false, err
	}
	var docs []denyDoc
	if err := cur.All(ctx, &docs); err != nil {
		return false, err
	}
	for _, d := range docs {
		if d.JTI == jti || (d.Cutoff != nil && issuedAt.Before(d.Cutoff.Truncate(time.Second))) {
			return true, nil
		}
	}
	return false, nil
}

// AccessRevoked consulta a denylist.
func (r *Repo) AccessRevoked(ctx context.Context, jti string) (bool, error) {
	err := r.accessDeny.FindOne(ctx, bson.M{"_id": jti}).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// ------------------------------------------------------------------ convites --

// InsertInvite grava um convite (só o hash).
func (r *Repo) InsertInvite(ctx context.Context, inv identity.Invite) error {
	_, err := r.invites.InsertOne(ctx, inviteDoc{
		TokenHash: inv.TokenHash, UserID: inv.UserID, TenantID: inv.TenantID,
		CreatedAt: inv.CreatedAt, ExpiresAt: inv.ExpiresAt, UsedAt: inv.UsedAt, RevokedAt: inv.RevokedAt,
	})
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("convite já existe")
	}
	return err
}

// FindInvite busca o convite pelo hash.
func (r *Repo) FindInvite(ctx context.Context, tokenHash string) (*identity.Invite, error) {
	var d inviteDoc
	err := r.invites.FindOne(ctx, bson.M{"_id": tokenHash}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("convite não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return &identity.Invite{
		TokenHash: d.TokenHash, UserID: d.UserID, TenantID: d.TenantID,
		CreatedAt: d.CreatedAt.UTC(), ExpiresAt: d.ExpiresAt.UTC(), UsedAt: d.UsedAt, RevokedAt: d.RevokedAt,
	}, nil
}

// ConsumeInvite marca como usado num único UpdateOne condicional (IV-03).
func (r *Repo) ConsumeInvite(ctx context.Context, tokenHash string, at time.Time) error {
	res, err := r.invites.UpdateOne(ctx, bson.M{
		"_id":        tokenHash,
		"used_at":    nil,
		"revoked_at": nil,
		"expires_at": bson.M{"$gt": at},
	}, bson.M{"$set": bson.M{"used_at": at}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("convite não encontrado")
	}
	return nil
}

// RevokeUserInvites revoga os convites não usados do usuário.
func (r *Repo) RevokeUserInvites(ctx context.Context, userID string, at time.Time) error {
	_, err := r.invites.UpdateMany(ctx, bson.M{
		"user_id": userID, "used_at": nil, "revoked_at": nil,
	}, bson.M{"$set": bson.M{"revoked_at": at}})
	return err
}

// ------------------------------------------------------------------- escolas --

func toSchoolDoc(s *school.School) schoolDoc {
	a := s.Address
	return schoolDoc{
		ID: s.ID, Slug: s.Slug, Name: s.Name, LegalName: s.LegalName, CNPJ: s.CNPJ,
		Address: addressDoc{CEP: a.CEP, Street: a.Street, Number: a.Number, Complement: a.Complement, District: a.District, City: a.City, UF: a.UF},
		Contact: contactDoc{Name: s.Contact.Name, Email: s.Contact.Email, Phone: s.Contact.Phone},
		Status:  string(s.Status),
		Modules: modulesToDoc(s.Modules), ModulesVersion: s.ModulesVersion, TeacherLimit: s.TeacherLimit,
		FluencyLimit: s.FluencyLimit, FluencyTeachers: s.FluencyTeachers, LiteracyWriting: s.LiteracyWriting,
		CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
}

// modulesToDoc preserva nil (grava null) e [] (grava []).
func modulesToDoc(mods []school.Module) []string {
	if mods == nil {
		return nil
	}
	out := make([]string, len(mods))
	for i, m := range mods {
		out[i] = string(m)
	}
	return out
}

// listToDoc e listFromDoc gravam uma lista de recursos de plano, proposta ou
// contrato (DIDAX-COM-004): sempre no formato novo, vazia vira ausente.
func listToDoc(mods []school.Module) []string {
	if len(mods) == 0 {
		return nil
	}
	return modulesToDoc(mods)
}

func listFromDoc(mods []string) []school.Module {
	if len(mods) == 0 {
		return nil
	}
	return school.FromNames(mods)
}

// modulesFromDoc: campo ausente ou null volta nil; [] volta vazio, não nil.
func modulesFromDoc(mods []string) []school.Module {
	// Nome da divisão antiga (engajamento, familia, vida_escolar) é lido como
	// o Gestão; MigrateLegacyModules regrava o documento na subida.
	return school.ModulesFromStored(mods)
}

func (d schoolDoc) toDomain() *school.School {
	a := d.Address
	return &school.School{
		ID: d.ID, Slug: d.Slug, Name: d.Name, LegalName: d.LegalName, CNPJ: d.CNPJ,
		Address: school.Address{CEP: a.CEP, Street: a.Street, Number: a.Number, Complement: a.Complement, District: a.District, City: a.City, UF: a.UF},
		Contact: school.Contact{Name: d.Contact.Name, Email: d.Contact.Email, Phone: d.Contact.Phone},
		Status:  school.Status(d.Status),
		Modules: modulesFromDoc(d.Modules), ModulesVersion: d.ModulesVersion, TeacherLimit: d.TeacherLimit,
		FluencyLimit: d.FluencyLimit, FluencyTeachers: d.FluencyTeachers, LiteracyWriting: d.LiteracyWriting,
		CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC(),
	}
}

// FindSchoolByCNPJ busca pelo CNPJ.
func (r *Repo) FindSchoolByCNPJ(ctx context.Context, cnpj string) (*school.School, error) {
	if cnpj == "" {
		return nil, lessonplan.NotFound("escola não encontrada")
	}
	var d schoolDoc
	err := r.schools.FindOne(ctx, bson.M{"cnpj": cnpj}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("escola não encontrada")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

// InsertSchool grava uma escola nova.
func (r *Repo) InsertSchool(ctx context.Context, s *school.School) error {
	_, err := r.schools.InsertOne(ctx, toSchoolDoc(s))
	if mongo.IsDuplicateKeyError(err) {
		if s.CNPJ != "" && strings.Contains(err.Error(), idxSchoolsCNPJ) {
			return lessonplan.Conflict("já existe uma escola com este CNPJ")
		}
		return lessonplan.Conflict("escola já existe")
	}
	return err
}

// UpdateSchool substitui a escola.
func (r *Repo) UpdateSchool(ctx context.Context, s *school.School) error {
	res, err := r.schools.ReplaceOne(ctx, bson.M{"_id": s.ID}, toSchoolDoc(s))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("já existe uma escola com este CNPJ")
	}
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("escola não encontrada")
	}
	return nil
}

// FindSchool busca a escola pelo ID.
func (r *Repo) FindSchool(ctx context.Context, id string) (*school.School, error) {
	var d schoolDoc
	err := r.schools.FindOne(ctx, bson.M{"_id": id}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("escola não encontrada")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

// ListSchools devolve as escolas ordenadas por ID.
func (r *Repo) ListSchools(ctx context.Context) ([]*school.School, error) {
	cur, err := r.schools.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]*school.School, 0)
	for cur.Next(ctx) {
		var d schoolDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// BackfillSchoolModules grava mods nas escolas sem a lista (campo ausente ou
// null), MD-04. Idempotente: depois da primeira execução o filtro não acha
// mais nada.
func (r *Repo) BackfillSchoolModules(ctx context.Context, mods []school.Module) ([]string, error) {
	filter := bson.M{"modules": nil} // casa ausente e null; [] fica de fora
	cur, err := r.schools.Find(ctx, filter, options.Find().SetProjection(bson.M{"_id": 1}).SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var rows []struct {
		ID string `bson:"_id"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	val := modulesToDoc(mods)
	if val == nil {
		val = []string{}
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		// Uma escola por vez, com o filtro repetido: se o backoffice gravar a
		// lista no meio do caminho, a escolha dele vale.
		res, err := r.schools.UpdateOne(ctx, bson.M{"_id": row.ID, "modules": nil}, bson.M{"$set": bson.M{"modules": val}})
		if err != nil {
			return out, err
		}
		if res.ModifiedCount > 0 {
			out = append(out, row.ID)
		}
	}
	return out, nil
}

// MigrateLegacySchoolModules regrava no formato de recursos
// (DIDAX-COM-004) as escolas que ainda guardam o formato antigo: lista vazia
// (só o Core) ou nomes de módulo (gestao, fluencia, engajamento, familia,
// vida_escolar), e troca os recursos que mudaram de nome (diagnostico e
// intervencoes viraram o radar). Idempotente: depois da primeira execução o filtro não acha
// mais nada. Não mexe na versão: a aba aberta no backoffice continua
// salvando (os nomes antigos são aceitos).
func (r *Repo) MigrateLegacySchoolModules(ctx context.Context) ([]ports.LegacyModulesChange, error) {
	renamed := school.RenamedModules()
	legacy := bson.A{"gestao", "fluencia", "engajamento", "familia", "vida_escolar"}
	for _, m := range renamed {
		legacy = append(legacy, m)
	}
	filter := bson.M{"$or": bson.A{bson.M{"modules": bson.M{"$in": legacy}}, bson.M{"modules": bson.M{"$size": 0}}}}
	cur, err := r.schools.Find(ctx, filter,
		options.Find().SetProjection(bson.M{"_id": 1, "modules": 1}).SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var rows []struct {
		ID      string   `bson:"_id"`
		Modules []string `bson:"modules"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	out := make([]ports.LegacyModulesChange, 0, len(rows))
	for _, row := range rows {
		hasRenamed := slices.ContainsFunc(row.Modules, func(m string) bool { return slices.Contains(renamed, m) })
		if !hasRenamed && !school.IsLegacyModules(row.Modules) {
			continue // já mistura nomes novos: a leitura resolve
		}
		after := school.ModulesFromStored(row.Modules)
		val := modulesToDoc(after)
		// O filtro repete a lista lida: se o backoffice gravar no meio do
		// caminho, a escolha dele vale.
		res, err := r.schools.UpdateOne(ctx, bson.M{"_id": row.ID, "modules": row.Modules}, bson.M{"$set": bson.M{"modules": val}})
		if err != nil {
			return out, err
		}
		if res.ModifiedCount > 0 {
			out = append(out, ports.LegacyModulesChange{SchoolID: row.ID, Before: row.Modules, After: after})
		}
	}
	return out, nil
}

// SetSchoolModules troca os módulos só se a versão ainda for fromVersion
// (MD-40): o filtro com a versão torna a troca atômica.
func (r *Repo) SetSchoolModules(ctx context.Context, schoolID string, mods []school.Module, fromVersion int, at time.Time) error {
	val := modulesToDoc(mods)
	if val == nil {
		val = []string{}
	}
	version := any(fromVersion)
	if fromVersion == 0 {
		version = bson.M{"$in": bson.A{0, nil}} // documento sem o campo
	}
	res, err := r.schools.UpdateOne(ctx, bson.M{"_id": schoolID, "modules_version": version},
		bson.M{"$set": bson.M{"modules": val, "modules_version": fromVersion + 1, "updated_at": at}})
	if err != nil {
		return err
	}
	if res.MatchedCount > 0 {
		return nil
	}
	current, err := r.FindSchool(ctx, schoolID)
	if err != nil {
		return err
	}
	return modulesVersionConflict(fromVersion, current.ModulesVersion)
}

func modulesVersionConflict(expected, current int) error {
	return &lessonplan.Error{Code: lessonplan.CodeVersionConflict, Message: fmt.Sprintf(
		"os módulos da escola foram alterados por outra pessoa (versão %d, atual %d); recarregue a página", expected, current)}
}

// ModuleContentCounts conta o conteúdo de módulo da escola (MD-42).
func (r *Repo) ModuleContentCounts(ctx context.Context, tenantID string) (ports.ModuleContentCounts, error) {
	var out ports.ModuleContentCounts
	count := func(coll *mongo.Collection, filter bson.M, dst *int) error {
		filter["tenant_id"] = tenantID
		n, err := coll.CountDocuments(ctx, filter)
		*dst = int(n)
		return err
	}
	db := r.schools.Database()
	steps := []struct {
		coll   string
		filter bson.M
		dst    *int
	}{
		{CollMaterials, bson.M{}, &out.Materials},
		{CollQuizzes, bson.M{"trashed": bson.M{"$ne": true}}, &out.Quizzes},
		{CollLiveSessions, bson.M{"active": true}, &out.OpenLiveSessions},
		{CollGuardianLinks, bson.M{"status": "active"}, &out.GuardianLinks},
		{CollLiteracyActivities, bson.M{}, &out.LiteracyActivities},
	}
	for _, st := range steps {
		if err := count(db.Collection(st.coll), st.filter, st.dst); err != nil {
			return out, fmt.Errorf("mongo: contar %s: %w", st.coll, err)
		}
	}
	return out, nil
}

// ActivateWithPassword grava senha e status num UpdateOne condicional: não
// sobrescreve outros campos e recusa usuário desativado (IV-07).
func (r *Repo) ActivateWithPassword(ctx context.Context, userID, passwordHash string) error {
	res, err := r.users.UpdateOne(ctx,
		bson.M{"_id": userID, "status": bson.M{"$ne": string(identity.StatusDisabled)}},
		bson.M{"$set": bson.M{"password_hash": passwordHash, "status": string(identity.StatusActive)}},
	)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("usuário não encontrado")
	}
	return nil
}

// HasUsableInvite indica se o usuário tem convite utilizável em at.
func (r *Repo) HasUsableInvite(ctx context.Context, userID string, at time.Time) (bool, error) {
	n, err := r.invites.CountDocuments(ctx, bson.M{
		"user_id": userID, "used_at": nil, "revoked_at": nil, "expires_at": bson.M{"$gt": at},
	}, options.Count().SetLimit(1))
	return n > 0, err
}

// TouchLastLogin grava o último acesso com $set: não sobrescreve o resto do cadastro.
func (r *Repo) TouchLastLogin(ctx context.Context, userID string, at time.Time) error {
	res, err := r.users.UpdateOne(ctx, bson.M{"_id": userID}, bson.M{"$set": bson.M{"last_login_at": at}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("usuário não encontrado")
	}
	return nil
}

// ListUsableInvitesExpiring lista convites utilizáveis que vencem em [from, to).
func (r *Repo) ListUsableInvitesExpiring(ctx context.Context, from, to time.Time) ([]identity.Invite, error) {
	cur, err := r.invites.Find(ctx, bson.M{
		"used_at": nil, "revoked_at": nil,
		"expires_at": bson.M{"$gt": from, "$lt": to},
	}, options.Find().SetSort(bson.D{{Key: "expires_at", Value: 1}}).SetLimit(500))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]identity.Invite, 0)
	for cur.Next(ctx) {
		var d inviteDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, identity.Invite{
			TokenHash: d.TokenHash, UserID: d.UserID, TenantID: d.TenantID,
			CreatedAt: d.CreatedAt.UTC(), ExpiresAt: d.ExpiresAt.UTC(),
		})
	}
	return out, cur.Err()
}

// ListUsersWithoutUsername lista quem ainda não tem usuário (cadastros
// anteriores ao usuário obrigatório), para o backfill na subida.
func (r *Repo) ListUsersWithoutUsername(ctx context.Context) ([]*identity.User, error) {
	cur, err := r.users.Find(ctx, bson.M{"username": bson.M{"$in": bson.A{nil, ""}}},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]*identity.User, 0)
	for cur.Next(ctx) {
		var d userDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// SetUsernameIfMissing grava o usuário com $set só se o cadastro ainda não
// tiver um: não sobrescreve o resto nem um usuário gravado no meio-tempo.
// Usuário já em uso por outra pessoa devolve Conflict.
func (r *Repo) SetUsernameIfMissing(ctx context.Context, userID, username string) error {
	_, err := r.users.UpdateOne(ctx,
		bson.M{"_id": userID, "username": bson.M{"$in": bson.A{nil, ""}}},
		bson.M{"$set": bson.M{"username": identity.NormalizeUsername(username)}})
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("usuário já existe")
	}
	return err
}
