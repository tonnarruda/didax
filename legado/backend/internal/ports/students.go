package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/student"
)

// StudentFilter filtra a lista de alunos da escola (SPEC-025 AL-04).
type StudentFilter struct {
	// Query busca no nome, no código de matrícula e no e-mail, sem diferença
	// de caixa e acento.
	Query  string
	Status student.Status // vazio = todos
	// IDs restringe a esses alunos (usado pelo filtro por turma).
	IDs []string
}

// StudentRepository guarda o cadastro único dos alunos da escola.
type StudentRepository interface {
	// InsertStudent grava o aluno; código de matrícula repetido na escola é
	// Conflict.
	InsertStudent(ctx context.Context, s *student.Student) error
	// UpdateStudent substitui o aluno; código repetido é Conflict.
	UpdateStudent(ctx context.Context, s *student.Student) error
	FindStudent(ctx context.Context, tenantID, id string) (*student.Student, error)
	// FindStudentsByIDs devolve os alunos achados, na ordem do banco.
	FindStudentsByIDs(ctx context.Context, tenantID string, ids []string) ([]*student.Student, error)
	// ListStudents lista os alunos da escola por nome.
	ListStudents(ctx context.Context, tenantID string, f StudentFilter) ([]*student.Student, error)
	// FindStudentByCode acha o aluno pela chave do código; NotFound se não há.
	FindStudentByCode(ctx context.Context, tenantID, codeKey string) (*student.Student, error)
	// FindStudentsByNameKey lista os alunos ativos com o mesmo nome (AL-03).
	FindStudentsByNameKey(ctx context.Context, tenantID, nameKey string) ([]*student.Student, error)
}

// EnrollmentRepository guarda as matrículas. InsertEnrollment devolve
// Conflict quando o aluno já tem matrícula ativa no ano (MT-02).
type EnrollmentRepository interface {
	InsertEnrollment(ctx context.Context, e *student.Enrollment) error
	UpdateEnrollment(ctx context.Context, e *student.Enrollment) error
	FindEnrollment(ctx context.Context, tenantID, id string) (*student.Enrollment, error)
	// ListEnrollmentsByClasses devolve as matrículas dessas turmas (todas as situações).
	ListEnrollmentsByClasses(ctx context.Context, tenantID string, classIDs []string) ([]*student.Enrollment, error)
	// ListEnrollmentsByStudent devolve o histórico do aluno, do mais recente ao mais antigo.
	ListEnrollmentsByStudent(ctx context.Context, tenantID, studentID string) ([]*student.Enrollment, error)
	// ListActiveEnrollments devolve as matrículas ativas da escola (todas as turmas).
	ListActiveEnrollments(ctx context.Context, tenantID string) ([]*student.Enrollment, error)
}

// ClassRecords diz se a turma tem algum dado ligado (SPEC-025 TU-05): só
// turma sem matrícula, chamada, nota, avaliação, material, plano, aula,
// quiz, intervenção, observação ou Letramento pode ser excluída.
type ClassRecords interface {
	ClassHasRecords(ctx context.Context, tenantID, classID string) (bool, error)
}
