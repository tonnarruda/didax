package notifications

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type correctionRepo struct{ pending []*correction.Submission }

func (*correctionRepo) InsertSubmission(context.Context, *correction.Submission) error { return nil }
func (*correctionRepo) UpdateSubmission(context.Context, *correction.Submission) error { return nil }
func (*correctionRepo) FindSubmissionByID(context.Context, string, string) (*correction.Submission, error) {
	return nil, nil
}
func (r *correctionRepo) ListSubmissions(context.Context, string, string, ports.CorrectionFilter) ([]*correction.Submission, error) {
	return r.pending, nil
}

func TestListIncludesPendingCorrections(t *testing.T) {
	repo := &correctionRepo{pending: []*correction.Submission{{ID: "sub_1"}, {ID: "sub_2"}}}
	items, err := New(nil, repo, &sys.FixedClock{T: time.Now()}).List(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor})
	if err != nil {
		t.Fatalf("List() erro = %v", err)
	}
	if len(items) != 1 || items[0].ID != "pending-corrections" {
		t.Fatalf("items = %#v", items)
	}
}
