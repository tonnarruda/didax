package memrepo

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.RecordStore = (*Repo)(nil)

// Os registros ficam serializados: quem lê recebe uma cópia, como no Mongo.
type memRecord struct {
	seq  int
	data []byte
}

func (r *Repo) recordKind(kind string) map[string]memRecord {
	if r.records == nil {
		r.records = map[string]map[string]memRecord{}
	}
	m := r.records[kind]
	if m == nil {
		m = map[string]memRecord{}
		r.records[kind] = m
	}
	return m
}

// InsertRecord grava um registro novo.
func (r *Repo) InsertRecord(_ context.Context, kind, id string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	m := r.recordKind(kind)
	if _, ok := m[id]; ok {
		return lessonplan.Conflict("registro já existe")
	}
	r.recordSeq++
	m[id] = memRecord{seq: r.recordSeq, data: data}
	return nil
}

// PutRecord grava ou substitui o registro.
func (r *Repo) PutRecord(_ context.Context, kind, id string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	m := r.recordKind(kind)
	seq := m[id].seq
	if seq == 0 {
		r.recordSeq++
		seq = r.recordSeq
	}
	m[id] = memRecord{seq: seq, data: data}
	return nil
}

// GetRecord lê o registro.
func (r *Repo) GetRecord(_ context.Context, kind, id string, out any) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.recordKind(kind)[id]
	if !ok {
		return lessonplan.NotFound("registro não encontrado")
	}
	return json.Unmarshal(rec.data, out)
}

// ListRecords lê todos os registros do tipo, na ordem de inclusão.
func (r *Repo) ListRecords(_ context.Context, kind string, out any) error {
	r.mu.RLock()
	m := r.recordKind(kind)
	recs := make([]memRecord, 0, len(m))
	for _, rec := range m {
		recs = append(recs, rec)
	}
	r.mu.RUnlock()
	sort.Slice(recs, func(i, j int) bool { return recs[i].seq < recs[j].seq })
	raw := make([]json.RawMessage, 0, len(recs))
	for _, rec := range recs {
		raw = append(raw, rec.data)
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

// DeleteRecord apaga o registro.
func (r *Repo) DeleteRecord(_ context.Context, kind, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := r.recordKind(kind)
	if _, ok := m[id]; !ok {
		return lessonplan.NotFound("registro não encontrado")
	}
	delete(m, id)
	return nil
}
