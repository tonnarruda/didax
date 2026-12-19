package reqid

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestValidAndNew(t *testing.T) {
	if id := New(); len(id) != 16 || !Valid(id) {
		t.Fatalf("New() = %q", id)
	}
	for _, bad := range []string{"", strings.Repeat("a", 65), "a b", "<script>", "id\n"} {
		if Valid(bad) {
			t.Errorf("Valid(%q) deveria ser falso", bad)
		}
	}
	if !Valid("render-abc_123.4") {
		t.Error("ID de proxy comum deveria valer")
	}
}

func TestLogHandlerAddsRequestID(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(NewLogHandler(slog.NewJSONHandler(&buf, nil)))
	log.InfoContext(WithID(context.Background(), "abc123"), "oi")
	log.Info("sem contexto")
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if !strings.Contains(lines[0], `"request_id":"abc123"`) || strings.Contains(lines[1], "request_id") {
		t.Fatalf("log = %s", buf.String())
	}
}
