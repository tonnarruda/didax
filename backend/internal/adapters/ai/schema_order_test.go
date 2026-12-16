package ai

import (
	"encoding/json"
	"strings"
	"testing"
)

// keyOrder devolve as chaves de um objeto JSON na ordem em que aparecem.
func keyOrder(t *testing.T, raw json.RawMessage) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

// QA IA-PROFESSOR A-01/A-02: com strict o modelo escreve na ordem do esquema;
// a ordem alfabética punha activities antes de stages e notes antes de objectives.
func TestOrderedSchemaFollowsRequired(t *testing.T) {
	s := orderedSchema(planGenerateInputSchema())
	raw, err := json.Marshal(s.Properties)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(keyOrder(t, raw), ",")
	want := strings.Join(s.Required, ",")
	if got != want {
		t.Fatalf("ordem das propriedades:\n got %s\nwant %s", got, want)
	}

	var props map[string]json.RawMessage
	if err := json.Unmarshal(raw, &props); err != nil {
		t.Fatal(err)
	}
	var stages struct {
		MinItems int `json:"minItems"`
		Items    struct {
			Properties json.RawMessage `json:"properties"`
		} `json:"items"`
	}
	if err := json.Unmarshal(props["stages"], &stages); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(keyOrder(t, stages.Items.Properties), ","); got != "name,duration_minutes,description,teacher_script,student_action,skills" {
		t.Fatalf("ordem dos campos da etapa: %s", got)
	}
	for _, k := range []string{"objectives", "competencies", "skills", "stages"} {
		var f struct {
			MinItems int `json:"minItems"`
		}
		if err := json.Unmarshal(props[k], &f); err != nil || f.MinItems != 1 {
			t.Fatalf("%s: minItems = %d, quer 1 na geração", k, f.MinItems)
		}
	}
}

// A transformação não exige BNCC: um plano feito à mão pode não ter.
func TestTransformSchemaHasNoMinItems(t *testing.T) {
	raw, err := json.Marshal(orderedSchema(planInputSchema()).Properties)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "minItems") {
		t.Fatal("esquema da transformação não deve ter minItems")
	}
}
