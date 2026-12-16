package ai

import (
	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// sectionJSONField é o campo do esquema do plano que corresponde à seção.
func sectionJSONField(s lessonplan.Section) (string, bool) {
	switch s {
	case lessonplan.SectionObjectives, lessonplan.SectionSyllabus, lessonplan.SectionMethodology,
		lessonplan.SectionStages, lessonplan.SectionResources, lessonplan.SectionAssessment,
		lessonplan.SectionActivities, lessonplan.SectionHomework, lessonplan.SectionNotes:
		return string(s), true
	}
	return "", false
}

// sectionSchema é o esquema da revisão de uma seção só: o resumo e o campo da
// seção, com a mesma definição do esquema completo.
func sectionSchema(field string) anthropic.ToolInputSchemaParam {
	full := planInputSchema()
	props := full.Properties.(map[string]any)
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"summary": props["summary"],
			field:     props[field],
		},
		Required:    []string{"summary", field},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// sectionMaxTokens é o limite de saída da revisão de uma seção. As etapas são
// a maior seção do plano (roteiro com falas): no maior plano da rodada de QA,
// o plano inteiro saiu com ~7.700 tokens e as etapas são menos da metade.
// As demais seções cabem com folga em 4.096.
func sectionMaxTokens(s lessonplan.Section) int {
	if s == lessonplan.SectionStages {
		return 8192
	}
	return 4096
}
