package diagnosis

import "time"

// Snapshot é a foto do diagnóstico de uma turma num momento (F2-07, F2-08):
// quem estava em dificuldade ou hipótese em quais habilidades, com que
// critérios. O diagnóstico em si é recalculado a cada leitura; a foto é o
// "resultado original" que a reavaliação (F2-09) compara com o depois, e não
// muda se notas forem corrigidas ou os critérios da escola mudarem.
type Snapshot struct {
	ClassID string `json:"class_id"`
	Subject string `json:"subject"`
	// Period é o recorte do diagnóstico ("2026-4"; "2026" é o ano letivo).
	Period      string            `json:"period"`
	SkillCodes  []string          `json:"skill_codes"`
	Students    []SnapshotStudent `json:"students"`
	Criteria    Criteria          `json:"criteria"`
	DiagnosedAt time.Time         `json:"diagnosed_at"`
}

// SnapshotStudent é a situação de um aluno numa habilidade, na foto.
type SnapshotStudent struct {
	StudentID   string     `json:"student_id"`
	SkillCode   string     `json:"skill_code"`
	Status      Status     `json:"status"`
	Confidence  Confidence `json:"confidence"`
	Percent     float64    `json:"percent"`
	Questions   int        `json:"questions"`
	Assessments int        `json:"assessments"`
	// Points e Max são os pontos do aluno na habilidade (F2-09): as médias
	// da comparação usam o acerto exato, não o Percent já arredondado.
	// Ausentes nas fotos anteriores à F2-09.
	Points float64 `json:"points,omitempty"`
	Max    float64 `json:"max,omitempty"`
	// Investigation é a investigação que serviu de reavaliação (Radar 3.6).
	Investigation *Finding `json:"investigation,omitempty"`
}

// Exact é o acerto sem arredondar quando há pontos; senão, o Percent.
func (s SnapshotStudent) Exact() float64 {
	if s.Max > 0 {
		return s.Points / s.Max * 100
	}
	return s.Percent
}

// Clone copia a foto, sem dividir as listas.
func (s *Snapshot) Clone() *Snapshot {
	if s == nil {
		return nil
	}
	out := *s
	out.SkillCodes = append([]string(nil), s.SkillCodes...)
	out.Students = append([]SnapshotStudent(nil), s.Students...)
	return &out
}

// StudentIDs são os alunos da foto, na ordem em que aparecem, sem repetir.
func (s *Snapshot) StudentIDs() []string {
	if s == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, st := range s.Students {
		if !seen[st.StudentID] {
			seen[st.StudentID] = true
			out = append(out, st.StudentID)
		}
	}
	return out
}

// Only devolve a foto só com os alunos e as habilidades pedidos (a atividade
// de uma intervenção pode ser para parte dela).
func (s *Snapshot) Only(students, skills []string) *Snapshot {
	if s == nil {
		return nil
	}
	in := func(list []string, v string) bool {
		for _, x := range list {
			if x == v {
				return true
			}
		}
		return false
	}
	out := s.Clone()
	out.SkillCodes = nil
	for _, c := range s.SkillCodes {
		if in(skills, c) {
			out.SkillCodes = append(out.SkillCodes, c)
		}
	}
	out.Students = nil
	for _, st := range s.Students {
		if in(students, st.StudentID) && in(skills, st.SkillCode) {
			out.Students = append(out.Students, st)
		}
	}
	return out
}
