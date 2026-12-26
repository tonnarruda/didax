package fluency

import (
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// ThresholdVersion é a tabela de limiares publicada e imutável da escola.
type ThresholdVersion struct {
	VersionID   string     `json:"version_id" bson:"_id"`
	TenantID    string     `json:"tenant_id" bson:"tenant_id"`
	Version     int        `json:"version" bson:"version"`
	Values      Thresholds `json:"values" bson:"values"`
	PublishedAt time.Time  `json:"published_at" bson:"published_at"`
}

// NewThresholdVersion valida e congela uma tabela de limiares.
func NewThresholdVersion(id, tenantID string, version int, values Thresholds, now time.Time) (*ThresholdVersion, error) {
	if id == "" || tenantID == "" || version < 1 {
		return nil, lessonplan.Invalid("tabela de limiares sem identificação", lessonplan.FieldError{Field: "version_id", Reason: "required"})
	}
	if values.MinSNRDB == 0 {
		values.MinSNRDB = 15
	}
	if err := values.Validate(); err != nil {
		return nil, err
	}
	return &ThresholdVersion{
		VersionID: id, TenantID: tenantID, Version: version,
		Values: cloneThresholds(values), PublishedAt: now,
	}, nil
}

// Mutate recusa alteração de versão já publicada.
func (v *ThresholdVersion) Mutate(Thresholds) error {
	return lessonplan.Conflict("versão de limiares publicada é imutável")
}

// Validate confere faixas, taxas e metas de PCPM do 1º ao 5º ano.
func (th Thresholds) Validate() error {
	if th.PreReaderAccuracy <= 0 || th.PreReaderAccuracy > 100 {
		return lessonplan.Invalid("precisão de pré-leitor inválida", lessonplan.FieldError{Field: "pre_reader_accuracy", Reason: "invalid"})
	}
	if th.BeginnerAccuracyMax < th.PreReaderAccuracy || th.DevelopingAccuracyMax < th.BeginnerAccuracyMax || th.FluentAccuracy < th.DevelopingAccuracyMax || th.FluentAccuracy > 100 {
		return lessonplan.Invalid("faixas de precisão fora de ordem", lessonplan.FieldError{Field: "fluent_accuracy", Reason: "invalid"})
	}
	if th.MinCompleteSentences < 1 {
		return lessonplan.Invalid("cobertura mínima inválida", lessonplan.FieldError{Field: "min_complete_sentences", Reason: "invalid"})
	}
	if th.CriticalOmissionRate <= 0 || th.CriticalOmissionRate > 1 || th.HighSyllabification <= 0 || th.HighSyllabification > 1 || th.LowConfidence <= 0 || th.LowConfidence > 1 {
		return lessonplan.Invalid("taxas de limiar inválidas", lessonplan.FieldError{Field: "critical_omission_rate", Reason: "invalid"})
	}
	for grade := 1; grade <= 5; grade++ {
		if th.PCPMGoalByGrade[grade] <= 0 {
			return lessonplan.Invalid("meta de PCPM obrigatória do 1º ao 5º ano", lessonplan.FieldError{Field: "pcpm_goal_by_grade", Reason: "required"})
		}
	}
	if th.MinSNRDB < 0 {
		return lessonplan.Invalid("limiar de SNR inválido", lessonplan.FieldError{Field: "min_snr_db", Reason: "invalid"})
	}
	return nil
}

func cloneThresholds(th Thresholds) Thresholds {
	out := th
	out.PCPMGoalByGrade = map[int]float64{}
	for k, v := range th.PCPMGoalByGrade {
		out.PCPMGoalByGrade[k] = v
	}
	if th.ErrorRulesByGrade != nil {
		out.ErrorRulesByGrade = map[int]ErrorRules{}
		for k, v := range th.ErrorRulesByGrade {
			out.ErrorRulesByGrade[k] = v
		}
	}
	return out
}
