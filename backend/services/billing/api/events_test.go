package api

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestSubscriptionUpdatedJSONShape(t *testing.T) {
	b, err := json.Marshal(SubscriptionUpdated{SchoolID: "s1", PlanCode: "PADRAO", Status: StatusSuspended, TeacherSeats: 12, AIMonthlyCredits: 720})
	want := `{"schoolId":"s1","planCode":"PADRAO","status":"SUSPENDED","teacherSeats":12,"aiMonthlyCredits":720}`
	if err != nil || string(b) != want {
		t.Fatalf("%s %v", b, err)
	}
	if TopicSubscriptionUpdated.Name != "SubscriptionUpdated" {
		t.Fatal("nome do tópico")
	}
}

// O documento cita o evento, cada campo e cada status.
func TestContractsDocumentMatchesCode(t *testing.T) {
	b, err := os.ReadFile("../../../../specs/contracts/events.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	start := strings.Index(doc, "## SubscriptionUpdated\n")
	if start < 0 {
		t.Fatal("seção SubscriptionUpdated ausente")
	}
	section := doc[start+3:]
	if next := strings.Index(section, "\n## "); next >= 0 {
		section = section[:next]
	}
	rt := reflect.TypeOf(SubscriptionUpdated{})
	for i := range rt.NumField() {
		tag := strings.Split(rt.Field(i).Tag.Get("json"), ",")[0]
		if !strings.Contains(section, "| `"+tag+"` |") {
			t.Errorf("campo %q fora do documento", tag)
		}
	}
	for _, st := range []string{StatusActive, StatusPastDue, StatusSuspended, StatusCanceled} {
		if !strings.Contains(section, "`"+st+"`") {
			t.Errorf("status %q fora do documento", st)
		}
	}
	if strings.Contains(section, "TRIALING") {
		t.Error("TRIALING não existe mais (D-18)")
	}
}
