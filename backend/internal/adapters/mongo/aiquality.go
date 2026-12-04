package mongo

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/aiquality"
)

// aiTrackDoc é o acompanhamento do conteúdo gerado pela IA (F2-10).
type aiTrackDoc struct {
	Feature     string     `bson:"feature"`
	GeneratedAt time.Time  `bson:"generated_at"`
	Units       []string   `bson:"units"`
	PublishedAt *time.Time `bson:"published_at,omitempty"`
	Changed     int        `bson:"changed"`
	Total       int        `bson:"total"`
}

func toAITrackDoc(t *aiquality.Track) *aiTrackDoc {
	if t == nil {
		return nil
	}
	return &aiTrackDoc{Feature: t.Feature, GeneratedAt: t.GeneratedAt, Units: nonNil(t.Units), PublishedAt: t.PublishedAt, Changed: t.Changed, Total: t.Total}
}

func fromAITrackDoc(d *aiTrackDoc) *aiquality.Track {
	if d == nil {
		return nil
	}
	t := &aiquality.Track{Feature: d.Feature, GeneratedAt: d.GeneratedAt.UTC(), Units: d.Units, Changed: d.Changed, Total: d.Total}
	if d.PublishedAt != nil {
		p := d.PublishedAt.UTC()
		t.PublishedAt = &p
	}
	return t
}
