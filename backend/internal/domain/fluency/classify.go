package fluency

// Tier é uma das 4 faixas do PRD §5.4.
type Tier string

const (
	TierPreLeitor               Tier = "pre_leitor"
	TierLeitorIniciante         Tier = "leitor_iniciante"
	TierLeitorEmDesenvolvimento Tier = "leitor_em_desenvolvimento"
	TierLeitorFluente           Tier = "leitor_fluente"
)

// Thresholds são os limiares configuráveis por rede.
type Thresholds struct {
	PreReaderAccuracy     float64            `json:"pre_reader_accuracy" bson:"pre_reader_accuracy"`
	BeginnerAccuracyMax   float64            `json:"beginner_accuracy_max" bson:"beginner_accuracy_max"`
	DevelopingAccuracyMax float64            `json:"developing_accuracy_max" bson:"developing_accuracy_max"`
	FluentAccuracy        float64            `json:"fluent_accuracy" bson:"fluent_accuracy"`
	MinCompleteSentences  int                `json:"min_complete_sentences" bson:"min_complete_sentences"`
	CriticalOmissionRate  float64            `json:"critical_omission_rate" bson:"critical_omission_rate"`
	HighSyllabification   float64            `json:"high_syllabification" bson:"high_syllabification"`
	LowConfidence         float64            `json:"low_confidence" bson:"low_confidence"`
	PCPMGoalByGrade       map[int]float64    `json:"pcpm_goal_by_grade" bson:"pcpm_goal_by_grade"`
	MinSNRDB              float64            `json:"min_snr_db" bson:"min_snr_db"`
	ErrorRulesByGrade     map[int]ErrorRules `json:"error_rules_by_grade,omitempty" bson:"error_rules_by_grade,omitempty"`
}

// RulesFor devolve a regra de erro do ano; sem tabela, repetição e silabação ficam de fora.
func (th Thresholds) RulesFor(grade int) ErrorRules {
	if r, ok := th.ErrorRulesByGrade[grade]; ok {
		return r
	}
	return DefaultErrorRules()
}

// DefaultThresholds são os valores v1 do PRD. Metas de PCPM por ano são
// premissa até a rede publicar a tabela.
func DefaultThresholds() Thresholds {
	return Thresholds{
		PreReaderAccuracy:     70,
		BeginnerAccuracyMax:   89,
		DevelopingAccuracyMax: 94,
		FluentAccuracy:        95,
		MinCompleteSentences:  2,
		CriticalOmissionRate:  0.3,
		HighSyllabification:   0.25,
		LowConfidence:         0.6,
		PCPMGoalByGrade:       map[int]float64{1: 20, 2: 40, 3: 60, 4: 80, 5: 100},
		MinSNRDB:              15,
	}
}

// ClassifyInput reúne as evidências da classificação.
type ClassifyInput struct {
	Grade               int
	AccuracyPct         float64
	PCPM                float64
	Prosody             int
	CompleteSentences   int
	TextSentences       int
	OmissionRate        float64
	SyllabificationRate float64
	AIConfidence        float64
	NeedsPriorityReview bool
	WordList            bool
}

// Classification é a faixa sugerida e a faixa que vale.
type Classification struct {
	SuggestedTier       Tier `json:"suggested_tier"`
	NeedsPriorityReview bool `json:"needs_priority_review"`
	Tier                Tier `json:"tier"`
}

// DecidedTier devolve a faixa que vale: a do professor, quando houver, senão a sugerida.
func (c Classification) DecidedTier() Tier {
	if c.Tier != "" {
		return c.Tier
	}
	return c.SuggestedTier
}

// ValidTier diz se a faixa está entre as quatro do módulo.
func ValidTier(tier Tier) bool {
	switch tier {
	case TierPreLeitor, TierLeitorIniciante, TierLeitorEmDesenvolvimento, TierLeitorFluente:
		return true
	default:
		return false
	}
}

// TeacherChose diz se a faixa final já difere da sugestão.
func (c Classification) TeacherChose() bool {
	return c.Tier != "" && c.SuggestedTier != "" && c.Tier != c.SuggestedTier
}

// Classify aplica a precedência do PRD §5.4, com cobertura relativa ao texto pedido.
func Classify(in ClassifyInput, th Thresholds) Classification {
	if in.WordList {
		return classifyWordList(in, th)
	}
	out := Classification{NeedsPriorityReview: in.NeedsPriorityReview}
	if coverageBlocksPreReader(in, th) || in.AccuracyPct < th.PreReaderAccuracy || in.OmissionRate >= th.CriticalOmissionRate {
		out.SuggestedTier, out.Tier = TierPreLeitor, TierPreLeitor
		return out
	}
	if in.AIConfidence > 0 && in.AIConfidence < th.LowConfidence {
		out.SuggestedTier, out.Tier = TierLeitorEmDesenvolvimento, TierLeitorEmDesenvolvimento
		out.NeedsPriorityReview = true
		return out
	}
	early := in.Grade == 1 || in.Grade == 2
	if in.AccuracyPct <= th.BeginnerAccuracyMax || (early && in.SyllabificationRate >= th.HighSyllabification) {
		out.SuggestedTier, out.Tier = TierLeitorIniciante, TierLeitorIniciante
		return out
	}
	goal := th.PCPMGoalByGrade[in.Grade]
	fluent := in.AccuracyPct >= th.FluentAccuracy && in.PCPM >= goal && in.Prosody >= 3 && !in.NeedsPriorityReview
	if fluent {
		out.SuggestedTier, out.Tier = TierLeitorFluente, TierLeitorFluente
		return out
	}
	out.SuggestedTier, out.Tier = TierLeitorEmDesenvolvimento, TierLeitorEmDesenvolvimento
	return out
}

// coverageBlocksPreReader exige as frases do texto pedido, até o mínimo da tabela.
// No 5º ano a cobertura curta não trava em pré-leitor.
func coverageBlocksPreReader(in ClassifyInput, th Thresholds) bool {
	if in.Grade == 5 {
		return false
	}
	required := th.MinCompleteSentences
	if in.TextSentences > 0 && in.TextSentences < required {
		required = in.TextSentences
	}
	return in.CompleteSentences < required
}

func classifyWordList(in ClassifyInput, th Thresholds) Classification {
	out := Classification{NeedsPriorityReview: in.NeedsPriorityReview}
	if in.AccuracyPct < th.PreReaderAccuracy || in.OmissionRate >= th.CriticalOmissionRate {
		out.SuggestedTier, out.Tier = TierPreLeitor, TierPreLeitor
		return out
	}
	if in.AIConfidence > 0 && in.AIConfidence < th.LowConfidence {
		out.SuggestedTier, out.Tier = TierLeitorEmDesenvolvimento, TierLeitorEmDesenvolvimento
		out.NeedsPriorityReview = true
		return out
	}
	early := in.Grade == 1 || in.Grade == 2
	if in.AccuracyPct <= th.BeginnerAccuracyMax || (early && in.SyllabificationRate >= th.HighSyllabification) {
		out.SuggestedTier, out.Tier = TierLeitorIniciante, TierLeitorIniciante
		return out
	}
	if in.AccuracyPct >= th.FluentAccuracy && !in.NeedsPriorityReview {
		out.SuggestedTier, out.Tier = TierLeitorFluente, TierLeitorFluente
		return out
	}
	out.SuggestedTier, out.Tier = TierLeitorEmDesenvolvimento, TierLeitorEmDesenvolvimento
	return out
}
