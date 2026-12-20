package mongo

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/notice"
	"github.com/tonnarruda/didax/backend/internal/domain/search"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	collNotices    = "notices"
	collSearchDocs = "search_docs"
)

type noticeDoc struct {
	ID        string      `bson:"_id"`
	TenantID  string      `bson:"tenant_id"`
	UserID    string      `bson:"user_id"`
	Key       string      `bson:"key"`
	Kind      notice.Kind `bson:"kind"`
	Title     string      `bson:"title"`
	Body      string      `bson:"body"`
	Reason    string      `bson:"reason"`
	Link      string      `bson:"link"`
	Read      bool        `bson:"read"`
	CreatedAt time.Time   `bson:"created_at"`
	ReadAt    time.Time   `bson:"read_at,omitempty"`
}

func (s *Store) deskReady() {
	if s.notices == nil {
		s.notices = s.db.Collection(collNotices)
		s.searchDocs = s.db.Collection(collSearchDocs)
	}
}

// EnsureDeskIndexes cria os índices de avisos e busca.
func (s *Store) EnsureDeskIndexes(ctx context.Context) error {
	s.deskReady()
	models := []struct {
		coll  *mongo.Collection
		model mongo.IndexModel
	}{
		{s.notices, mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}}, Options: options.Index().SetName("notices_tenant_user")}},
		{s.notices, mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "key", Value: 1}}, Options: options.Index().SetName("notices_tenant_key").SetUnique(true)}},
		{s.searchDocs, mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "title", Value: 1}}, Options: options.Index().SetName("search_docs_tenant_title")}},
	}
	for _, item := range models {
		if _, err := item.coll.Indexes().CreateOne(ctx, item.model); err != nil {
			return err
		}
	}
	return nil
}

// DropDesk apaga as coleções da Fase 3.
func (s *Store) DropDesk(ctx context.Context) error {
	s.deskReady()
	for _, coll := range []*mongo.Collection{s.notices, s.searchDocs} {
		if err := coll.Drop(ctx); err != nil {
			return err
		}
	}
	return nil
}

// InsertNotice grava o aviso.
func (s *Store) InsertNotice(ctx context.Context, value notice.Notice) error {
	s.deskReady()
	_, err := s.notices.InsertOne(ctx, noticeToDoc(value))
	return err
}

// UpdateNotice substitui o aviso da escola.
func (s *Store) UpdateNotice(ctx context.Context, value notice.Notice) error {
	s.deskReady()
	res, err := s.notices.ReplaceOne(ctx, bson.M{"_id": value.ID, "tenant_id": value.TenantID}, noticeToDoc(value))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindNotice busca o aviso na escola.
func (s *Store) FindNotice(ctx context.Context, tenantID, id string) (notice.Notice, error) {
	s.deskReady()
	var doc noticeDoc
	err := s.notices.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&doc)
	if err != nil {
		return notice.Notice{}, mapNotFound(err)
	}
	return noticeFromDoc(doc), nil
}

// FindNoticeByKey busca o aviso pela chave.
func (s *Store) FindNoticeByKey(ctx context.Context, tenantID, key string) (notice.Notice, error) {
	s.deskReady()
	var doc noticeDoc
	err := s.notices.FindOne(ctx, bson.M{"tenant_id": tenantID, "key": key}).Decode(&doc)
	if err != nil {
		return notice.Notice{}, mapNotFound(err)
	}
	return noticeFromDoc(doc), nil
}

// ListNotices lista os avisos da pessoa.
func (s *Store) ListNotices(ctx context.Context, tenantID, userID string) ([]notice.Notice, error) {
	s.deskReady()
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(50)
	cur, err := s.notices.Find(ctx, bson.M{"tenant_id": tenantID, "user_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []noticeDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]notice.Notice, 0, len(docs))
	for _, doc := range docs {
		out = append(out, noticeFromDoc(doc))
	}
	return out, nil
}

// InsertSearchDoc grava o documento de busca.
func (s *Store) InsertSearchDoc(ctx context.Context, value search.Doc) error {
	s.deskReady()
	_, err := s.searchDocs.ReplaceOne(ctx, bson.M{"_id": value.ID}, bson.M{
		"_id": value.ID, "tenant_id": value.TenantID, "kind": value.Kind, "title": value.Title, "path": value.Path,
	}, options.Replace().SetUpsert(true))
	return err
}

// SearchDocs busca pelo título na escola.
func (s *Store) SearchDocs(ctx context.Context, tenantID, query string, limit int) ([]search.Doc, error) {
	s.deskReady()
	filter := bson.M{"tenant_id": tenantID}
	if q := strings.TrimSpace(query); q != "" {
		filter["title"] = bson.M{"$regex": regexp.QuoteMeta(q), "$options": "i"}
	}
	opts := options.Find().SetLimit(int64(limit))
	cur, err := s.searchDocs.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []struct {
		ID       string `bson:"_id"`
		TenantID string `bson:"tenant_id"`
		Kind     string `bson:"kind"`
		Title    string `bson:"title"`
		Path     string `bson:"path"`
	}
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]search.Doc, 0, len(docs))
	for _, doc := range docs {
		out = append(out, search.Doc{ID: doc.ID, TenantID: doc.TenantID, Kind: doc.Kind, Title: doc.Title, Path: doc.Path})
	}
	return out, nil
}

func noticeToDoc(value notice.Notice) noticeDoc {
	return noticeDoc{
		ID: value.ID, TenantID: value.TenantID, UserID: value.UserID, Key: value.Key, Kind: value.Kind,
		Title: value.Title, Body: value.Body, Reason: value.Reason, Link: value.Link, Read: value.Read,
		CreatedAt: value.CreatedAt, ReadAt: value.ReadAt,
	}
}

func noticeFromDoc(doc noticeDoc) notice.Notice {
	return notice.Notice{
		ID: doc.ID, TenantID: doc.TenantID, UserID: doc.UserID, Key: doc.Key, Kind: doc.Kind,
		Title: doc.Title, Body: doc.Body, Reason: doc.Reason, Link: doc.Link, Read: doc.Read,
		CreatedAt: doc.CreatedAt, ReadAt: doc.ReadAt,
	}
}
