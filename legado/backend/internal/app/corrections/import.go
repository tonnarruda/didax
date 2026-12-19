package corrections

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/magic"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const maxScanBytes = 12 << 20

// maxScanImageBytes é o teto de foto: a API aceita 10 MB em base64 por imagem
// (platform.claude.com/docs/en/build-with-claude/vision), ou seja ~7,5 MB do
// arquivo original. 7 MB deixa folga.
const maxScanImageBytes = 7_000_000

// ScanFile é um arquivo de prova respondida a importar.
type ScanFile struct {
	StudentID   string
	StudentName string
	Filename    string
	ContentType string
	Bytes       []byte
}

// ImportInput contém o lote de scans.
type ImportInput struct {
	AssessmentID string
	ClassID      string
	Files        []ScanFile
}

// ImportError descreve falha em um arquivo do lote.
type ImportError struct {
	Index    int
	Filename string
	Message  string
}

// ImportResult agrega sucessos e erros parciais.
type ImportResult struct {
	Items  []*correction.Submission
	Errors []ImportError
}

// ImportScans importa e corrige provas escaneadas (foto/PDF) em lote.
func (s *Service) ImportScans(ctx context.Context, actor lessonplan.Actor, in ImportInput) (ImportResult, error) {
	var out ImportResult
	if err := actor.Validate(); err != nil {
		return out, err
	}
	if !access.Allows(actor, access.Correction, access.Manage) {
		return out, lessonplan.Forbidden("apenas professores podem importar provas")
	}
	if s.assessments == nil || s.classes == nil {
		return out, lessonplan.Internal("módulo de avaliações/turmas indisponível", nil)
	}
	if s.store == nil {
		return out, lessonplan.Internal("armazenamento de scans indisponível", nil)
	}
	if s.ai == nil {
		return out, lessonplan.AIUnavailable(nil)
	}
	in.AssessmentID = strings.TrimSpace(in.AssessmentID)
	in.ClassID = strings.TrimSpace(in.ClassID)
	if in.AssessmentID == "" || in.ClassID == "" || len(in.Files) == 0 {
		return out, lessonplan.Invalid("importação inválida",
			lessonplan.FieldError{Field: "assessment_id", Reason: "required"},
			lessonplan.FieldError{Field: "class_id", Reason: "required"},
			lessonplan.FieldError{Field: "files", Reason: "required"},
		)
	}

	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, in.AssessmentID)
	if err != nil {
		return out, err
	}
	if !access.AllowsOn(actor, access.Assessment, access.View, asm.OwnerID) {
		return out, lessonplan.NotFound("avaliação não encontrada")
	}
	if !containsID(asm.ClassIDs, in.ClassID) {
		return out, lessonplan.Invalid("turma não vinculada à avaliação", lessonplan.FieldError{Field: "class_id", Reason: "invalid"})
	}
	class, err := s.classes.FindClassByID(ctx, actor.TenantID, in.ClassID)
	if err != nil {
		return out, err
	}

	scanItems := make([]ports.ScanGradeItem, 0, len(asm.Items))
	for _, item := range asm.Items {
		scanItems = append(scanItems, ports.ScanGradeItem{
			Prompt: item.Prompt, Type: string(item.Type), Choices: item.Choices,
			Answer: item.Answer, Points: item.Points,
		})
	}

	// O aluno precisa ser da turma e ter recebido a atividade direcionada (F2-06).
	receives := func(id string) bool { return class.HasStudent(id) && asm.VisibleTo(id) }
	out.Items = make([]*correction.Submission, 0, len(in.Files))
	out.Errors = make([]ImportError, 0)
	for i, file := range in.Files {
		sub, ferr := s.importOneScan(ctx, actor, in.AssessmentID, in.ClassID, receives, file, asm, scanItems)
		if ferr != nil {
			out.Errors = append(out.Errors, ImportError{Index: i, Filename: file.Filename, Message: ferr.Error()})
			continue
		}
		out.Items = append(out.Items, sub)
	}
	return out, nil
}

func (s *Service) importOneScan(
	ctx context.Context,
	actor lessonplan.Actor,
	assessmentID, classID string,
	hasStudent func(string) bool,
	file ScanFile,
	asm *assessment.Assessment,
	items []ports.ScanGradeItem,
) (*correction.Submission, error) {
	file.StudentID = strings.TrimSpace(file.StudentID)
	file.StudentName = strings.TrimSpace(file.StudentName)
	file.Filename = strings.TrimSpace(file.Filename)
	file.ContentType = strings.ToLower(strings.TrimSpace(file.ContentType))
	if file.StudentID == "" || file.StudentName == "" {
		return nil, fmt.Errorf("aluno obrigatório")
	}
	if !hasStudent(file.StudentID) {
		return nil, fmt.Errorf("aluno não pertence à turma ou não recebeu esta atividade")
	}
	if len(file.Bytes) == 0 {
		return nil, fmt.Errorf("arquivo vazio")
	}
	if len(file.Bytes) > maxScanBytes {
		return nil, fmt.Errorf("arquivo excede 12MB")
	}
	detected, ok := magic.ScanMIME(file.Bytes, file.ContentType)
	if !ok {
		return nil, fmt.Errorf("tipo de arquivo não suportado")
	}
	file.ContentType = detected
	// A API da Claude aceita imagem de até 10 MB já em base64 (~7,5 MB do
	// arquivo original). Acima disso a foto passava aqui e a IA recusava com
	// erro técnico. PDF vai como documento e cabe nos 12 MB.
	if strings.HasPrefix(detected, "image/") && len(file.Bytes) > maxScanImageBytes {
		return nil, fmt.Errorf("foto acima de 7 MB: reduza a resolução ou tire a foto de novo")
	}

	existing, err := s.repo.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{
		AssessmentID: assessmentID, StudentID: file.StudentID,
	})
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return nil, fmt.Errorf("já existe submissão deste aluno para a prova")
	}

	key := path.Join(actor.TenantID, assessmentID, file.StudentID+"-"+s.ids.NewID("scan"))
	if err := s.store.Put(ctx, key, file.Bytes, file.ContentType); err != nil {
		return nil, fmt.Errorf("falha ao gravar arquivo: %w", err)
	}
	// Scan de menor só fica guardado se virar submissão. Se a IA ou a gravação
	// falharem, o arquivo era esquecido no disco até a purga anual (M11).
	committed := false
	defer func() {
		if !committed {
			_ = s.store.Delete(context.WithoutCancel(ctx), key)
		}
	}()

	graded, err := s.ai.GradeFromScan(ctx, ports.ScanGradeInput{
		StudentName: "Aluno", Title: asm.Title, Subject: asm.Subject, Grade: asm.Grade,
		Items: items, Filename: file.Filename, ContentType: file.ContentType, Data: file.Bytes,
	})
	if err != nil {
		return nil, fmt.Errorf("falha na correção por IA: %w", err)
	}

	// A IA lê as respostas e pontua as abertas; as objetivas são corrigidas
	// aqui pelo gabarito e a nota é a soma das questões (correction.ScoreItems),
	// com uma casa decimal. Antes eram duas (7,25) e o campo de nota do
	// professor (passo 0,1) recusava salvar.
	keys := allKeysFromAssessmentItems(asm.Items)
	// Verdadeiro ou falso fica gravado em português (a IA lê "true"/"false").
	for i, a := range graded.Answers {
		if a.ItemIndex >= 0 && a.ItemIndex < len(asm.Items) && asm.Items[a.ItemIndex].Type == question.TypeTrueFalse {
			graded.Answers[i].Text = correction.TrueFalseLabel(a.Text)
		}
	}
	// Discursivas: a foto só lê. A pontuação vem da correção por texto, a mesma
	// da correção online: na mesma chamada da leitura, a IA deu notas diferentes
	// para respostas idênticas (6,3 e 5,0); por texto, 4 de 4 iguais (QA
	// IA-PROFESSOR A-30). Se a correção por texto falhar, a folha falha.
	open, comments := graded.OpenPoints, map[int]string(nil)
	scanFeedback := strings.TrimSpace(graded.Feedback)
	if sent := openItemsToGrade(asm.Items, graded.Answers); len(sent) > 0 {
		res, err := s.ai.GradeOpenAnswers(ctx, ports.OpenGradeInput{Title: asm.Title, Subject: asm.Subject, Grade: asm.Grade, Items: sent})
		if err != nil {
			// A leitura não pontua mais (calibração de dez/2026): sem a correção
			// por texto, a folha falha e o peso dela volta.
			return nil, fmt.Errorf("falha na correção das discursivas: %w", err)
		}
		open = openPointsFor(asm.Items, sent, res.OpenPoints)
		comments = commentsFor(sent, res.Comments)
		scanFeedback = readingNotes(scanFeedback)
	}
	itemScores := correction.ScoreItems(keys, graded.Answers, open, comments, nil)
	// Com discursiva, a nota da IA é sugestão: a submissão fica pendente até o
	// professor revisar e salvar, como na correção online e na folha de
	// respostas. A IA ainda varia entre respostas idênticas (QA IA-PROFESSOR
	// A-30/A-32); nota final sem revisão humana chegava ao aluno.
	final := isObjectiveOnly(asm.Items)
	summary := correction.SummaryFromItems(itemScores, final)
	feedback := scanFeedback
	if feedback == "" {
		feedback = summary
	} else {
		feedback += "\n\n" + summary
	}

	value, err := correction.New(s.ids.NewID("sub"), actor.TenantID, actor.UserID, correction.Input{
		AssessmentID: assessmentID, ClassID: classID,
		StudentID: file.StudentID, StudentName: file.StudentName,
		Answers: graded.Answers, Origin: correction.OriginImport,
		Attachments: []correction.Attachment{{
			Name: file.Filename, ContentType: file.ContentType, StorageKey: key,
		}},
	}, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := value.GradeItems(itemScores, feedback, final, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.InsertSubmission(ctx, value); err != nil {
		return nil, err
	}
	committed = true
	return value, nil
}

// GetAttachment devolve bytes de um anexo da submissão.
func (s *Service) GetAttachment(ctx context.Context, actor lessonplan.Actor, id string, index int) ([]byte, string, error) {
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, "", err
	}
	if index < 0 || index >= len(value.Attachments) {
		return nil, "", lessonplan.NotFound("anexo não encontrado")
	}
	if s.store == nil {
		return nil, "", lessonplan.Internal("armazenamento de scans indisponível", nil)
	}
	att := value.Attachments[index]
	data, _, err := s.store.Get(ctx, att.StorageKey)
	if err != nil {
		return nil, "", lessonplan.NotFound("anexo não encontrado")
	}
	ct := att.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	return data, ct, nil
}

// ClearAttachmentsByKeys remove anexos cujo blob foi purgado.
func (s *Service) ClearAttachmentsByKeys(ctx context.Context, keys []string) (int, error) {
	if len(keys) == 0 {
		return 0, nil
	}
	want := make(map[string]struct{}, len(keys))
	tenants := make(map[string]struct{})
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		want[k] = struct{}{}
		if i := strings.IndexByte(k, '/'); i > 0 {
			tenants[k[:i]] = struct{}{}
		}
	}
	n := 0
	now := s.clock.Now()
	for tenant := range tenants {
		items, err := s.repo.ListSubmissions(ctx, tenant, "", ports.CorrectionFilter{})
		if err != nil {
			return n, err
		}
		for _, item := range items {
			kept := make([]correction.Attachment, 0, len(item.Attachments))
			removed := false
			for _, att := range item.Attachments {
				if _, ok := want[att.StorageKey]; ok {
					removed = true
					continue
				}
				kept = append(kept, att)
			}
			if !removed {
				continue
			}
			item.Attachments = kept
			item.UpdatedAt = now
			if err := s.repo.UpdateSubmission(ctx, item); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

// readingNotes guarda do comentário da leitura só as frases sobre itens
// ilegíveis ou ambíguos, que o professor precisa conferir na folha.
func readingNotes(feedback string) string {
	var kept []string
	for _, sentence := range strings.SplitAfter(feedback, ".") {
		low := strings.ToLower(sentence)
		if strings.Contains(low, "ilegív") || strings.Contains(low, "ambígu") {
			if t := strings.TrimSpace(sentence); t != "" {
				kept = append(kept, t)
			}
		}
	}
	return strings.Join(kept, " ")
}
