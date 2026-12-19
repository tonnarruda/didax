package analytics

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestNewLoggerNil(t *testing.T) {
	t.Parallel()

	l := NewLogger(nil)
	if l == nil || l.log == nil {
		t.Fatal("NewLogger(nil) deveria usar slog.Default()")
	}
}

func TestLoggerTrack(t *testing.T) {
	t.Parallel()

	t.Run("without plan id or props", func(t *testing.T) {
		var local bytes.Buffer
		localLog := slog.New(slog.NewTextHandler(&local, &slog.HandlerOptions{Level: slog.LevelInfo}))
		NewLogger(localLog).Track(context.Background(), ports.Event{
			Name: "lesson.created", ActorID: "u1", TenantID: "t1",
		})
		out := local.String()
		for _, want := range []string{"analytics", "lesson.created", "u1", "t1"} {
			if !strings.Contains(out, want) {
				t.Fatalf("log não contém %q: %s", want, out)
			}
		}
		if strings.Contains(out, "plan_id") {
			t.Fatalf("plan_id não deveria aparecer: %s", out)
		}
	})

	t.Run("with plan id and props", func(t *testing.T) {
		var local bytes.Buffer
		localLog := slog.New(slog.NewTextHandler(&local, &slog.HandlerOptions{Level: slog.LevelInfo}))
		NewLogger(localLog).Track(context.Background(), ports.Event{
			Name: "lesson.updated", ActorID: "u2", TenantID: "t2",
			PlanID: "p1",
			Props:  map[string]any{"source": "wizard", "count": 3},
		})
		out := local.String()
		for _, want := range []string{"plan_id", "p1", "prop.source", "wizard", "prop.count"} {
			if !strings.Contains(out, want) {
				t.Fatalf("log não contém %q: %s", want, out)
			}
		}
	})
}

func TestRecorderTrackNamesCountHasReset(t *testing.T) {
	t.Parallel()

	r := NewRecorder()
	ctx := context.Background()

	r.Track(ctx, ports.Event{Name: "a", ActorID: "1", TenantID: "t"})
	r.Track(ctx, ports.Event{Name: "b", ActorID: "1", TenantID: "t"})
	r.Track(ctx, ports.Event{Name: "a", ActorID: "1", TenantID: "t", PlanID: "p"})

	if got := r.Names(); len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "a" {
		t.Fatalf("Names = %+v", got)
	}
	if r.Count("a") != 2 {
		t.Fatalf("Count(a) = %d, want 2", r.Count("a"))
	}
	if r.Count("missing") != 0 {
		t.Fatalf("Count(missing) = %d, want 0", r.Count("missing"))
	}
	if !r.Has("b") {
		t.Fatal("Has(b) deveria ser true")
	}
	if r.Has("missing") {
		t.Fatal("Has(missing) deveria ser false")
	}

	r.Reset()
	if len(r.Events) != 0 || len(r.Names()) != 0 || r.Count("a") != 0 || r.Has("a") {
		t.Fatalf("Reset não esvaziou: events=%d names=%d", len(r.Events), len(r.Names()))
	}
}
