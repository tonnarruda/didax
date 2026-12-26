package fluency

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
)

// ClassFinder busca a turma da escola.
type ClassFinder interface {
	FindClassByID(ctx context.Context, tenantID, id string) (*classroom.Class, error)
}

type classAccess struct{ classes ClassFinder }

// ClassesFrom adapta o repositório de turmas ao serviço.
func ClassesFrom(c ClassFinder) ClassAccess { return classAccess{classes: c} }

func (c classAccess) TeacherHasClass(ctx context.Context, tenantID, teacherID, classID string) (bool, error) {
	cl, err := c.classes.FindClassByID(ctx, tenantID, classID)
	if err != nil {
		return false, err
	}
	return cl.HasTeacher(teacherID), nil
}

func (c classAccess) TeachersOfClass(ctx context.Context, tenantID, classID string) ([]string, error) {
	cl, err := c.classes.FindClassByID(ctx, tenantID, classID)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var ids []string
	for _, a := range cl.Teachers {
		if a.TeacherID == "" || seen[a.TeacherID] {
			continue
		}
		seen[a.TeacherID] = true
		ids = append(ids, a.TeacherID)
	}
	return ids, nil
}

func (c classAccess) StudentInClass(ctx context.Context, tenantID, studentID, classID string) (bool, error) {
	cl, err := c.classes.FindClassByID(ctx, tenantID, classID)
	if err != nil {
		return false, err
	}
	for _, st := range cl.Students {
		if st.ID == studentID {
			return true, nil
		}
	}
	return false, nil
}
