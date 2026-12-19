package mongo

import (
	"context"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const maxUserSearch = 100

// SearchUsers busca usuários de todas as escolas (backoffice §3.3), paginado,
// por nome. O hash da senha nunca sai daqui.
func (r *Repo) SearchUsers(ctx context.Context, f ports.UserSearchFilter) ([]*identity.User, int64, error) {
	q := bson.M{}
	if t := strings.TrimSpace(f.TenantID); t != "" {
		q["tenant_id"] = t
	}
	if f.Role != "" {
		q["role"] = f.Role
	}
	if f.Status != "" {
		if f.Status == string(identity.StatusActive) {
			// Contas antigas não têm status gravado: valem como ativas.
			q["status"] = bson.M{"$in": bson.A{f.Status, "", nil}}
		} else {
			q["status"] = f.Status
		}
	}
	if term := strings.TrimSpace(f.Query); term != "" {
		re := bson.M{"$regex": regexp.QuoteMeta(term), "$options": "i"}
		q["$or"] = bson.A{bson.M{"name": re}, bson.M{"email": re}, bson.M{"username": re}}
	}
	total, err := r.users.CountDocuments(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	limit := f.Limit
	if limit <= 0 || limit > maxUserSearch {
		limit = 25
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}}).
		SetSkip(int64(offset)).SetLimit(int64(limit)).
		SetProjection(bson.M{"password_hash": 0})
	cur, err := r.users.Find(ctx, q, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)
	out := make([]*identity.User, 0, limit)
	for cur.Next(ctx) {
		var d userDoc
		if err := cur.Decode(&d); err != nil {
			return nil, 0, err
		}
		u := d.toDomain()
		u.PasswordHash = ""
		out = append(out, u)
	}
	return out, total, cur.Err()
}
