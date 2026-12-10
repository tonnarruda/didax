// Package fluency orquestra tarefas e tentativas de fluência de leitura.
package fluency

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	domain "github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia fluência de leitura.
type Service struct {
	repo    ports.FluencyRepository
	classes ports.ClassRepository
	storage ports.BlobStorage
	stt     ports.SpeechTranscriber
	ai      ports.FluencyAI
	clock   sys.Clock
	ids     sys.IDGen
	letr    LetramentoGate
}

// LetramentoGate diz se o professor tem o Letramento, quando o contrato
// cobre só parte dos professores (app/letramento).
type LetramentoGate interface {
	Allowed(ctx context.Context, tenantID, userID string) (bool, error)
}

// WithLetramento liga o limite de professores com Letramento. Sem ele,
// todo professor cria e publica, como antes.
func (s *Service) WithLetramento(g LetramentoGate) *Service {
	s.letr = g
	return s
}

// checkLetramento: professor fora dos escolhidos não cria nem publica.
func (s *Service) checkLetramento(ctx context.Context, actor lessonplan.Actor) error {
	if s.letr == nil {
		return nil
	}
	ok, err := s.letr.Allowed(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return err
	}
	if !ok {
		return lessonplan.Forbidden("o Letramento não foi liberado para você: peça à coordenação ou à direção")
	}
	return nil
}

// New monta o serviço.
func New(
	repo ports.FluencyRepository,
	classes ports.ClassRepository,
	storage ports.BlobStorage,
	stt ports.SpeechTranscriber,
	ai ports.FluencyAI,
	clock sys.Clock,
	ids sys.IDGen,
) *Service {
	return &Service{repo: repo, classes: classes, storage: storage, stt: stt, ai: ai, clock: clock, ids: ids}
}

// CreateInput é o input de criação.
type CreateInput = domain.Input

// Create cria uma tarefa em rascunho.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in CreateInput) (*domain.Task, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Fluency, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar tarefas de fluência")
	}
	if err := s.checkLetramento(ctx, actor); err != nil {
		return nil, err
	}
	task, err := domain.New(s.ids.NewID("flu"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertFluencyTask(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Publish publica a tarefa.
func (s *Service) Publish(ctx context.Context, actor lessonplan.Actor, id string) (*domain.Task, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Fluency, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem publicar tarefas de fluência")
	}
	if err := s.checkLetramento(ctx, actor); err != nil {
		return nil, err
	}
	task, err := s.loadTask(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Fluency, access.Manage, task.OwnerID) {
		return nil, lessonplan.Forbidden("apenas o dono pode publicar")
	}
	if err := task.Publish(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateFluencyTask(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Get devolve uma tarefa visível ao ator.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*domain.Task, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	return s.loadTask(ctx, actor, id)
}

// List lista tarefas visíveis.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ports.FluencyTaskFilter) ([]*domain.Task, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		filter.Status = domain.StatusPublished
		all, err := s.repo.ListFluencyTasks(ctx, actor.TenantID, "", filter)
		if err != nil {
			return nil, err
		}
		classIDs, err := s.studentClassIDs(ctx, actor)
		if err != nil {
			return nil, err
		}
		out := make([]*domain.Task, 0)
		for _, t := range all {
			if hasOverlap(t.ClassIDs, classIDs) {
				out = append(out, t)
			}
		}
		return out, nil
	}
	owner := access.ListOwner(actor, access.Fluency)
	list, err := s.repo.ListFluencyTasks(ctx, actor.TenantID, owner, filter)
	if err != nil {
		return nil, err
	}
	return access.InScope(actor, list, func(a lessonplan.Actor, v *domain.Task) bool { return a.SeesOwner(v.OwnerID) }), nil
}

// SubmitInput é o envio do aluno (sempre áudio).
type SubmitInput struct {
	TaskID      string
	ClassID     string
	Audio       []byte
	ContentType string
}

// Submit recebe o áudio do aluno, transcreve e pontua.
func (s *Service) Submit(ctx context.Context, actor lessonplan.Actor, in SubmitInput) (*domain.Attempt, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.IsStudent(actor) {
		return nil, lessonplan.Forbidden("apenas alunos podem enviar leitura")
	}
	task, err := s.repo.FindFluencyTaskByID(ctx, actor.TenantID, strings.TrimSpace(in.TaskID))
	if err != nil {
		return nil, err
	}
	if task.Status != domain.StatusPublished {
		return nil, lessonplan.NotFound("tarefa não encontrada")
	}
	classIDs, err := s.studentClassIDs(ctx, actor)
	if err != nil {
		return nil, err
	}
	if !hasOverlap(task.ClassIDs, classIDs) {
		return nil, lessonplan.NotFound("tarefa não encontrada")
	}
	// Turma ausente ou que não é do aluno: usa a que ele tem em comum com a
	// tarefa (A2).
	classID := strings.TrimSpace(in.ClassID)
	if classID == "" || !contains(classIDs, classID) || !contains(task.ClassIDs, classID) {
		classID = ""
		for _, id := range task.ClassIDs {
			if contains(classIDs, id) {
				classID = id
				break
			}
		}
	}
	if classID == "" || !contains(classIDs, classID) || !contains(task.ClassIDs, classID) {
		return nil, lessonplan.NotFound("tarefa não encontrada")
	}

	existing, err := s.repo.ListFluencyAttempts(ctx, actor.TenantID, ports.FluencyAttemptFilter{
		TaskID: task.ID, StudentID: actor.UserID,
	})
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return nil, lessonplan.Conflict("você já enviou esta tarefa")
	}
	if len(in.Audio) == 0 {
		return nil, lessonplan.Invalid("áudio obrigatório", lessonplan.FieldError{Field: "audio", Reason: "required"})
	}

	attemptID := s.ids.NewID("fla")
	if s.storage == nil {
		return nil, lessonplan.Internal("storage de áudio indisponível", nil)
	}
	audioKey := fmt.Sprintf("%s/%s/%s", actor.TenantID, task.ID, attemptID)
	ct := in.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	if err := s.storage.Put(ctx, audioKey, in.Audio, ct); err != nil {
		return nil, lessonplan.Internal("falha ao gravar áudio", err)
	}
	// Áudio de menor só fica guardado se virar tentativa. Se a transcrição ou
	// a IA falharem, o arquivo ficava órfão por 90 dias (M11).
	committed := false
	defer func() {
		if !committed {
			_ = s.storage.Delete(context.WithoutCancel(ctx), audioKey)
		}
	}()

	if s.stt == nil {
		return nil, lessonplan.Internal("transcrição indisponível", nil)
	}
	transcript, err := s.stt.Transcribe(ctx, in.Audio, "pt-BR")
	if err != nil {
		return nil, lessonplan.Internal("falha na transcrição", err)
	}

	name := strings.TrimSpace(actor.Name)
	if name == "" {
		name = actor.UserID
	}
	now := s.clock.Now()
	attempt := &domain.Attempt{
		ID: attemptID, TenantID: actor.TenantID, TaskID: task.ID, ClassID: classID,
		StudentID: actor.UserID, StudentName: name, OwnerID: task.OwnerID,
		AudioKey: audioKey, Transcript: transcript, Status: domain.AttemptPending,
		CreatedAt: now, UpdatedAt: now,
	}

	if s.ai == nil {
		return nil, lessonplan.Internal("IA de fluência indisponível", nil)
	}
	result, err := s.ai.ScoreFluency(ctx, ports.FluencyScoreInput{
		Modality: task.Modality, Reference: task.ReferenceText(),
		Transcript: transcript, Grade: task.Grade,
	})
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	if err := attempt.ApplyScore(result, now); err != nil {
		return nil, err
	}
	if err := s.repo.InsertFluencyAttempt(ctx, attempt); err != nil {
		return nil, err
	}
	committed = true
	return attempt, nil
}

// ListAttempts lista tentativas (aluno: próprias; professor: das suas tarefas).
func (s *Service) ListAttempts(ctx context.Context, actor lessonplan.Actor, filter ports.FluencyAttemptFilter) ([]*domain.Attempt, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		filter.StudentID = actor.UserID
		return s.repo.ListFluencyAttempts(ctx, actor.TenantID, filter)
	}
	items, err := s.repo.ListFluencyAttempts(ctx, actor.TenantID, filter)
	if err != nil {
		return nil, err
	}
	out := make([]*domain.Attempt, 0)
	for _, a := range items {
		if access.AllowsOn(actor, access.Fluency, access.View, a.OwnerID) {
			out = append(out, a)
		}
	}
	return out, nil
}

// GetAttempt busca uma tentativa visível.
func (s *Service) GetAttempt(ctx context.Context, actor lessonplan.Actor, id string) (*domain.Attempt, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	a, err := s.repo.FindFluencyAttemptByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		if a.StudentID != actor.UserID {
			return nil, lessonplan.NotFound("tentativa não encontrada")
		}
		return a, nil
	}
	if !access.AllowsOn(actor, access.Fluency, access.View, a.OwnerID) {
		return nil, lessonplan.NotFound("tentativa não encontrada")
	}
	return a, nil
}

// GetAudio devolve o áudio de uma tentativa visível.
func (s *Service) GetAudio(ctx context.Context, actor lessonplan.Actor, attemptID string) ([]byte, string, error) {
	a, err := s.GetAttempt(ctx, actor, attemptID)
	if err != nil {
		return nil, "", err
	}
	if a.AudioKey == "" || s.storage == nil {
		return nil, "", lessonplan.NotFound("áudio não encontrado")
	}
	data, ct, err := s.storage.Get(ctx, a.AudioKey)
	if err != nil {
		return nil, "", lessonplan.NotFound("áudio não encontrado")
	}
	return data, ct, nil
}

// ClearAudioKeys zera AudioKey das tentativas cujos blobs foram purgados.
func (s *Service) ClearAudioKeys(ctx context.Context, keys []string) (int, error) {
	n := 0
	now := s.clock.Now()
	for _, key := range keys {
		tenant, attemptID, ok := parseFluencyAudioKey(key)
		if !ok {
			continue
		}
		a, err := s.repo.FindFluencyAttemptByID(ctx, tenant, attemptID)
		if err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
				continue
			}
			return n, err
		}
		if a.AudioKey != key {
			continue
		}
		a.AudioKey = ""
		a.UpdatedAt = now
		if err := s.repo.UpdateFluencyAttempt(ctx, a); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func parseFluencyAudioKey(key string) (tenant, attemptID string, ok bool) {
	parts := strings.Split(strings.TrimSpace(key), "/")
	if len(parts) < 3 || parts[0] == "" || parts[len(parts)-1] == "" {
		return "", "", false
	}
	return parts[0], parts[len(parts)-1], true
}

func (s *Service) loadTask(ctx context.Context, actor lessonplan.Actor, id string) (*domain.Task, error) {
	task, err := s.repo.FindFluencyTaskByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		if task.Status != domain.StatusPublished {
			return nil, lessonplan.NotFound("tarefa não encontrada")
		}
		classIDs, err := s.studentClassIDs(ctx, actor)
		if err != nil {
			return nil, err
		}
		if !hasOverlap(task.ClassIDs, classIDs) {
			return nil, lessonplan.NotFound("tarefa não encontrada")
		}
		return task, nil
	}
	if !access.AllowsOn(actor, access.Fluency, access.View, task.OwnerID) {
		return nil, lessonplan.NotFound("tarefa não encontrada")
	}
	return task, nil
}

func (s *Service) studentClassIDs(ctx context.Context, actor lessonplan.Actor) ([]string, error) {
	if s.classes == nil {
		return nil, nil
	}
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for _, c := range all {
		if c.HasStudent(actor.UserID) {
			ids = append(ids, c.ID)
		}
	}
	return ids, nil
}

func hasOverlap(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(b))
	for _, id := range b {
		set[id] = struct{}{}
	}
	for _, id := range a {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}

func contains(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}
