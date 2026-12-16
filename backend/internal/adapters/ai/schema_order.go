package ai

import (
	"bytes"
	"encoding/json"
	"sort"

	"github.com/anthropics/anthropic-sdk-go"
)

// Com strict tool use o modelo escreve os campos na ordem em que o esquema os
// lista. Um map do Go serializa em ordem alfabética: no plano de aula o modelo
// era obrigado a escrever "activities" antes de "stages" e "notes" antes de
// "objectives", e devolvia atividades que só copiavam o título das etapas,
// objetivos vazios ou um esqueleto de "placeholder" (QA IA-PROFESSOR A-01 e
// A-02). orderedSchema reescreve cada "properties" na ordem do "required" do
// mesmo objeto, que é escrita na ordem pedagógica; propriedades fora do
// required vão no fim, em ordem alfabética.

// orderedProps é um objeto JSON que preserva a ordem das chaves.
type orderedProps struct {
	keys []string
	vals map[string]any
}

func (o orderedProps) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		vb, err := json.Marshal(o.vals[k])
		if err != nil {
			return nil, err
		}
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// orderedSchema devolve uma cópia do esquema com as propriedades de todo
// objeto, em qualquer nível, na ordem do seu required.
func orderedSchema(s anthropic.ToolInputSchemaParam) anthropic.ToolInputSchemaParam {
	if props, ok := s.Properties.(map[string]any); ok {
		s.Properties = orderProps(props, s.Required)
	}
	return s
}

func orderProps(props map[string]any, required []string) orderedProps {
	out := orderedProps{vals: make(map[string]any, len(props))}
	seen := make(map[string]bool, len(props))
	for _, k := range required {
		if v, ok := props[k]; ok && !seen[k] {
			out.keys = append(out.keys, k)
			out.vals[k] = orderNode(v)
			seen[k] = true
		}
	}
	rest := make([]string, 0, len(props))
	for k := range props {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		out.keys = append(out.keys, k)
		out.vals[k] = orderNode(props[k])
	}
	return out
}

// orderNode desce pelo esquema: objetos com "properties" e itens de arrays.
func orderNode(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	cp := make(map[string]any, len(m))
	for k, val := range m {
		cp[k] = val
	}
	if items, ok := cp["items"]; ok {
		cp["items"] = orderNode(items)
	}
	if props, ok := cp["properties"].(map[string]any); ok {
		cp["properties"] = orderProps(props, stringsOf(cp["required"]))
	}
	return cp
}

func stringsOf(v any) []string {
	switch r := v.(type) {
	case []string:
		return r
	case []any:
		out := make([]string, 0, len(r))
		for _, x := range r {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
