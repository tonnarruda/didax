package usage

import (
	"context"
	"strings"
)

// Feature é a funcionalidade do produto que originou uma chamada de IA. É o
// "onde" do painel do backoffice: a rota HTTP marca a funcionalidade no
// contexto e o adaptador de IA registra cada chamada real ao modelo com ela.
type Feature string

const (
	FeaturePlanGenerate  Feature = "plano_gerar"
	FeaturePlanTransform Feature = "plano_revisar"
	FeaturePlanAnnual    Feature = "plano_anual"
	FeaturePlanSequence  Feature = "plano_sequencia"
	FeaturePlanClarify   Feature = "plano_perguntas"
	FeatureQuestions     Feature = "questoes"
	FeatureAssessment    Feature = "prova"
	FeatureMaterial      Feature = "material"
	// FeatureRecovery: atividade de recuperação gerada do diagnóstico (F2-07).
	FeatureRecovery  Feature = "recuperacao"
	FeatureScanGrade Feature = "correcao_scan"
	FeatureOpenGrade Feature = "correcao_aberta"
	// FeatureOpenGradeBatch: correção de uma discursiva para a turma inteira,
	// cobrada por bloco de 10 respostas novas enviadas à IA (P3, RN-P3-27).
	FeatureOpenGradeBatch Feature = "correcao_aberta_lote"
	// FeatureTranscription: leitura da letra do aluno na página de respostas
	// discursivas do caderno, por página (PRD correcao-unificada, RN-U10).
	FeatureTranscription Feature = "correcao_transcricao"
	FeatureFeedback      Feature = "feedback"
	FeatureChat          Feature = "chat"
	// FeatureQuiz é gerar um quiz ao vivo; FeatureQuizEdit, pedir uma mudança
	// no quiz à IA (SPEC-020 QZ-06, QZ-07).
	FeatureQuiz     Feature = "quiz"
	FeatureQuizEdit Feature = "quiz_editar"
	// Letramento (SPEC-023): gerar proposta, transcrever manuscrito e
	// corrigir produção pela rubrica.
	FeatureLiteracyPrompt     Feature = "letramento_proposta"
	FeatureLiteracyTranscribe Feature = "letramento_transcricao"
	FeatureLiteracyEvaluate   Feature = "letramento_correcao"
	// FeatureLiteracyEnem é a correção pela matriz ENEM, separada da produção
	// textual: modelos e custos diferentes (calibração de dez/2026).
	FeatureLiteracyEnem Feature = "letramento_enem"
	// FeatureFluencyMaterial gera texto ou lista de palavras da Fluência Leitora.
	FeatureFluencyMaterial Feature = "fluencia_material"
	// Radar: questões do conjunto de investigação e plano de intervenção, da
	// escola; pré-requisitos entre habilidades, da equipe Didax (sem escola).
	FeatureInvestigation     Feature = "investigacao_questoes"
	FeatureInterventionPlan  Feature = "intervencao_sugestao"
	FeatureSkillPrerequisite Feature = "prerequisitos_sugestao"
	// FeatureUnknown marca chamada feita fora de uma rota marcada (não deveria
	// acontecer; aparece no painel para ser investigada).
	FeatureUnknown Feature = "desconhecida"
)

// Features lista as funcionalidades de IA do produto, sem FeatureUnknown. Toda
// funcionalidade nova entra aqui.
func Features() []Feature {
	return []Feature{
		FeaturePlanGenerate, FeaturePlanTransform, FeaturePlanAnnual, FeaturePlanSequence,
		FeaturePlanClarify, FeatureQuestions, FeatureAssessment, FeatureMaterial, FeatureRecovery,
		FeatureScanGrade, FeatureOpenGrade, FeatureOpenGradeBatch, FeatureTranscription, FeatureFeedback, FeatureChat,
		FeatureQuiz, FeatureQuizEdit, FeatureFluencyMaterial, FeatureInvestigation, FeatureInterventionPlan, FeatureSkillPrerequisite,
	}
}

type callKey struct{}

// Origin é quem e onde originou a chamada: escola, usuário e funcionalidade.
type Origin struct {
	TenantID string
	UserID   string
	Feature  Feature
}

// WithOrigin marca no contexto a escola, o usuário e a funcionalidade da requisição.
func WithOrigin(ctx context.Context, o Origin) context.Context {
	return context.WithValue(ctx, callKey{}, o)
}

// OriginFrom lê a marca de WithOrigin. ok é false fora de uma rota de IA.
func OriginFrom(ctx context.Context) (Origin, bool) {
	o, ok := ctx.Value(callKey{}).(Origin)
	return o, ok
}

// Literacy diz se a funcionalidade é do Letramento, vendido à parte em
// pacotes de correções: o custo dela não pesa contra o valor do contrato.
func (f Feature) Literacy() bool { return strings.HasPrefix(string(f), "letramento_") }
