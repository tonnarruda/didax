package mongo

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.RecordStore = (*Repo)(nil)

// Coleções do backoffice 2.0 (DIDAX-BACKOFFICE-003 D-23): cada kind vira a
// coleção "bo_<kind>". Os campos seguem os nomes da struct em minúsculas.
func (r *Repo) recordColl(kind string) *mongo.Collection {
	return r.schools.Database().Collection(backofficeRecordPrefix + kind)
}

// backofficeRecordPrefix marca as coleções do backoffice, globais para a
// guarda de isolamento entre escolas.
const backofficeRecordPrefix = "bo_"

// boRecordDoc converte o valor para documento e põe o _id.
func boRecordDoc(id string, v any) (bson.D, error) {
	raw, err := bson.Marshal(v)
	if err != nil {
		return nil, err
	}
	var d bson.D
	if err := bson.Unmarshal(raw, &d); err != nil {
		return nil, err
	}
	out := bson.D{{Key: "_id", Value: id}}
	for _, e := range d {
		if e.Key != "_id" {
			out = append(out, e)
		}
	}
	return out, nil
}

// InsertRecord grava um registro novo.
func (r *Repo) InsertRecord(ctx context.Context, kind, id string, v any) error {
	d, err := boRecordDoc(id, v)
	if err != nil {
		return err
	}
	_, err = r.recordColl(kind).InsertOne(ctx, d)
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("registro já existe")
	}
	return err
}

// PutRecord grava ou substitui o registro.
func (r *Repo) PutRecord(ctx context.Context, kind, id string, v any) error {
	d, err := boRecordDoc(id, v)
	if err != nil {
		return err
	}
	_, err = r.recordColl(kind).ReplaceOne(ctx, bson.M{"_id": id}, d, options.Replace().SetUpsert(true))
	return err
}

// GetRecord lê o registro.
func (r *Repo) GetRecord(ctx context.Context, kind, id string, out any) error {
	err := r.recordColl(kind).FindOne(ctx, bson.M{"_id": id}).Decode(out)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return lessonplan.NotFound("registro não encontrado")
	}
	return err
}

// ListRecords lê todos os registros do tipo, na ordem natural (inclusão).
func (r *Repo) ListRecords(ctx context.Context, kind string, out any) error {
	if rv := reflect.ValueOf(out); rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("ListRecords: out precisa ser ponteiro para slice")
	}
	cur, err := r.recordColl(kind).Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "$natural", Value: 1}}))
	if err != nil {
		return err
	}
	if err := cur.All(ctx, out); err != nil {
		return err
	}
	rv := reflect.ValueOf(out).Elem()
	if rv.IsNil() {
		rv.Set(reflect.MakeSlice(rv.Type(), 0, 0))
	}
	return nil
}

// DeleteRecord apaga o registro.
func (r *Repo) DeleteRecord(ctx context.Context, kind, id string) error {
	res, err := r.recordColl(kind).DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("registro não encontrado")
	}
	return nil
}
