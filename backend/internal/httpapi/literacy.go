package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Letramento · Produção Textual (SPEC-023). As rotas ficam sob /v1/literacy
// com o dono ownFluencia (LF-01, LF-02); este arquivo guarda o que é comum a
// todas elas.

// literacyReady é a porta de toda rota da Produção Textual, depois do
// módulo, que o dono da rota já conferiu (403 module_disabled):
//  1. feature flag da escola desligada → 403 literacy_writing_disabled (D-07);
//  2. professor fora dos escolhidos do contrato → 403 letramento_not_allowed
//     (LF-04). Aluno, coordenação, direção e administração não contam.
func (s *Server) literacyReady(w http.ResponseWriter, r *http.Request) bool {
	if s.letramento == nil {
		s.writeError(w, r, lessonplan.Internal("letramento indisponível", nil))
		return false
	}
	if err := s.letramento.RequireWriting(r.Context(), actorFrom(r.Context())); err != nil {
		s.writeError(w, r, err)
		return false
	}
	return true
}

// registerLiteracyRoutes registra as rotas da Produção Textual, todas com o
// dono ownFluencia (o módulo Letramento) e entrando por literacyReady.
func (s *Server) registerLiteracyRoutes(mux *http.ServeMux) {
	s.route(mux, "GET /v1/literacy/rubrics", ownFluencia, s.literacyHandler(s.listLiteracyRubrics))
	s.route(mux, "POST /v1/literacy/rubrics", ownFluencia, s.literacyHandler(s.createLiteracyRubric))
	s.route(mux, "GET /v1/literacy/rubrics/{id}", ownFluencia, s.literacyHandler(s.getLiteracyRubric))
	s.route(mux, "POST /v1/literacy/rubrics/{id}/versions", ownFluencia, s.literacyHandler(s.versionLiteracyRubric))
	s.route(mux, "POST /v1/literacy/rubrics/{id}/duplicate", ownFluencia, s.literacyHandler(s.duplicateLiteracyRubric))
	// Propostas (Entrega C).
	s.route(mux, "GET /v1/literacy/writing/prompts", ownFluencia, s.literacyHandler(s.listWritingPrompts))
	s.route(mux, "POST /v1/literacy/writing/prompts", ownFluencia, s.literacyHandler(s.createWritingPrompt))
	s.route(mux, "POST /v1/literacy/writing/prompts/generate", ownFluencia, s.literacyHandler(s.limitAI(usage.FeatureLiteracyPrompt, s.generateWritingPrompt)))
	s.route(mux, "GET /v1/literacy/writing/prompts/{id}", ownFluencia, s.literacyHandler(s.getWritingPrompt))
	s.route(mux, "PUT /v1/literacy/writing/prompts/{id}", ownFluencia, s.literacyHandler(s.updateWritingPrompt))
	s.route(mux, "POST /v1/literacy/writing/prompts/{id}/approve", ownFluencia, s.literacyHandler(s.approveWritingPrompt))
	s.route(mux, "POST /v1/literacy/writing/prompts/{id}/copy", ownFluencia, s.literacyHandler(s.copyWritingPrompt))
	s.route(mux, "POST /v1/literacy/writing/prompts/{id}/archive", ownFluencia, s.literacyHandler(s.archiveWritingPrompt))
	// Atividades (Entrega D).
	s.route(mux, "POST /v1/literacy/activities", ownFluencia, s.literacyHandler(s.createLiteracyActivity))
	s.route(mux, "GET /v1/literacy/activities", ownFluencia, s.literacyHandler(s.listLiteracyActivities))
	s.route(mux, "GET /v1/literacy/activities/{id}", ownFluencia, s.literacyHandler(s.getLiteracyActivity))
	s.route(mux, "POST /v1/literacy/activities/{id}/publish", ownFluencia, s.literacyHandler(s.publishLiteracyActivity))
	s.route(mux, "POST /v1/literacy/activities/{id}/close", ownFluencia, s.literacyHandler(s.closeLiteracyActivity))
	// Produções (Entregas E, F e J).
	s.route(mux, "POST /v1/literacy/writing/submissions", ownFluencia, s.literacyHandler(s.openWritingSubmission))
	s.route(mux, "GET /v1/literacy/writing/submissions", ownFluencia, s.literacyHandler(s.listWritingSubmissions))
	s.route(mux, "GET /v1/literacy/writing/submissions/{id}", ownFluencia, s.literacyHandler(s.getWritingSubmission))
	s.route(mux, "PUT /v1/literacy/writing/submissions/{id}/draft", ownFluencia, s.literacyHandler(s.saveWritingDraft))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/submit", ownFluencia, s.literacyHandler(s.submissionAction(func(s *Server, r *http.Request) (*lit.Submission, error) {
		return s.literacy.Submit(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	})))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/rewrite", ownFluencia, s.literacyHandler(s.submissionAction(func(s *Server, r *http.Request) (*lit.Submission, error) {
		return s.literacy.StartRewrite(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	})))
	// Tentar de novo e Corrigir com IA consomem o pacote de correções ao enfileirar.
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/retry", ownFluencia, s.literacyHandler((s.submissionAction(func(s *Server, r *http.Request) (*lit.Submission, error) {
		return s.literacy.RetrySubmission(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	}))))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/leave", ownFluencia, s.literacyHandler(s.leaveWritingSubmission))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/presence", ownFluencia, s.literacyHandler(s.touchWritingSubmission))
	s.route(mux, "POST /v1/literacy/writing/submissions/correct", ownFluencia, s.literacyHandler(s.correctWithAI))
	// Saldo do pacote de correções: só a gestão vê (DIDAX-COM-002).
	s.route(mux, "GET /v1/literacy/packs", ownFluencia, s.getLiteracyPacks)
	s.route(mux, "GET /v1/literacy/writing/submissions/{id}/manual", ownFluencia, s.literacyHandler(s.getManualForm))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/manual", ownFluencia, s.literacyHandler(s.saveManualAssessment))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/upload", ownFluencia, s.literacyHandler(s.uploadHandwriting))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/validate-transcription", ownFluencia, s.literacyHandler(s.validateTranscription))
	s.route(mux, "GET /v1/literacy/writing/submissions/{id}/files/{n}", ownFluencia, s.literacyHandler(s.getHandwritingFile))
	s.route(mux, "POST /v1/literacy/activities/{id}/students/{student}/submission", ownFluencia, s.literacyHandler(s.teacherOpenSubmission))
	// Redação ENEM (Fase 2).
	s.route(mux, "GET /v1/literacy/enem/topics", ownFluencia, s.literacyHandler(s.listEnemTopics))
	s.route(mux, "POST /v1/literacy/enem/topics", ownFluencia, s.literacyHandler(s.createEnemTopic))
	// Rascunho de tema por IA: cobra como a proposta gerada (mesmo peso e linha no extrato).
	s.route(mux, "POST /v1/literacy/enem/topics/generate", ownFluencia, s.literacyHandler(s.limitAI(usage.FeatureLiteracyPrompt, s.generateEnemTopic)))
	s.route(mux, "GET /v1/literacy/enem/topics/{id}", ownFluencia, s.literacyHandler(s.getEnemTopic))
	s.route(mux, "POST /v1/literacy/enem/topics/{id}/use", ownFluencia, s.literacyHandler(s.useEnemTopic))
	s.route(mux, "GET /v1/literacy/enem/students/{id}/progress", ownFluencia, s.literacyHandler(s.studentEnemProgress))
	s.route(mux, "GET /v1/literacy/enem/track", ownFluencia, s.literacyHandler(s.enemTrack))
	s.route(mux, "GET /v1/literacy/enem/classes/{id}/progress", ownFluencia, s.literacyHandler(s.classEnemProgress))
	// Fluência Leitora (Fase 3).
	s.route(mux, "GET /v1/literacy/reading/texts", ownFluencia, s.literacyHandler(s.listReadingTexts))
	s.route(mux, "POST /v1/literacy/reading/texts", ownFluencia, s.literacyHandler(s.createReadingText))
	s.route(mux, "POST /v1/literacy/reading/activities", ownFluencia, s.literacyHandler(s.createReadingActivity))
	s.route(mux, "GET /v1/literacy/reading/activities", ownFluencia, s.literacyHandler(s.listReadingActivities))
	s.route(mux, "GET /v1/literacy/reading/activities/{id}", ownFluencia, s.literacyHandler(s.getReadingActivity))
	s.route(mux, "GET /v1/literacy/reading/activities/{id}/attempts", ownFluencia, s.literacyHandler(s.listReadingAttempts))
	s.route(mux, "POST /v1/literacy/reading/attempts", ownFluencia, s.literacyHandler(s.openReadingAttempt))
	s.route(mux, "GET /v1/literacy/reading/attempts/{id}", ownFluencia, s.literacyHandler(s.getReadingAttempt))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/audio", ownFluencia, s.literacyHandler(s.uploadReadingAudio))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/answers", ownFluencia, s.literacyHandler(s.answerReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/submit", ownFluencia, s.literacyHandler(s.submitReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/adjust", ownFluencia, s.literacyHandler(s.adjustReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/profile", ownFluencia, s.literacyHandler(s.confirmReadingProfile))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/publish", ownFluencia, s.literacyHandler(s.publishReading))
	s.route(mux, "GET /v1/literacy/reading/attempts/{id}/audio/{part}", ownFluencia, s.literacyHandler(s.readingAudio))
	s.route(mux, "GET /v1/literacy/reading/students/{id}/history", ownFluencia, s.literacyHandler(s.studentReadingHistory))
	// Correções (Entregas H e I).
	s.route(mux, "GET /v1/literacy/students/{id}/progress", ownFluencia, s.literacyHandler(s.studentLiteracyProgress))
	s.route(mux, "GET /v1/literacy/classes/{id}/progress", ownFluencia, s.literacyHandler(s.classLiteracyProgress))
	s.route(mux, "GET /v1/literacy/classes/{id}/interventions", ownFluencia, s.literacyHandler(s.classLiteracyInterventions))
	s.route(mux, "GET /v1/literacy/management", ownFluencia, s.literacyHandler(s.literacyManagement))
	s.route(mux, "GET /v1/literacy/overview", ownFluencia, s.literacyHandler(s.literacyOverview))
	s.route(mux, "GET /v1/literacy/interventions", ownFluencia, s.literacyHandler(s.literacyInterventions))
	s.route(mux, "POST /v1/literacy/interventions", ownFluencia, s.literacyHandler(s.createLiteracyIntervention))
	s.route(mux, "GET /v1/literacy/interventions/{id}", ownFluencia, s.literacyHandler(s.getLiteracyIntervention))
	s.route(mux, "POST /v1/literacy/interventions/{id}/conclude", ownFluencia, s.literacyHandler(s.concludeLiteracyIntervention))
	s.route(mux, "PATCH /v1/literacy/interventions/{id}", ownFluencia, s.literacyHandler(s.updateLiteracyIntervention))

	s.route(mux, "GET /v1/literacy/assessments/pending", ownFluencia, s.literacyHandler(s.pendingLiteracyReviews))
	s.route(mux, "GET /v1/literacy/writing/submissions/waiting", ownFluencia, s.literacyHandler(s.waitingForTeacher))
	s.route(mux, "POST /v1/literacy/assessments/publish", ownFluencia, s.literacyHandler(s.publishLiteracyBatch))
	s.route(mux, "GET /v1/literacy/assessments/{id}", ownFluencia, s.literacyHandler(s.getLiteracyResult))
	s.route(mux, "POST /v1/literacy/assessments/{id}/review", ownFluencia, s.literacyHandler(s.reviewLiteracyResult))
	s.route(mux, "POST /v1/literacy/assessments/{id}/publish", ownFluencia, s.literacyHandler(s.publishLiteracyResult))
	s.route(mux, "POST /v1/literacy/assessments/{id}/revise", ownFluencia, s.literacyHandler(s.reviseLiteracyResult))
}

// literacyHandler põe a porta (flag da escola e licença) e a checagem do
// serviço na frente de cada handler.
func (s *Server) literacyHandler(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.literacy == nil {
			s.writeError(w, r, lessonplan.Internal("letramento indisponível", nil))
			return
		}
		if !s.literacyReady(w, r) {
			return
		}
		h(w, r)
	}
}

// getLiteracyPacks é o saldo do pacote de correções para coordenação, direção
// e administração. O professor nunca vê saldo.
func (s *Server) getLiteracyPacks(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	if !access.Allows(actor, access.LiteracyPacks, access.View) {
		s.writeError(w, r, lessonplan.Forbidden("sem permissão para ver o pacote de correções"))
		return
	}
	if s.packs == nil {
		s.writeError(w, r, lessonplan.Internal("pacotes de correções indisponíveis", nil))
		return
	}
	b, err := s.packs.Balance(r.Context(), actor.TenantID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, packBalanceJSON(b, time.Now().UTC()))
}
