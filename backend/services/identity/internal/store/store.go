// Package store é o repositório Mongo do identity-service (SPEC-002 §5, T-05).
//
// Só toca as collections id_* (AR-05). Operações que podem correr em paralelo
// (falha de login, rotação de sessão, aceite de convite, mudança de vínculo) são
// atômicas: um único update condicional, sem transação (o Mongo local não é réplica).
package store

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// MaxBatchIDs limita GetUsersByIDs (§6.7).
const MaxBatchIDs = 500

// Repo é o repositório do identity.
type Repo struct {
	users       *mongo.Collection
	memberships *mongo.Collection
	sessions    *mongo.Collection
	invites     *mongo.Collection
}

// New cria o repositório sobre o banco da aplicação.
func New(db *mongo.Database) *Repo {
	return &Repo{
		users:       db.Collection(CollUsers),
		memberships: db.Collection(CollMemberships),
		sessions:    db.Collection(CollSessions),
		invites:     db.Collection(CollInvites),
	}
}

func keys(pairs ...any) bson.D {
	d := bson.D{}
	for i := 0; i < len(pairs); i += 2 {
		d = append(d, bson.E{Key: pairs[i].(string), Value: pairs[i+1]})
	}
	return d
}

// MembershipIndex é o índice da conferência da escola ativa por request (NF-06).
var MembershipIndex = keys("userId", 1, "schoolId", 1)

// EnsureIndexes cria os índices da §5, inclusive o TTL que apaga sessões vencidas.
func (r *Repo) EnsureIndexes(ctx context.Context) error {
	sets := []struct {
		coll   *mongo.Collection
		models []mongo.IndexModel
	}{
		{r.users, []mongo.IndexModel{
			{Keys: keys("email", 1), Options: options.Index().SetUnique(true)},
			{Keys: keys("username", 1), Options: options.Index().SetUnique(true)},
		}},
		{r.memberships, []mongo.IndexModel{
			{Keys: MembershipIndex, Options: options.Index().SetUnique(true)},
			{Keys: keys("schoolId", 1, "status", 1, "role", 1)},
		}},
		{r.sessions, []mongo.IndexModel{
			{Keys: keys("tokenHash", 1), Options: options.Index().SetUnique(true)},
			{Keys: keys("userId", 1)},
			{Keys: keys("expiresAt", 1), Options: options.Index().SetExpireAfterSeconds(0)},
		}},
		{r.invites, []mongo.IndexModel{
			{Keys: keys("tokenHash", 1), Options: options.Index().SetUnique(true)},
			{Keys: keys("schoolId", 1, "createdAt", -1)},
			{Keys: keys("membershipId", 1)},
		}},
	}
	for _, s := range sets {
		if err := mongox.EnsureIndexes(ctx, s.coll, s.models); err != nil {
			return err
		}
	}
	return nil
}

func notFound(err error, message string) error {
	err = mongox.Translate(err)
	if e, ok := errs.As(err); ok && e.Kind == errs.NotFound && e.Message == "" {
		return errs.Wrap(errs.NotFound, message, e.Cause)
	}
	return err
}

func findAll[D any](ctx context.Context, coll *mongo.Collection, filter any, opts ...options.Lister[options.FindOptions]) ([]D, error) {
	cur, err := coll.Find(ctx, filter, opts...)
	if err != nil {
		return nil, mongox.Translate(err)
	}
	var out []D
	if err := cur.All(ctx, &out); err != nil {
		return nil, mongox.Translate(err)
	}
	return out, nil
}

// --- usuários -----------------------------------------------------------------------

// CreateUser grava um usuário novo. E-mail ou nome de usuário repetido → Conflict.
func (r *Repo) CreateUser(ctx context.Context, u domain.User) (domain.User, error) {
	id, err := oidOrNew("id", u.ID)
	if err != nil {
		return domain.User{}, err
	}
	d := userDoc{
		ID: id, Name: u.Name, Email: u.Email, Username: u.Username, PasswordHash: u.PasswordHash,
		IsPlatformAdmin: u.IsPlatformAdmin, IsActive: u.IsActive, PasswordChangedAt: u.PasswordChangedAt,
		CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
	}
	if _, err := r.users.InsertOne(ctx, d); err != nil {
		return domain.User{}, mongox.Translate(err)
	}
	return d.toDomain(), nil
}

func (r *Repo) oneUser(ctx context.Context, filter bson.M) (domain.User, error) {
	var d userDoc
	if err := r.users.FindOne(ctx, filter).Decode(&d); err != nil {
		return domain.User{}, notFound(err, "usuário não encontrado")
	}
	return d.toDomain(), nil
}

// UserByID devolve o usuário. Inexistente → NotFound.
func (r *Repo) UserByID(ctx context.Context, id string) (domain.User, error) {
	objID, err := oid("userId", id)
	if err != nil {
		return domain.User{}, err
	}
	return r.oneUser(ctx, bson.M{"_id": objID})
}

// UserByEmail busca pelo e-mail já normalizado.
func (r *Repo) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	return r.oneUser(ctx, bson.M{"email": email})
}

// UserByUsername busca pelo nome de usuário já normalizado.
func (r *Repo) UserByUsername(ctx context.Context, username string) (domain.User, error) {
	return r.oneUser(ctx, bson.M{"username": username})
}

// UsernameTaken diz se o nome de usuário está em uso (FR-29).
func (r *Repo) UsernameTaken(ctx context.Context, username string) (bool, error) {
	n, err := r.users.CountDocuments(ctx, bson.M{"username": username}, options.Count().SetLimit(1))
	if err != nil {
		return false, mongox.Translate(err)
	}
	return n > 0, nil
}

// UsersByIDs devolve os usuários encontrados. Até MaxBatchIDs IDs distintos.
func (r *Repo) UsersByIDs(ctx context.Context, ids []string) (map[string]domain.User, error) {
	seen := map[bson.ObjectID]bool{}
	list := make([]bson.ObjectID, 0, len(ids))
	for _, h := range ids {
		id, err := bson.ObjectIDFromHex(h)
		if err != nil || seen[id] {
			continue
		}
		seen[id] = true
		list = append(list, id)
	}
	if len(list) > MaxBatchIDs {
		return nil, errs.NewInvalid("ids", errs.ReasonOutOfRange)
	}
	docs, err := findAll[userDoc](ctx, r.users, bson.M{"_id": bson.M{"$in": list}})
	if err != nil {
		return nil, err
	}
	out := make(map[string]domain.User, len(docs))
	for _, d := range docs {
		out[d.ID.Hex()] = d.toDomain()
	}
	return out, nil
}

// RecordLoginFailure soma uma falha de senha e, na 10ª, bloqueia por 15 minutos e
// zera o contador (FR-19), numa única atualização atômica. Devolve o usuário depois.
func (r *Repo) RecordLoginFailure(ctx context.Context, userID string, now time.Time) (domain.User, error) {
	objID, err := oid("userId", userID)
	if err != nil {
		return domain.User{}, err
	}
	reached := bson.M{"$gte": bson.A{"$failedLogins", domain.MaxFailedLogins}}
	pipeline := mongo.Pipeline{
		{{Key: "$set", Value: bson.M{"failedLogins": bson.M{"$add": bson.A{bson.M{"$ifNull": bson.A{"$failedLogins", 0}}, 1}}}}},
		{{Key: "$set", Value: bson.M{
			"lockedUntil":  bson.M{"$cond": bson.A{reached, now.Add(domain.LockDuration), "$lockedUntil"}},
			"failedLogins": bson.M{"$cond": bson.A{reached, 0, "$failedLogins"}},
			"updatedAt":    now,
		}}},
	}
	var d userDoc
	err = r.users.FindOneAndUpdate(ctx, bson.M{"_id": objID}, pipeline,
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&d)
	if err != nil {
		return domain.User{}, notFound(err, "usuário não encontrado")
	}
	return d.toDomain(), nil
}

// RecordLoginSuccess zera o contador e o bloqueio e grava o último login.
func (r *Repo) RecordLoginSuccess(ctx context.Context, userID string, now time.Time) error {
	return r.updateUser(ctx, userID, bson.M{
		"$set":   bson.M{"failedLogins": 0, "lastLoginAt": now, "updatedAt": now},
		"$unset": bson.M{"lockedUntil": ""},
	}, nil)
}

// SetPassword grava a nova senha (FR-18).
func (r *Repo) SetPassword(ctx context.Context, userID, hash string, now time.Time) error {
	return r.updateUser(ctx, userID, bson.M{"$set": bson.M{"passwordHash": hash, "passwordChangedAt": now, "updatedAt": now}}, nil)
}

// SetPasswordIfEmpty grava a senha só se o usuário ainda não tem uma (aceite de
// convite, FR-24). Senha já definida → Conflict: dois aceites simultâneos não se
// sobrescrevem.
func (r *Repo) SetPasswordIfEmpty(ctx context.Context, userID, hash, name string, now time.Time) error {
	set := bson.M{"passwordHash": hash, "passwordChangedAt": now, "updatedAt": now}
	if name != "" {
		set["name"] = name
	}
	err := r.updateUser(ctx, userID, bson.M{"$set": set}, bson.M{"passwordHash": ""})
	if errs.Is(err, errs.NotFound) {
		return errs.NewConflict("a senha já foi definida")
	}
	return err
}

// SetPlatformAdmin liga ou desliga a flag de platform admin (FR-28).
func (r *Repo) SetPlatformAdmin(ctx context.Context, userID string, on bool, now time.Time) error {
	return r.updateUser(ctx, userID, bson.M{"$set": bson.M{"isPlatformAdmin": on, "updatedAt": now}}, nil)
}

// SetActive ativa ou desativa o usuário (FR-10).
func (r *Repo) SetActive(ctx context.Context, userID string, on bool, now time.Time) error {
	return r.updateUser(ctx, userID, bson.M{"$set": bson.M{"isActive": on, "updatedAt": now}}, nil)
}

func (r *Repo) updateUser(ctx context.Context, userID string, update bson.M, extra bson.M) error {
	objID, err := oid("userId", userID)
	if err != nil {
		return err
	}
	filter := bson.M{"_id": objID}
	for k, v := range extra {
		filter[k] = v
	}
	res, err := r.users.UpdateOne(ctx, filter, update)
	if err != nil {
		return mongox.Translate(err)
	}
	if res.MatchedCount == 0 {
		return errs.NewNotFound("usuário não encontrado")
	}
	return nil
}

// --- vínculos ------------------------------------------------------------------------

// InsertMembership grava um vínculo novo. Par (usuário, escola) repetido → Conflict.
func (r *Repo) InsertMembership(ctx context.Context, m domain.Membership) (domain.Membership, error) {
	d, err := membershipToDoc(m)
	if err != nil {
		return domain.Membership{}, err
	}
	if _, err := r.memberships.InsertOne(ctx, d); err != nil {
		return domain.Membership{}, mongox.Translate(err)
	}
	return d.toDomain(), nil
}

func membershipToDoc(m domain.Membership) (membershipDoc, error) {
	id, err := oidOrNew("id", m.ID)
	if err != nil {
		return membershipDoc{}, err
	}
	uid, err := oid("userId", m.UserID)
	if err != nil {
		return membershipDoc{}, err
	}
	sid, err := oid("schoolId", m.SchoolID)
	if err != nil {
		return membershipDoc{}, err
	}
	return membershipDoc{
		ID: id, UserID: uid, SchoolID: sid, Role: string(m.Role), Status: string(m.Status),
		InvitedAt: m.InvitedAt, InvitedBy: m.InvitedBy, ActivatedAt: m.ActivatedAt, SuspendedAt: m.SuspendedAt, UpdatedAt: m.UpdatedAt,
	}, nil
}

// SaveMembership grava o vínculo só se o status no banco ainda for expected
// (compare-and-swap). Mudou no meio → Conflict.
func (r *Repo) SaveMembership(ctx context.Context, m domain.Membership, expected domain.Status) error {
	d, err := membershipToDoc(m)
	if err != nil {
		return err
	}
	res, err := r.memberships.ReplaceOne(ctx, bson.M{"_id": d.ID, "status": string(expected)}, d)
	if err != nil {
		return mongox.Translate(err)
	}
	if res.MatchedCount == 0 {
		return errs.NewConflict("o vínculo mudou durante a operação; tente de novo")
	}
	return nil
}

// Membership devolve o vínculo do usuário com a escola. Inexistente → NotFound.
func (r *Repo) Membership(ctx context.Context, userID, schoolID string) (domain.Membership, error) {
	uid, err := oid("userId", userID)
	if err != nil {
		return domain.Membership{}, err
	}
	sid, err := oid("schoolId", schoolID)
	if err != nil {
		return domain.Membership{}, err
	}
	var d membershipDoc
	if err := r.memberships.FindOne(ctx, bson.M{"userId": uid, "schoolId": sid}).Decode(&d); err != nil {
		return domain.Membership{}, notFound(err, "vínculo não encontrado")
	}
	return d.toDomain(), nil
}

// MembershipByID devolve o vínculo pelo ID.
func (r *Repo) MembershipByID(ctx context.Context, id string) (domain.Membership, error) {
	objID, err := oid("membershipId", id)
	if err != nil {
		return domain.Membership{}, err
	}
	var d membershipDoc
	if err := r.memberships.FindOne(ctx, bson.M{"_id": objID}).Decode(&d); err != nil {
		return domain.Membership{}, notFound(err, "vínculo não encontrado")
	}
	return d.toDomain(), nil
}

// ActiveRole é a conferência da escola ativa feita a cada request (BR-26, NF-06):
// uma busca pelo índice {userId, schoolId} que só traz papel e status.
// Sem vínculo ACTIVE → Forbidden.
func (r *Repo) ActiveRole(ctx context.Context, userID, schoolID string) (reqctx.Role, error) {
	uid, err := oid("userId", userID)
	if err != nil {
		return "", errs.NewForbidden("sem acesso a esta escola")
	}
	sid, err := oid("schoolId", schoolID)
	if err != nil {
		return "", err
	}
	var d struct {
		Role   string `bson:"role"`
		Status string `bson:"status"`
	}
	err = r.memberships.FindOne(ctx, bson.M{"userId": uid, "schoolId": sid},
		options.FindOne().SetProjection(bson.M{"_id": 0, "role": 1, "status": 1}).SetHint(MembershipIndex)).Decode(&d)
	if err != nil {
		if errs.Is(mongox.Translate(err), errs.NotFound) {
			return "", errs.NewForbidden("sem acesso a esta escola")
		}
		return "", mongox.Translate(err)
	}
	if domain.Status(d.Status) != domain.StatusActive {
		return "", errs.NewForbidden("sem acesso a esta escola")
	}
	return reqctx.Role(d.Role), nil
}

// ActiveMembershipsOf devolve os vínculos ACTIVE do usuário (FR-11, FR-17).
func (r *Repo) ActiveMembershipsOf(ctx context.Context, userID string) ([]domain.Membership, error) {
	uid, err := oid("userId", userID)
	if err != nil {
		return nil, err
	}
	docs, err := findAll[membershipDoc](ctx, r.memberships, bson.M{"userId": uid, "status": string(domain.StatusActive)},
		options.Find().SetSort(keys("schoolId", 1)))
	if err != nil {
		return nil, err
	}
	return membershipsToDomain(docs), nil
}

// MemberFilter filtra MembershipsOfSchool; campos vazios não filtram.
type MemberFilter struct {
	Role   reqctx.Role
	Status domain.Status
}

// MembershipsOfSchool devolve os vínculos da escola (FR-25, FR-32).
func (r *Repo) MembershipsOfSchool(ctx context.Context, schoolID string, f MemberFilter) ([]domain.Membership, error) {
	sid, err := oid("schoolId", schoolID)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"schoolId": sid}
	if f.Status != "" {
		filter["status"] = string(f.Status)
	}
	if f.Role != "" {
		filter["role"] = string(f.Role)
	}
	docs, err := findAll[membershipDoc](ctx, r.memberships, filter, options.Find().SetSort(keys("_id", 1)))
	if err != nil {
		return nil, err
	}
	return membershipsToDomain(docs), nil
}

// CountTeacherSeats conta as vagas de professor ocupadas por escola (FR-51):
// vínculos TEACHER ACTIVE, ou INVITED com convite pendente (não usado, não
// revogado, não vencido em now). Convite revogado ou vencido libera a vaga sem
// mexer no vínculo. Escola sem nenhum fica de fora. Uma agregação para o lote
// (até MaxBatchIDs), por {schoolId, status, role} e, nos convidados,
// {membershipId}.
func (r *Repo) CountTeacherSeats(ctx context.Context, schoolIDs []string, now time.Time) (map[string]int, error) {
	if len(schoolIDs) > MaxBatchIDs {
		return nil, errs.NewInvalid("schoolIds", errs.ReasonTooLong)
	}
	ids := make([]bson.ObjectID, 0, len(schoolIDs))
	for _, h := range schoolIDs {
		id, err := oid("schoolId", h)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	out := map[string]int{}
	if len(ids) == 0 {
		return out, nil
	}
	invitePending := pending(now)
	invitePending["$expr"] = bson.M{"$eq": bson.A{"$membershipId", "$$mid"}}
	cur, err := r.memberships.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"schoolId": bson.M{"$in": ids},
			"status":   bson.M{"$in": bson.A{string(domain.StatusActive), string(domain.StatusInvited)}},
			"role":     string(reqctx.RoleTeacher),
		}}},
		{{Key: "$lookup", Value: bson.M{
			"from": CollInvites, "let": bson.M{"mid": "$_id"}, "as": "pendingInvites",
			"pipeline": bson.A{bson.M{"$match": invitePending}, bson.M{"$limit": 1}, bson.M{"$project": bson.M{"_id": 1}}},
		}}},
		{{Key: "$match", Value: bson.M{"$or": bson.A{
			bson.M{"status": string(domain.StatusActive)},
			bson.M{"pendingInvites.0": bson.M{"$exists": true}},
		}}}},
		{{Key: "$group", Value: bson.M{"_id": "$schoolId", "n": bson.M{"$sum": 1}}}},
	})
	if err != nil {
		return nil, mongox.Translate(err)
	}
	var rows []struct {
		ID bson.ObjectID `bson:"_id"`
		N  int           `bson:"n"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, mongox.Translate(err)
	}
	for _, row := range rows {
		out[row.ID.Hex()] = row.N
	}
	return out, nil
}

// HasPendingInvite diz se o vínculo tem convite pendente em now (FR-51).
func (r *Repo) HasPendingInvite(ctx context.Context, membershipID string, now time.Time) (bool, error) {
	mid, err := oid("membershipId", membershipID)
	if err != nil {
		return false, err
	}
	filter := pending(now)
	filter["membershipId"] = mid
	n, err := r.invites.CountDocuments(ctx, filter, options.Count().SetLimit(1))
	if err != nil {
		return false, mongox.Translate(err)
	}
	return n > 0, nil
}

func membershipsToDomain(docs []membershipDoc) []domain.Membership {
	out := make([]domain.Membership, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out
}

// --- sessões -------------------------------------------------------------------------

// InsertSession grava uma sessão nova.
func (r *Repo) InsertSession(ctx context.Context, s domain.Session) (domain.Session, error) {
	id, err := oidOrNew("id", s.ID)
	if err != nil {
		return domain.Session{}, err
	}
	uid, err := oid("userId", s.UserID)
	if err != nil {
		return domain.Session{}, err
	}
	d := sessionDoc{ID: id, UserID: uid, TokenHash: s.TokenHash, CreatedAt: s.CreatedAt, ExpiresAt: s.ExpiresAt, UserAgent: s.UserAgent}
	if _, err := r.sessions.InsertOne(ctx, d); err != nil {
		return domain.Session{}, mongox.Translate(err)
	}
	return d.toDomain(), nil
}

// SessionByHash busca a sessão pelo hash do refresh token. Inexistente → NotFound.
func (r *Repo) SessionByHash(ctx context.Context, hash string) (domain.Session, error) {
	var d sessionDoc
	if err := r.sessions.FindOne(ctx, bson.M{"tokenHash": hash}).Decode(&d); err != nil {
		return domain.Session{}, notFound(err, "sessão não encontrada")
	}
	return d.toDomain(), nil
}

// RotateSession marca a sessão antiga como rotacionada, só se ela ainda não foi
// rotacionada nem revogada, e grava a nova (FR-13). Dois refresh simultâneos com o
// mesmo token: só um vence; o outro recebe Conflict.
func (r *Repo) RotateSession(ctx context.Context, oldID string, next domain.Session, now time.Time) (domain.Session, error) {
	objID, err := oid("sessionId", oldID)
	if err != nil {
		return domain.Session{}, err
	}
	nextID, err := oidOrNew("id", next.ID)
	if err != nil {
		return domain.Session{}, err
	}
	next.ID = nextID.Hex()
	res, err := r.sessions.UpdateOne(ctx,
		bson.M{"_id": objID, "rotatedAt": bson.M{"$exists": false}, "revokedAt": bson.M{"$exists": false}},
		bson.M{"$set": bson.M{"rotatedAt": now, "replacedBy": next.ID}})
	if err != nil {
		return domain.Session{}, mongox.Translate(err)
	}
	if res.MatchedCount == 0 {
		return domain.Session{}, errs.NewConflict("sessão já renovada")
	}
	return r.InsertSession(ctx, next)
}

// RevokeSession revoga uma sessão (logout).
func (r *Repo) RevokeSession(ctx context.Context, id string, now time.Time) error {
	objID, err := oid("sessionId", id)
	if err != nil {
		return err
	}
	_, err = r.sessions.UpdateOne(ctx, bson.M{"_id": objID, "revokedAt": bson.M{"$exists": false}},
		bson.M{"$set": bson.M{"revokedAt": now}})
	return mongox.Translate(err)
}

// RevokeUserSessions revoga todas as sessões do usuário, exceto exceptID (vazio =
// todas). Usado no reuso de refresh (FR-14) e na troca de senha (FR-18).
func (r *Repo) RevokeUserSessions(ctx context.Context, userID, exceptID string, now time.Time) (int, error) {
	uid, err := oid("userId", userID)
	if err != nil {
		return 0, err
	}
	filter := bson.M{"userId": uid, "revokedAt": bson.M{"$exists": false}}
	if exceptID != "" {
		ex, err := oid("sessionId", exceptID)
		if err != nil {
			return 0, err
		}
		filter["_id"] = bson.M{"$ne": ex}
	}
	res, err := r.sessions.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"revokedAt": now}})
	if err != nil {
		return 0, mongox.Translate(err)
	}
	return int(res.ModifiedCount), nil
}

// --- convites --------------------------------------------------------------------------

// InsertInvite grava um convite novo.
func (r *Repo) InsertInvite(ctx context.Context, i domain.Invite) (domain.Invite, error) {
	id, err := oidOrNew("id", i.ID)
	if err != nil {
		return domain.Invite{}, err
	}
	sid, err := oid("schoolId", i.SchoolID)
	if err != nil {
		return domain.Invite{}, err
	}
	uid, err := oid("userId", i.UserID)
	if err != nil {
		return domain.Invite{}, err
	}
	mid, err := oid("membershipId", i.MembershipID)
	if err != nil {
		return domain.Invite{}, err
	}
	d := inviteDoc{
		ID: id, SchoolID: sid, UserID: uid, MembershipID: mid, Role: string(i.Role), TokenHash: i.TokenHash,
		CreatedBy: i.CreatedBy, CreatedAt: i.CreatedAt, ExpiresAt: i.ExpiresAt,
	}
	if _, err := r.invites.InsertOne(ctx, d); err != nil {
		return domain.Invite{}, mongox.Translate(err)
	}
	return d.toDomain(), nil
}

// InviteByHash busca o convite pelo hash do token. Inexistente → NotFound.
func (r *Repo) InviteByHash(ctx context.Context, hash string) (domain.Invite, error) {
	var d inviteDoc
	if err := r.invites.FindOne(ctx, bson.M{"tokenHash": hash}).Decode(&d); err != nil {
		return domain.Invite{}, notFound(err, "convite não encontrado")
	}
	return d.toDomain(), nil
}

// InviteByID busca o convite pelo ID.
func (r *Repo) InviteByID(ctx context.Context, id string) (domain.Invite, error) {
	objID, err := oid("inviteId", id)
	if err != nil {
		return domain.Invite{}, err
	}
	var d inviteDoc
	if err := r.invites.FindOne(ctx, bson.M{"_id": objID}).Decode(&d); err != nil {
		return domain.Invite{}, notFound(err, "convite não encontrado")
	}
	return d.toDomain(), nil
}

func pending(now time.Time) bson.M {
	return bson.M{"usedAt": bson.M{"$exists": false}, "revokedAt": bson.M{"$exists": false}, "expiresAt": bson.M{"$gt": now}}
}

// MarkInviteUsed marca o convite como usado só se ele ainda estiver válido
// (compare-and-swap, FR-24). Usado, revogado ou expirado → NotFound.
func (r *Repo) MarkInviteUsed(ctx context.Context, id string, now time.Time) error {
	objID, err := oid("inviteId", id)
	if err != nil {
		return err
	}
	filter := pending(now)
	filter["_id"] = objID
	res, err := r.invites.UpdateOne(ctx, filter, bson.M{"$set": bson.M{"usedAt": now}})
	if err != nil {
		return mongox.Translate(err)
	}
	if res.MatchedCount == 0 {
		return errs.NewNotFound("convite inválido, expirado ou já usado")
	}
	return nil
}

// RevokeInvite revoga um convite pendente. Não pendente → NotFound.
func (r *Repo) RevokeInvite(ctx context.Context, id string, now time.Time) error {
	objID, err := oid("inviteId", id)
	if err != nil {
		return err
	}
	filter := pending(now)
	filter["_id"] = objID
	res, err := r.invites.UpdateOne(ctx, filter, bson.M{"$set": bson.M{"revokedAt": now}})
	if err != nil {
		return mongox.Translate(err)
	}
	if res.MatchedCount == 0 {
		return errs.NewNotFound("convite não encontrado")
	}
	return nil
}

// RevokePendingInvitesOf revoga os convites pendentes de um vínculo (novo convite
// para quem está INVITED, FR-22).
func (r *Repo) RevokePendingInvitesOf(ctx context.Context, membershipID string, now time.Time) (int, error) {
	mid, err := oid("membershipId", membershipID)
	if err != nil {
		return 0, err
	}
	filter := pending(now)
	filter["membershipId"] = mid
	res, err := r.invites.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"revokedAt": now}})
	if err != nil {
		return 0, mongox.Translate(err)
	}
	return int(res.ModifiedCount), nil
}

// PendingInvitesOfSchool devolve os convites pendentes da escola, mais novos primeiro.
func (r *Repo) PendingInvitesOfSchool(ctx context.Context, schoolID string, now time.Time) ([]domain.Invite, error) {
	sid, err := oid("schoolId", schoolID)
	if err != nil {
		return nil, err
	}
	filter := pending(now)
	filter["schoolId"] = sid
	docs, err := findAll[inviteDoc](ctx, r.invites, filter, options.Find().SetSort(keys("createdAt", -1)))
	if err != nil {
		return nil, err
	}
	out := make([]domain.Invite, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}
