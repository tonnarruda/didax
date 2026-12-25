// Package literacy é a aplicação do módulo Letramento (SPEC-023): rubricas,
// propostas, atividades, produções, fila de correção, revisão e reescrita.
// A porta de entrada (feature flag da escola e licença do professor) fica na
// camada HTTP (literacyReady); aqui ficam as regras de cada operação.
package literacy

import (
	"context"
	"log/slog"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Deps são as dependências do serviço. Repositórios ausentes desligam a
// parte correspondente (erro interno se chamada).
type Deps struct {
	Rubrics ports.LiteracyRubricRepository
	Prompts ports.LiteracyPromptRepository
	AI      ports.LiteracyAI
	Catalog ports.SkillCatalog
	// Classes resolve turmas e alunos (atividades e produções).
	Classes ports.ClassRepository
	// Activities guarda as atividades publicadas (Entrega D).
	Activities ports.LiteracyActivityRepository
	// Notifications é opcional: sem ela, ninguém é avisado.
	Notifications ports.NotificationStore
	Submissions   ports.LiteracySubmissionRepository
	Jobs          ports.LiteracyJobRepository
	Results       ports.LiteracyResultRepository
	// Packs consome a correção do pacote da escola (DIDAX-COM-002); nil = sem cobrança.
	Packs CorrectionCharger
	// Audit registra as mudanças do professor na correção (RV-04); opcional.
	Audit ports.AuditRecorder
	// Blobs guarda as fotos dos manuscritos (Entrega F); opcional.
	Blobs ports.BlobStorage
	// Topics é o banco de temas ENEM (Fase 2); opcional.
	Topics ports.LiteracyTopicRepository
	// Reading, Speech e ReadingAudio são a Fluência Leitora (Fase 3).
	Reading      ports.LiteracyReadingRepository
	Speech       ports.SpeechRecognitionProvider
	ReadingAudio ports.BlobStorage
	// ReadingConfidence são os limites do índice; vazio usa os provisórios.
	ReadingConfidence lit.ConfidencePolicy
	// Interventions são as intervenções pedagógicas (Fase 4); opcional.
	Interventions ports.LiteracyInterventionRepository
	Clock         sys.Clock
	IDs           sys.IDGen
}

// Service é o serviço do Letramento.
type Service struct {
	rubrics    ports.LiteracyRubricRepository
	prompts    ports.LiteracyPromptRepository
	ai         ports.LiteracyAI
	catalog    ports.SkillCatalog
	classes    ports.ClassRepository
	activities ports.LiteracyActivityRepository
	notify     ports.NotificationStore
	subs       ports.LiteracySubmissionRepository
	jobs       ports.LiteracyJobRepository
	results    ports.LiteracyResultRepository
	packs      CorrectionCharger
	audit      ports.AuditRecorder
	blobs      ports.BlobStorage
	topics     ports.LiteracyTopicRepository
	reading    ports.LiteracyReadingRepository
	speech     ports.SpeechRecognitionProvider
	raudio     ports.BlobStorage
	confidence lit.ConfidencePolicy
	interv     ports.LiteracyInterventionRepository
	wake       chan struct{}
	log        *slog.Logger
	clock      sys.Clock
	ids        sys.IDGen
}

// New monta o serviço. Clock e IDs nil usam os do sistema.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = sys.NewClock()
	}
	if d.IDs == nil {
		d.IDs = sys.NewIDGen()
	}
	if d.ReadingConfidence == (lit.ConfidencePolicy{}) {
		d.ReadingConfidence = lit.DefaultConfidencePolicy
	}
	return &Service{rubrics: d.Rubrics, prompts: d.Prompts, ai: d.AI, catalog: d.Catalog, classes: d.Classes,
		activities: d.Activities, notify: d.Notifications, subs: d.Submissions, jobs: d.Jobs, results: d.Results,
		packs: d.Packs, audit: d.Audit, blobs: d.Blobs, topics: d.Topics, reading: d.Reading, speech: d.Speech, raudio: d.ReadingAudio, confidence: d.ReadingConfidence, interv: d.Interventions, wake: make(chan struct{}, 1), clock: d.Clock, ids: d.IDs}
}

// CorrectionCharger consome e devolve correções do pacote do Letramento por
// chave de idempotência (a mesma chave nunca consome duas vezes). Erro com
// código literacy_no_corrections significa "sem pacote": a correção espera.
// Available diz se a escola tem correção, sem consumir (a transcrição da foto
// só roda se a correção que vem depois puder ser paga). part é a parte do
// Letramento (produção textual ou Redação ENEM): só pacote que a cobre paga
// (DIDAX-COM-004 R-04).
type CorrectionCharger interface {
	Charge(ctx context.Context, tenantID, userID, key string, part school.Module) error
	Refund(ctx context.Context, tenantID, key string) error
	Available(ctx context.Context, tenantID string, part school.Module) (bool, error)
}

// SeedDefaults grava as rubricas DIDAX que faltam (idempotente). Roda na
// subida da API.
func (s *Service) SeedDefaults(ctx context.Context) error {
	if err := s.rubrics.SeedRubrics(ctx, lit.DefaultRubrics(s.clock.Now())); err != nil {
		return err
	}
	if s.topics != nil {
		if err := s.topics.SeedTopics(ctx, lit.DefaultTopics(s.clock.Now())); err != nil {
			return err
		}
	}
	if s.reading != nil {
		return s.reading.SeedReadingTexts(ctx, lit.DefaultReadingTexts(s.clock.Now()))
	}
	return nil
}

func canView(actor lessonplan.Actor) error {
	if actor.Role == lessonplan.RoleStudent || actor.Role == lessonplan.RoleGuardian || !access.Allows(actor, access.Literacy, access.View) {
		return lessonplan.Forbidden("sem permissão para ver o Letramento")
	}
	return nil
}

func canManage(actor lessonplan.Actor) error {
	if !access.Allows(actor, access.Literacy, access.Manage) {
		return lessonplan.Forbidden("sem permissão para alterar o Letramento")
	}
	return nil
}

// WithPacks liga o consumo do pacote de correções (criado depois do serviço no main).
func (s *Service) WithPacks(c CorrectionCharger) *Service {
	s.packs = c
	return s
}
