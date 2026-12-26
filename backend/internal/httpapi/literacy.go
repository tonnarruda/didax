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
// com os donos do Letramento (LF-01, LF-02, DIDAX-COM-004); este arquivo guarda o que é comum a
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
// dono do Letramento (ownLetramento, ownRedacao, ownRedacaoEnem, ownFluenciaLeitora) e entrando por literacyReady.
func (s *Server) registerLiteracyRoutes(mux *http.ServeMux) {
	s.route(mux, "GET /v1/literacy/rubrics", ownLetramento, s.literacyHandler(s.listLiteracyRubrics))
	s.route(mux, "POST /v1/literacy/rubrics", ownLetramento, s.literacyHandler(s.createLiteracyRubric))
	s.route(mux, "GET /v1/literacy/rubrics/{id}", ownLetramento, s.literacyHandler(s.getLiteracyRubric))
	s.route(mux, "POST /v1/literacy/rubrics/{id}/versions", ownLetramento, s.literacyHandler(s.versionLiteracyRubric))
	s.route(mux, "POST /v1/literacy/rubrics/{id}/duplicate", ownLetramento, s.literacyHandler(s.duplicateLiteracyRubric))
	// Propostas (Entrega C).
	s.route(mux, "GET /v1/literacy/writing/prompts", ownRedacao, s.literacyHandler(s.listWritingPrompts))
	s.route(mux, "POST /v1/literacy/writing/prompts", ownRedacao, s.literacyHandler(s.createWritingPrompt))
	s.route(mux, "POST /v1/literacy/writing/prompts/generate", ownRedacao, s.literacyHandler(s.limitAI(usage.FeatureLiteracyPrompt, s.generateWritingPrompt)))
	s.route(mux, "GET /v1/literacy/writing/prompts/{id}", ownRedacao, s.literacyHandler(s.getWritingPrompt))
	s.route(mux, "PUT /v1/literacy/writing/prompts/{id}", ownRedacao, s.literacyHandler(s.updateWritingPrompt))
	s.route(mux, "POST /v1/literacy/writing/prompts/{id}/approve", ownRedacao, s.literacyHandler(s.approveWritingPrompt))
	s.route(mux, "POST /v1/literacy/writing/prompts/{id}/copy", ownRedacao, s.literacyHandler(s.copyWritingPrompt))
	s.route(mux, "POST /v1/literacy/writing/prompts/{id}/archive", ownRedacao, s.literacyHandler(s.archiveWritingPrompt))
	// Atividades (Entrega D).
	s.route(mux, "POST /v1/literacy/activities", ownLetramento, s.literacyHandler(s.createLiteracyActivity))
	s.route(mux, "GET /v1/literacy/activities", ownLetramento, s.literacyHandler(s.listLiteracyActivities))
	s.route(mux, "GET /v1/literacy/activities/{id}", ownLetramento, s.literacyHandler(s.getLiteracyActivity))
	s.route(mux, "POST /v1/literacy/activities/{id}/publish", ownLetramento, s.literacyHandler(s.publishLiteracyActivity))
	s.route(mux, "POST /v1/literacy/activities/{id}/close", ownLetramento, s.literacyHandler(s.closeLiteracyActivity))
	// Produções (Entregas E, F e J).
	s.route(mux, "POST /v1/literacy/writing/submissions", ownRedacao, s.literacyHandler(s.openWritingSubmission))
	s.route(mux, "GET /v1/literacy/writing/submissions", ownRedacao, s.literacyHandler(s.listWritingSubmissions))
	s.route(mux, "GET /v1/literacy/writing/submissions/{id}", ownRedacao, s.literacyHandler(s.getWritingSubmission))
	s.route(mux, "PUT /v1/literacy/writing/submissions/{id}/draft", ownRedacao, s.literacyHandler(s.saveWritingDraft))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/submit", ownRedacao, s.literacyHandler(s.submissionAction(func(s *Server, r *http.Request) (*lit.Submission, error) {
		return s.literacy.Submit(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	})))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/rewrite", ownRedacao, s.literacyHandler(s.submissionAction(func(s *Server, r *http.Request) (*lit.Submission, error) {
		return s.literacy.StartRewrite(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	})))
	// Tentar de novo e Corrigir com IA consomem o pacote de correções ao enfileirar.
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/retry", ownRedacao, s.literacyHandler((s.submissionAction(func(s *Server, r *http.Request) (*lit.Submission, error) {
		return s.literacy.RetrySubmission(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	}))))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/leave", ownRedacao, s.literacyHandler(s.leaveWritingSubmission))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/presence", ownRedacao, s.literacyHandler(s.touchWritingSubmission))
	s.route(mux, "POST /v1/literacy/writing/submissions/correct", ownRedacao, s.literacyHandler(s.correctWithAI))
	// Saldo do pacote de correções: só a gestão vê (DIDAX-COM-002).
	s.route(mux, "GET /v1/literacy/packs", ownRedacao, s.getLiteracyPacks)
	s.route(mux, "GET /v1/literacy/writing/submissions/{id}/manual", ownRedacao, s.literacyHandler(s.getManualForm))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/manual", ownRedacao, s.literacyHandler(s.saveManualAssessment))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/upload", ownRedacao, s.literacyHandler(s.uploadHandwriting))
	s.route(mux, "POST /v1/literacy/writing/submissions/{id}/validate-transcription", ownRedacao, s.literacyHandler(s.validateTranscription))
	s.route(mux, "GET /v1/literacy/writing/submissions/{id}/files/{n}", ownRedacao, s.literacyHandler(s.getHandwritingFile))
	s.route(mux, "POST /v1/literacy/activities/{id}/students/{student}/submission", ownLetramento, s.literacyHandler(s.teacherOpenSubmission))
	// Redação ENEM (Fase 2).
	s.route(mux, "GET /v1/literacy/enem/topics", ownRedacaoEnem, s.literacyHandler(s.listEnemTopics))
	s.route(mux, "POST /v1/literacy/enem/topics", ownRedacaoEnem, s.literacyHandler(s.createEnemTopic))
	// Rascunho de tema por IA: cobra como a proposta gerada (mesmo peso e linha no extrato).
	s.route(mux, "POST /v1/literacy/enem/topics/generate", ownRedacaoEnem, s.literacyHandler(s.limitAI(usage.FeatureLiteracyPrompt, s.generateEnemTopic)))
	s.route(mux, "GET /v1/literacy/enem/topics/{id}", ownRedacaoEnem, s.literacyHandler(s.getEnemTopic))
	s.route(mux, "POST /v1/literacy/enem/topics/{id}/use", ownRedacaoEnem, s.literacyHandler(s.useEnemTopic))
	s.route(mux, "GET /v1/literacy/enem/students/{id}/progress", ownRedacaoEnem, s.literacyHandler(s.studentEnemProgress))
	s.route(mux, "GET /v1/literacy/enem/track", ownRedacaoEnem, s.literacyHandler(s.enemTrack))
	s.route(mux, "GET /v1/literacy/enem/classes/{id}/progress", ownRedacaoEnem, s.literacyHandler(s.classEnemProgress))
	// Fluência Leitora (Fase 3).
	s.route(mux, "GET /v1/literacy/reading/texts", ownFluenciaLeitora, s.literacyHandler(s.listReadingTexts))
	s.route(mux, "POST /v1/literacy/reading/texts", ownFluenciaLeitora, s.literacyHandler(s.createReadingText))
	s.route(mux, "PUT /v1/literacy/reading/texts/{id}", ownFluenciaLeitora, s.literacyHandler(s.updateReadingText))
	s.route(mux, "POST /v1/literacy/reading/texts/{id}/archive", ownFluenciaLeitora, s.literacyHandler(s.archiveReadingText))
	s.route(mux, "POST /v1/literacy/reading/texts/{id}/restore", ownFluenciaLeitora, s.literacyHandler(s.restoreReadingText))
	s.route(mux, "POST /v1/literacy/reading/activities", ownFluenciaLeitora, s.literacyHandler(s.createReadingActivity))
	s.route(mux, "GET /v1/literacy/reading/activities", ownFluenciaLeitora, s.literacyHandler(s.listReadingActivities))
	s.route(mux, "GET /v1/literacy/reading/activities/{id}", ownFluenciaLeitora, s.literacyHandler(s.getReadingActivity))
	s.route(mux, "GET /v1/literacy/reading/activities/{id}/attempts", ownFluenciaLeitora, s.literacyHandler(s.listReadingAttempts))
	s.route(mux, "GET /v1/literacy/reading/queue", ownFluenciaLeitora, s.literacyHandler(s.readingQueue))
	s.route(mux, "GET /v1/literacy/reading/report", ownFluenciaLeitora, s.literacyHandler(s.readingReport))
	s.route(mux, "GET /v1/literacy/reading/report/export", ownFluenciaLeitora, s.literacyHandler(s.exportReadingReport))
	s.route(mux, "GET /v1/literacy/reading/sample", ownFluenciaLeitora, s.literacyHandler(s.readingSample))
	s.route(mux, "POST /v1/literacy/reading/sample/draws", ownFluenciaLeitora, s.literacyHandler(s.drawReadingSample))
	s.route(mux, "GET /v1/literacy/reading/sample/draws/{number}", ownFluenciaLeitora, s.literacyHandler(s.readingDraw))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/check", ownFluenciaLeitora, s.literacyHandler(s.checkReadingSample))
	s.route(mux, "POST /v1/literacy/reading/attempts", ownFluenciaLeitora, s.literacyHandler(s.openReadingAttempt))
	s.route(mux, "GET /v1/literacy/reading/attempts/{id}", ownFluenciaLeitora, s.literacyHandler(s.getReadingAttempt))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/audio", ownFluenciaLeitora, s.literacyHandler(s.uploadReadingAudio))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/answers", ownFluenciaLeitora, s.literacyHandler(s.answerReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/submit", ownFluenciaLeitora, s.literacyHandler(s.submitReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/adjust", ownFluenciaLeitora, s.literacyHandler(s.adjustReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/profile", ownFluenciaLeitora, s.literacyHandler(s.confirmReadingProfile))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/diagnosis", ownFluenciaLeitora, s.literacyHandler(s.diagnoseReading))
	s.route(mux, "PUT /v1/literacy/reading/attempts/{id}/diagnosis", ownFluenciaLeitora, s.literacyHandler(s.setReadingLevel))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/publish", ownFluenciaLeitora, s.literacyHandler(s.publishReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/words", ownFluenciaLeitora, s.literacyHandler(s.reviewReadingWords))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/prosody", ownFluenciaLeitora, s.literacyHandler(s.adjustReadingProsody))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/reject", ownFluenciaLeitora, s.literacyHandler(s.rejectReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/reopen", ownFluenciaLeitora, s.literacyHandler(s.reopenReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/reanalyze", ownFluenciaLeitora, s.literacyHandler(s.reanalyzeReading))
	s.route(mux, "POST /v1/literacy/reading/attempts/{id}/rerecord", ownFluenciaLeitora, s.literacyHandler(s.requestReadingRecording))
	s.route(mux, "GET /v1/literacy/reading/attempts/{id}/versions/{number}", ownFluenciaLeitora, s.literacyHandler(s.readingVersion))
	s.route(mux, "GET /v1/literacy/reading/attempts/{id}/audio/{part}", ownFluenciaLeitora, s.literacyHandler(s.readingAudio))
	s.route(mux, "GET /v1/literacy/reading/students/{id}/history", ownFluenciaLeitora, s.literacyHandler(s.studentReadingHistory))
	// Correções (Entregas H e I).
	s.route(mux, "GET /v1/literacy/students/{id}/progress", ownLetramento, s.literacyHandler(s.studentLiteracyProgress))
	s.route(mux, "GET /v1/literacy/classes/{id}/progress", ownLetramento, s.literacyHandler(s.classLiteracyProgress))
	s.route(mux, "GET /v1/literacy/classes/{id}/interventions", ownLetramento, s.literacyHandler(s.classLiteracyInterventions))
	s.route(mux, "GET /v1/literacy/management", ownLetramento, s.literacyHandler(s.literacyManagement))
	s.route(mux, "GET /v1/literacy/overview", ownLetramento, s.literacyHandler(s.literacyOverview))
	s.route(mux, "GET /v1/literacy/interventions", ownLetramento, s.literacyHandler(s.literacyInterventions))
	s.route(mux, "POST /v1/literacy/interventions", ownLetramento, s.literacyHandler(s.createLiteracyIntervention))
	s.route(mux, "GET /v1/literacy/interventions/{id}", ownLetramento, s.literacyHandler(s.getLiteracyIntervention))
	s.route(mux, "POST /v1/literacy/interventions/{id}/conclude", ownLetramento, s.literacyHandler(s.concludeLiteracyIntervention))
	s.route(mux, "PATCH /v1/literacy/interventions/{id}", ownLetramento, s.literacyHandler(s.updateLiteracyIntervention))

	s.route(mux, "GET /v1/literacy/assessments/pending", ownRedacao, s.literacyHandler(s.pendingLiteracyReviews))
	s.route(mux, "GET /v1/literacy/writing/submissions/waiting", ownRedacao, s.literacyHandler(s.waitingForTeacher))
	s.route(mux, "POST /v1/literacy/assessments/publish", ownRedacao, s.literacyHandler(s.publishLiteracyBatch))
	s.route(mux, "GET /v1/literacy/assessments/{id}", ownRedacao, s.literacyHandler(s.getLiteracyResult))
	s.route(mux, "POST /v1/literacy/assessments/{id}/review", ownRedacao, s.literacyHandler(s.reviewLiteracyResult))
	s.route(mux, "POST /v1/literacy/assessments/{id}/publish", ownRedacao, s.literacyHandler(s.publishLiteracyResult))
	s.route(mux, "POST /v1/literacy/assessments/{id}/revise", ownRedacao, s.literacyHandler(s.reviseLiteracyResult))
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
