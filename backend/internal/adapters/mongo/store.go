// Package mongo persiste a fundação com índices únicos de slug, e-mail e sessão.
package mongo

import (
	"context"
	"errors"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ErrNotFound é o registro inexistente.
var ErrNotFound = errors.New("não encontrado")

// Store é o repositório Mongo da fundação.
type Store struct {
	schools   *mongo.Collection
	users     *mongo.Collection
	operators *mongo.Collection
	sessions  *mongo.Collection
}

type schoolDoc struct {
	ID      string          `bson:"_id"`
	Slug    string          `bson:"slug"`
	Name    string          `bson:"name"`
	Status  school.Status   `bson:"status"`
	Modules []school.Module `bson:"modules"`
}

type userDoc struct {
	ID           string          `bson:"_id"`
	TenantID     string          `bson:"tenant_id"`
	Email        string          `bson:"email"`
	Name         string          `bson:"name"`
	Role         identity.Role   `bson:"role"`
	PasswordHash string          `bson:"password_hash"`
	Status       identity.Status `bson:"status"`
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
	TenantID   string        `bson:"tenant_id"`
	UserID     string        `bson:"user_id"`
	OperatorID string        `bson:"operator_id"`
	Role       identity.Role `bson:"role"`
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
		return nil, err
	}
	db := client.Database(dbName)
	s := &Store{
		schools:   db.Collection("schools"),
		users:     db.Collection("users"),
		operators: db.Collection("operators"),
		sessions:  db.Collection("sessions"),
	}
	if err := s.ensureIndexes(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) ensureIndexes(ctx context.Context) error {
	_, err := s.schools.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "slug", Value: 1}}, Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}
	_, err = s.users.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "email", Value: 1}}, Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}
	_, err = s.operators.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}
	_, err = s.sessions.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0),
	})
	return err
}

// InsertSchool grava a escola.
func (s *Store) InsertSchool(ctx context.Context, value school.School) error {
	_, err := s.schools.ReplaceOne(ctx, bson.M{"_id": value.ID}, schoolDoc{
		ID: value.ID, Slug: value.Slug, Name: value.Name, Status: value.Status, Modules: value.Modules,
	}, options.Replace().SetUpsert(true))
	return err
}

// FindSchoolBySlug busca a escola pelo slug indexado.
func (s *Store) FindSchoolBySlug(ctx context.Context, slug string) (school.School, error) {
	var doc schoolDoc
	err := s.schools.FindOne(ctx, bson.M{"slug": slug}).Decode(&doc)
	return schoolFrom(doc), mapNotFound(err)
}

// FindSchoolByID busca a escola pelo id.
func (s *Store) FindSchoolByID(ctx context.Context, id string) (school.School, error) {
	var doc schoolDoc
	err := s.schools.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	return schoolFrom(doc), mapNotFound(err)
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

// InsertUser grava o usuário.
func (s *Store) InsertUser(ctx context.Context, value identity.User) error {
	_, err := s.users.ReplaceOne(ctx, bson.M{"_id": value.ID}, userDoc{
		ID: value.ID, TenantID: value.TenantID, Email: value.Email, Name: value.Name,
		Role: value.Role, PasswordHash: value.PasswordHash, Status: value.Status,
	}, options.Replace().SetUpsert(true))
	return err
}

// FindUserByID busca o usuário pelo id.
func (s *Store) FindUserByID(ctx context.Context, id string) (identity.User, error) {
	var doc userDoc
	err := s.users.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	return userFrom(doc), mapNotFound(err)
}

// FindUserByTenantEmail busca o usuário da escola pelo e-mail indexado.
func (s *Store) FindUserByTenantEmail(ctx context.Context, tenantID, email string) (identity.User, error) {
	var doc userDoc
	err := s.users.FindOne(ctx, bson.M{"tenant_id": tenantID, "email": email}).Decode(&doc)
	return userFrom(doc), mapNotFound(err)
}

// InsertOperator grava o operador.
func (s *Store) InsertOperator(ctx context.Context, value identity.Operator) error {
	_, err := s.operators.ReplaceOne(ctx, bson.M{"_id": value.ID}, operatorDoc{
		ID: value.ID, Email: value.Email, Name: value.Name, PasswordHash: value.PasswordHash, Status: value.Status,
	}, options.Replace().SetUpsert(true))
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
	err := s.operators.FindOne(ctx, bson.M{"email": email}).Decode(&doc)
	return operatorFrom(doc), mapNotFound(err)
}

// InsertSession grava a sessão.
func (s *Store) InsertSession(ctx context.Context, value auth.Session) error {
	_, err := s.sessions.ReplaceOne(ctx, bson.M{"_id": value.Token}, sessionFrom(value), options.Replace().SetUpsert(true))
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

// CountSchools diz se o seed ainda precisa rodar.
func (s *Store) CountSchools(ctx context.Context) (int64, error) {
	return s.schools.CountDocuments(ctx, bson.M{})
}

func schoolFrom(doc schoolDoc) school.School {
	return school.School{ID: doc.ID, Slug: doc.Slug, Name: doc.Name, Status: doc.Status, Modules: doc.Modules}
}

func userFrom(doc userDoc) identity.User {
	return identity.User{ID: doc.ID, TenantID: doc.TenantID, Email: doc.Email, Name: doc.Name, Role: doc.Role, PasswordHash: doc.PasswordHash, Status: doc.Status}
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
