package api

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// O JSON tem exatamente os campos do contrato (specs/contracts/events.md).
func TestEventJSONShape(t *testing.T) {
	cases := map[string]struct {
		v    any
		want string
	}{
		"SchoolCreated": {SchoolCreated{SchoolID: "s1", SchoolName: "Escola Azul", CreatedByUserID: "u1", InitialAcademicYear: 2027, TeacherSeats: 10, PlanCode: "PADRAO", AIMonthlyCredits: 600},
			`{"schoolId":"s1","schoolName":"Escola Azul","createdByUserId":"u1","initialAcademicYear":2027,"teacherSeats":10,"planCode":"PADRAO","aiMonthlyCredits":600}`},
		"ClassGroupSubjectsUpdated": {ClassGroupSubjectsUpdated{SchoolID: "s1", ClassGroupID: "c1", ActiveSubjectIDs: []string{"a", "b"}},
			`{"schoolId":"s1","classGroupId":"c1","activeSubjectIds":["a","b"]}`},
	}
	for name, c := range cases {
		b, err := json.Marshal(c.v)
		if err != nil || string(b) != c.want {
			t.Errorf("%s: %s %v\nquero %s", name, b, err, c.want)
		}
	}
	if TopicSchoolCreated.Name != "SchoolCreated" || TopicClassGroupSubjectsUpdated.Name != "ClassGroupSubjectsUpdated" {
		t.Fatal("nomes dos tópicos")
	}
}

// O evento passa pelo bus tipado e chega íntegro.
func TestSchoolCreatedThroughBus(t *testing.T) {
	bus := events.NewMemoryBus(sys.NewFixedClock(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)))
	var got events.Envelope[SchoolCreated]
	events.Subscribe(bus, TopicSchoolCreated, "teste", func(_ context.Context, ev events.Envelope[SchoolCreated]) error {
		got = ev
		return nil
	})
	in := SchoolCreated{SchoolID: "s1", SchoolName: "Escola Azul", CreatedByUserID: "u1", InitialAcademicYear: 2027, TeacherSeats: 10, PlanCode: "PADRAO", AIMonthlyCredits: 600}
	if err := events.Publish(context.Background(), bus, TopicSchoolCreated, "e1", in); err != nil {
		t.Fatal(err)
	}
	if got.Payload != in || got.Type != "SchoolCreated" || got.EventID != "e1" {
		t.Fatalf("recebido %+v", got)
	}
}

// O documento de contratos cita cada evento e cada campo do código (o doc não descola).
func TestContractsDocumentMatchesCode(t *testing.T) {
	checkDoc(t, map[string]any{"SchoolCreated": SchoolCreated{}, "ClassGroupSubjectsUpdated": ClassGroupSubjectsUpdated{}})
}

func checkDoc(t *testing.T, types map[string]any) {
	t.Helper()
	b, err := os.ReadFile("../../../../specs/contracts/events.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for name, v := range types {
		start := strings.Index(doc, "## "+name+"\n")
		if start < 0 {
			t.Errorf("seção %q ausente do documento", name)
			continue
		}
		section := doc[start+3:]
		if next := strings.Index(section, "\n## "); next >= 0 {
			section = section[:next]
		}
		rt := reflect.TypeOf(v)
		for i := range rt.NumField() {
			tag := strings.Split(rt.Field(i).Tag.Get("json"), ",")[0]
			if !strings.Contains(section, "| `"+tag+"` |") {
				t.Errorf("%s: campo %q fora do documento", name, tag)
			}
		}
	}
}
