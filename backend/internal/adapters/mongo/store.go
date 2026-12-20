// Package mongo persiste a fundação no banco didax_v2, com tenant e índices nomeados.
package mongo

import (
	"context"
	"errors"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	collSchools   = "schools"
	collUsers     = "users"
	collOperators = "operators"
	collSessions  = "sessions"
	collInvites   = "invites"
)

// ErrNotFound é o registro inexistente.
var ErrNotFound = errors.New("não encontrado")

// Store é o repositório Mongo da fundação.
type Store struct {
	client       *mongo.Client
	db           *mongo.Database
	schools      *mongo.Collection
	users        *mongo.Collection
	operators    *mongo.Collection
	sessions     *mongo.Collection
	invites      *mongo.Collection
	classes      *mongo.Collection
	students     *mongo.Collection
	enrollments  *mongo.Collection
	terms        *mongo.Collection
	attendance   *mongo.Collection
	closures     *mongo.Collection
	observations *mongo.Collection
	coordScopes  *mongo.Collection
	notices      *mongo.Collection
	searchDocs   *mongo.Collection
	plans        *mongo.Collection
	planVersions *mongo.Collection
	lessons      *mongo.Collection
	questions    *mongo.Collection
	assessments  *mongo.Collection
	attempts     *mongo.Collection
	sheets       *mongo.Collection
	corrections  *mongo.Collection
	scanBatches  *mongo.Collection
	scanPages    *mongo.Collection
	materials    *mongo.Collection
	events       *mongo.Collection
	history      *mongo.Collection
	interventions *mongo.Collection
}

type schoolDoc struct {
	ID               string          `bson:"_id"`
	Slug             string          `bson:"slug"`
	Name             string          `bson:"name"`
	Status           school.Status   `bson:"status"`
	Modules          []school.Module `bson:"modules"`
	LiteracyWriting   bool            `bson:"literacy_writing,omitempty"`
	LiteracyTeachers  []string        `bson:"literacy_teachers,omitempty"`
	CreditQuota       int             `bson:"credit_quota,omitempty"`
	CreditUsed        int             `bson:"credit_used,omitempty"`
	CreditMode        string          `bson:"credit_mode,omitempty"`
	CreditCaps        map[string]int  `bson:"credit_caps,omitempty"`
	CreditTeacherUsed map[string]int  `bson:"credit_teacher_used,omitempty"`
}

type userDoc struct {
	ID           string          `bson:"_id"`
	TenantID     string          `bson:"tenant_id"`
	Email        string          `bson:"email,omitempty"`
	Username     string          `bson:"username,omitempty"`
	Name         string          `bson:"name"`
	Role         identity.Role   `bson:"role"`
	PasswordHash string          `bson:"password_hash"`
	Status       identity.Status `bson:"status"`
}

type inviteDoc struct {
	ID        string     `bson:"_id"`
	TokenHash string     `bson:"token_hash"`
	UserID    string     `bson:"user_id"`
	TenantID  string     `bson:"tenant_id"`
	CreatedAt time.Time  `bson:"created_at"`
	ExpiresAt time.Time  `bson:"expires_at"`
	UsedAt    *time.Time `bson:"used_at,omitempty"`
	RevokedAt *time.Time `bson:"revoked_at,omitempty"`
}

type operatorDoc struct {
	ID           string          `bson:"_id"`
	Email        string          `bson:"email"`
	Name         string          `bson:"name"`
	PasswordHash string          `bson:"password_hash"`
	Status       identity.Status `bson:"status"`
}

type sessionDoc struct {
	Token      string        `bson:"_id"`
	Kind       auth.Kind     `bson:"kind"`
	HostKey    string        `bson:"host_key"`
	TenantID   string        `bson:"tenant_id,omitempty"`
	UserID     string        `bson:"user_id,omitempty"`
	OperatorID string        `bson:"operator_id,omitempty"`
	Role       identity.Role `bson:"role,omitempty"`
	Name       string        `bson:"name"`
	Email      string        `bson:"email"`
	ExpiresAt  time.Time     `bson:"expires_at"`
}

// Connect abre o banco e garante os índices.
func Connect(ctx context.Context, uri, dbName string) (*Store, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	db := client.Database(dbName)
	s := &Store{
		client:    client,
		db:        db,
		schools:   db.Collection(collSchools),
		users:     db.Collection(collUsers),
		operators: db.Collection(collOperators),
		sessions:  db.Collection(collSessions),
		invites:   db.Collection(collInvites),
	}
	_, _ = s.users.Indexes().DropOne(ctx, "users_tenant_email_unique")
	if err := s.EnsureIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsureCampusIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsureDeskIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsurePlanIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsureQuestionIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsureAssessmentIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsureCorrectionIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsureMaterialIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsurePhase9Indexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsurePhase10Indexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsurePhase11Indexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsurePhase12Indexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := s.EnsurePhase14Indexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	return s, nil
}

// Close encerra o cliente.
func (s *Store) Close(ctx context.Context) error {
	if s.client == nil {
		return nil
	}
	return s.client.Disconnect(ctx)
}

// Drop apaga as coleções da fundação. Usado só em teste.
func (s *Store) Drop(ctx context.Context) error {
	for _, coll := range []*mongo.Collection{s.schools, s.users, s.operators, s.sessions, s.invites} {
		if err := coll.Drop(ctx); err != nil {
			return err
		}
	}
	if err := s.DropCampus(ctx); err != nil {
		return err
	}
	if err := s.DropDesk(ctx); err != nil {
		return err
	}
	if err := s.DropPlans(ctx); err != nil {
		return err
	}
	return s.DropQuestions(ctx)
}

// EnsureIndexes cria os índices de slug, tenant, e-mail e sessão.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	models := []struct {
		coll  *mongo.Collection
		model mongo.IndexModel
	}{
		{s.schools, mongo.IndexModel{
			Keys:    bson.D{{Key: "slug", Value: 1}},
			Options: options.Index().SetName("schools_slug_unique").SetUnique(true),
		}},
		{s.schools, mongo.IndexModel{
			Keys:    bson.D{{Key: "status", Value: 1}, {Key: "name", Value: 1}},
			Options: options.Index().SetName("schools_status_name"),
		}},
		{s.users, mongo.IndexModel{
			Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "email", Value: 1}},
			Options: options.Index().SetName("users_tenant_email_unique").SetUnique(true).
				SetPartialFilterExpression(bson.M{"email": bson.M{"$gt": ""}}),
		}},
		{s.users, mongo.IndexModel{
			Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "username", Value: 1}},
			Options: options.Index().SetName("users_tenant_username_unique").SetUnique(true).
				SetPartialFilterExpression(bson.M{"username": bson.M{"$gt": ""}}),
		}},
		{s.users, mongo.IndexModel{
			Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "role", Value: 1}},
			Options: options.Index().SetName("users_tenant_role"),
		}},
		{s.operators, mongo.IndexModel{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetName("operators_email_unique").SetUnique(true),
		}},
		{s.sessions, mongo.IndexModel{
			Keys:    bson.D{{Key: "expires_at", Value: 1}},
			Options: options.Index().SetName("sessions_expires_ttl").SetExpireAfterSeconds(0),
		}},
		{s.sessions, mongo.IndexModel{
			Keys:    bson.D{{Key: "host_key", Value: 1}, {Key: "expires_at", Value: 1}},
			Options: options.Index().SetName("sessions_host_expires"),
		}},
		{s.invites, mongo.IndexModel{
			Keys:    bson.D{{Key: "token_hash", Value: 1}},
			Options: options.Index().SetName("invites_token_hash_unique").SetUnique(true),
		}},
		{s.invites, mongo.IndexModel{
			Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "expires_at", Value: 1}},
			Options: options.Index().SetName("invites_user_expires"),
		}},
	}
	for _, item := range models {
		if _, err := item.coll.Indexes().CreateOne(ctx, item.model); err != nil {
			return err
		}
	}
	return nil
}

// IndexNames lista os índices de uma coleção.
func (s *Store) IndexNames(ctx context.Context, coll string) ([]string, error) {
	cur, err := s.db.Collection(coll).Indexes().List(ctx)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []string
	for cur.Next(ctx) {
		var doc bson.M
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		if name, ok := doc["name"].(string); ok {
			out = append(out, name)
		}
	}
	return out, cur.Err()
}

// InsertSchool grava a escola. Slug repetido falha.
func (s *Store) InsertSchool(ctx context.Context, value school.School) error {
	if !sys.ValidID(value.ID) {
		return errors.New("id da escola deve ser UUID")
	}
	value.Slug = school.NormalizeSlug(value.Slug)
	_, err := s.schools.InsertOne(ctx, schoolDoc{
		ID: value.ID, Slug: value.Slug, Name: value.Name, Status: value.Status, Modules: value.Modules,
		LiteracyWriting: value.LiteracyWriting, LiteracyTeachers: value.LiteracyTeachers,
		CreditQuota: value.CreditQuota, CreditUsed: value.CreditUsed, CreditMode: value.CreditMode,
		CreditCaps: value.CreditCaps, CreditTeacherUsed: value.CreditTeacherUsed,
	})
	return err
}

// FindSchoolBySlug busca a escola pelo slug indexado.
func (s *Store) FindSchoolBySlug(ctx context.Context, slug string) (school.School, error) {
	var doc schoolDoc
	err := s.schools.FindOne(ctx, bson.M{"slug": school.NormalizeSlug(slug)}).Decode(&doc)
	return schoolFrom(doc), mapNotFound(err)
}

// FindSchoolByID busca a escola pelo id.
func (s *Store) FindSchoolByID(ctx context.Context, id string) (school.School, error) {
	var doc schoolDoc
	err := s.schools.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	return schoolFrom(doc), mapNotFound(err)
}

// UpdateSchool substitui a escola.
func (s *Store) UpdateSchool(ctx context.Context, value school.School) error {
	value.Slug = school.NormalizeSlug(value.Slug)
	res, err := s.schools.ReplaceOne(ctx, bson.M{"_id": value.ID}, schoolDoc{
		ID: value.ID, Slug: value.Slug, Name: value.Name, Status: value.Status, Modules: value.Modules,
		LiteracyWriting: value.LiteracyWriting, LiteracyTeachers: value.LiteracyTeachers,
		CreditQuota: value.CreditQuota, CreditUsed: value.CreditUsed, CreditMode: value.CreditMode,
		CreditCaps: value.CreditCaps, CreditTeacherUsed: value.CreditTeacherUsed,
	})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// ListSchools lista as escolas em ordem de nome, só com os campos do seletor.
func (s *Store) ListSchools(ctx context.Context) ([]school.School, error) {
	cur, err := s.schools.Find(ctx, bson.M{}, options.Find().
		SetProjection(bson.M{"slug": 1, "name": 1, "status": 1, "modules": 1}).
		SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []schoolDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]school.School, 0, len(docs))
	for _, doc := range docs {
		out = append(out, schoolFrom(doc))
	}
	return out, nil
}

// InsertUser grava o usuário da escola. E-mail repetido no mesmo tenant falha.
func (s *Store) InsertUser(ctx context.Context, value identity.User) error {
	if !sys.ValidID(value.ID) || !sys.ValidID(value.TenantID) {
		return errors.New("id do usuário deve ser UUID")
	}
	value.Email = identity.NormalizeEmail(value.Email)
	value.Username = identity.NormalizeUsername(value.Username)
	_, err := s.users.InsertOne(ctx, userDoc{
		ID: value.ID, TenantID: value.TenantID, Email: value.Email, Username: value.Username, Name: value.Name,
		Role: value.Role, PasswordHash: value.PasswordHash, Status: value.Status,
	})
	return err
}

// UpdateUser substitui o usuário da escola.
func (s *Store) UpdateUser(ctx context.Context, value identity.User) error {
	value.Email = identity.NormalizeEmail(value.Email)
	value.Username = identity.NormalizeUsername(value.Username)
	res, err := s.users.ReplaceOne(ctx, bson.M{"_id": value.ID}, userDoc{
		ID: value.ID, TenantID: value.TenantID, Email: value.Email, Username: value.Username, Name: value.Name,
		Role: value.Role, PasswordHash: value.PasswordHash, Status: value.Status,
	})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindUserByID busca o usuário pelo id.
func (s *Store) FindUserByID(ctx context.Context, id string) (identity.User, error) {
	var doc userDoc
	err := s.users.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	return userFrom(doc), mapNotFound(err)
}

// FindUserInTenant busca o usuário só dentro da escola.
func (s *Store) FindUserInTenant(ctx context.Context, tenantID, id string) (identity.User, error) {
	var doc userDoc
	err := s.users.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&doc)
	return userFrom(doc), mapNotFound(err)
}

// FindUserByTenantEmail busca o usuário da escola pelo e-mail indexado.
func (s *Store) FindUserByTenantEmail(ctx context.Context, tenantID, email string) (identity.User, error) {
	var doc userDoc
	err := s.users.FindOne(ctx, bson.M{"tenant_id": tenantID, "email": identity.NormalizeEmail(email)}).Decode(&doc)
	return userFrom(doc), mapNotFound(err)
}

// FindUserByTenantLogin busca por e-mail ou usuário dentro da escola.
func (s *Store) FindUserByTenantLogin(ctx context.Context, tenantID, login string) (identity.User, error) {
	filter := bson.M{"tenant_id": tenantID}
	if identity.IsEmailLogin(login) {
		filter["email"] = identity.NormalizeEmail(login)
	} else {
		filter["username"] = identity.NormalizeUsername(login)
	}
	var doc userDoc
	err := s.users.FindOne(ctx, filter).Decode(&doc)
	return userFrom(doc), mapNotFound(err)
}

// InsertOperator grava o operador. E-mail repetido falha.
func (s *Store) InsertOperator(ctx context.Context, value identity.Operator) error {
	if !sys.ValidID(value.ID) {
		return errors.New("id do operador deve ser UUID")
	}
	value.Email = identity.NormalizeEmail(value.Email)
	_, err := s.operators.InsertOne(ctx, operatorDoc{
		ID: value.ID, Email: value.Email, Name: value.Name, PasswordHash: value.PasswordHash, Status: value.Status,
	})
	return err
}

// FindOperatorByID busca o operador pelo id.
func (s *Store) FindOperatorByID(ctx context.Context, id string) (identity.Operator, error) {
	var doc operatorDoc
	err := s.operators.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	return operatorFrom(doc), mapNotFound(err)
}

// FindOperatorByEmail busca o operador pelo e-mail indexado.
func (s *Store) FindOperatorByEmail(ctx context.Context, email string) (identity.Operator, error) {
	var doc operatorDoc
	err := s.operators.FindOne(ctx, bson.M{"email": identity.NormalizeEmail(email)}).Decode(&doc)
	return operatorFrom(doc), mapNotFound(err)
}

// InsertSession grava a sessão.
func (s *Store) InsertSession(ctx context.Context, value auth.Session) error {
	_, err := s.sessions.InsertOne(ctx, sessionFrom(value))
	return err
}

// FindSession busca a sessão pelo token.
func (s *Store) FindSession(ctx context.Context, token string) (auth.Session, error) {
	var doc sessionDoc
	err := s.sessions.FindOne(ctx, bson.M{"_id": token}).Decode(&doc)
	return sessionTo(doc), mapNotFound(err)
}

// UpdateSession substitui a sessão.
func (s *Store) UpdateSession(ctx context.Context, value auth.Session) error {
	res, err := s.sessions.ReplaceOne(ctx, bson.M{"_id": value.Token}, sessionFrom(value))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteSession encerra a sessão.
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.sessions.DeleteOne(ctx, bson.M{"_id": token})
	return err
}

// DeleteSessionsByUser encerra as sessões da pessoa.
func (s *Store) DeleteSessionsByUser(ctx context.Context, userID string) error {
	_, err := s.sessions.DeleteMany(ctx, bson.M{"user_id": userID})
	return err
}

// InsertInvite grava o convite pelo hash do token.
func (s *Store) InsertInvite(ctx context.Context, value identity.Invite) error {
	_, err := s.invites.InsertOne(ctx, inviteFrom(value))
	return err
}

// FindInviteByHash busca o convite pelo hash.
func (s *Store) FindInviteByHash(ctx context.Context, tokenHash string) (identity.Invite, error) {
	var doc inviteDoc
	err := s.invites.FindOne(ctx, bson.M{"token_hash": tokenHash}).Decode(&doc)
	return inviteTo(doc), mapNotFound(err)
}

// UpdateInvite substitui o convite.
func (s *Store) UpdateInvite(ctx context.Context, value identity.Invite) error {
	res, err := s.invites.ReplaceOne(ctx, bson.M{"token_hash": value.TokenHash}, inviteFrom(value))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// RevokeUserInvites invalida convites ainda abertos da pessoa.
func (s *Store) RevokeUserInvites(ctx context.Context, userID string, at time.Time) error {
	_, err := s.invites.UpdateMany(ctx, bson.M{
		"user_id": userID, "used_at": bson.M{"$exists": false}, "revoked_at": bson.M{"$exists": false},
	}, bson.M{"$set": bson.M{"revoked_at": at}})
	return err
}

// CountSchools diz se o seed ainda precisa rodar.
func (s *Store) CountSchools(ctx context.Context) (int64, error) {
	return s.schools.CountDocuments(ctx, bson.M{})
}

func schoolFrom(doc schoolDoc) school.School {
	return school.School{ID: doc.ID, Slug: doc.Slug, Name: doc.Name, Status: doc.Status, Modules: doc.Modules, LiteracyWriting: doc.LiteracyWriting, LiteracyTeachers: doc.LiteracyTeachers, CreditQuota: doc.CreditQuota, CreditUsed: doc.CreditUsed, CreditMode: doc.CreditMode, CreditCaps: doc.CreditCaps, CreditTeacherUsed: doc.CreditTeacherUsed}
}

func userFrom(doc userDoc) identity.User {
	return identity.User{ID: doc.ID, TenantID: doc.TenantID, Email: doc.Email, Username: doc.Username, Name: doc.Name, Role: doc.Role, PasswordHash: doc.PasswordHash, Status: doc.Status}
}

func inviteFrom(value identity.Invite) inviteDoc {
	return inviteDoc{
		ID: value.TokenHash, TokenHash: value.TokenHash, UserID: value.UserID, TenantID: value.TenantID,
		CreatedAt: value.CreatedAt, ExpiresAt: value.ExpiresAt, UsedAt: value.UsedAt, RevokedAt: value.RevokedAt,
	}
}

func inviteTo(doc inviteDoc) identity.Invite {
	hash := doc.TokenHash
	if hash == "" {
		hash = doc.ID
	}
	return identity.Invite{
		TokenHash: hash, UserID: doc.UserID, TenantID: doc.TenantID,
		CreatedAt: doc.CreatedAt, ExpiresAt: doc.ExpiresAt, UsedAt: doc.UsedAt, RevokedAt: doc.RevokedAt,
	}
}

func operatorFrom(doc operatorDoc) identity.Operator {
	return identity.Operator{ID: doc.ID, Email: doc.Email, Name: doc.Name, PasswordHash: doc.PasswordHash, Status: doc.Status}
}

func sessionFrom(value auth.Session) sessionDoc {
	return sessionDoc{
		Token: value.Token, Kind: value.Kind, HostKey: value.HostKey, TenantID: value.TenantID,
		UserID: value.UserID, OperatorID: value.OperatorID, Role: value.Role, Name: value.Name,
		Email: value.Email, ExpiresAt: value.ExpiresAt,
	}
}

func sessionTo(doc sessionDoc) auth.Session {
	return auth.Session{
		Token: doc.Token, Kind: doc.Kind, HostKey: doc.HostKey, TenantID: doc.TenantID,
		UserID: doc.UserID, OperatorID: doc.OperatorID, Role: doc.Role, Name: doc.Name,
		Email: doc.Email, ExpiresAt: doc.ExpiresAt,
	}
}

func mapNotFound(err error) error {
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrNotFound
	}
	return err
}
