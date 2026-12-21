package backoffice

import (
	"context"
	"sort"
	"strconv"
	"time"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Analytics e Health Score (RF-008, D-16, D-24).

// Classificação do Health Score.
const (
	HealthExcellent  = "excelente"
	HealthHealthy    = "saudavel"
	HealthAttention  = "atencao"
	HealthCritical   = "critico"
	HealthOnboarding = "implantacao"
	HealthNoData     = "sem_dados"
	// diversityTarget: funcionalidades distintas para nota máxima.
	diversityTarget = 6
	// frequencyTarget: dias com uso em 30 para nota máxima.
	frequencyTarget = 20
)

// HealthFactor é uma dimensão do Health Score, com o que a explica.
type HealthFactor struct {
	Key    string
	Label  string
	Weight int // peso efetivo, depois de redistribuir as dimensões sem base
	Score  int // 0 a 100; -1 sem base
	Detail string
}

// SchoolHealth2 é a saúde operacional de uma escola (não é aprendizagem).
type SchoolHealth2 struct {
	SchoolID         string
	SchoolName       string
	OrganizationID   string
	OrganizationName string
	Status           string
	// Score de 0 a 100; -1 sem nota (implantação ou sem dados).
	Score   int
	Class   string
	Factors []HealthFactor
	// Indicadores do período (30 dias) e do anterior.
	TeachersTotal   int
	TeachersActive  int
	Students        int
	DaysActive      int
	Operations      int
	OperationsPrev  int
	Features        int
	TopFeatures     []string
	LastActivityDay string
	CreatedDaysAgo  int
}

// AnalyticsOverview são os indicadores gerais de adoção (RF-008).
type AnalyticsOverview struct {
	From, To           string
	TeachersRegistered int
	TeachersActive     int
	StudentsRegistered int
	// Produção no período, pelas operações de IA de cada funcionalidade (D-24).
	Assessments     int
	Questions       int
	LessonPlans     int
	EssaysCorrected int
	Adapted         int
	Corrections     int
	AIOperations    int
	// Comparativo com o período anterior de mesmo tamanho.
	AIOperationsPrev   int
	TeachersActivePrev int
	Schools            []SchoolHealth2
	FeatureRanking     []UsageLine
	// Distribuição da classificação.
	Distribution map[string]int
}

func classify(score int) string {
	switch {
	case score >= 80:
		return HealthExcellent
	case score >= 60:
		return HealthHealthy
	case score >= 40:
		return HealthAttention
	default:
		return HealthCritical
	}
}

// Analytics calcula os indicadores de adoção e a saúde de cada escola nos
// últimos `days` dias (padrão 30), comparando com o período anterior.
func (s *Service) Analytics(ctx context.Context, days int, orgID string) (*AnalyticsOverview, error) {
	if days <= 0 {
		days = 30
	}
	if days > 365 {
		return nil, lessonplan.Invalid("período máximo de 365 dias", lessonplan.FieldError{Field: "days", Reason: "out_of_range"})
	}
	today := s.today()
	end, _ := time.Parse(time.DateOnly, today)
	from := end.AddDate(0, 0, -(days - 1)).Format(time.DateOnly)
	prevFrom := end.AddDate(0, 0, -(2*days - 1)).Format(time.DateOnly)
	rows, err := s.usageRows(ctx, prevFrom, today)
	if err != nil {
		return nil, err
	}
	orgOf, err := s.SchoolOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	orgNames, err := s.OrganizationNames(ctx)
	if err != nil {
		return nil, err
	}
	schools, err := s.schools.ListSchools(ctx)
	if err != nil {
		return nil, err
	}
	weights := s.HealthWeightsSetting(ctx)
	newDays := s.settingInt(ctx, SettingNewSchoolDays)

	type agg struct {
		ops, opsPrev   int
		days           map[string]bool
		feats          map[usage.Feature]int
		users, usersPv map[string]bool
		last           string
	}
	bySchool := map[string]*agg{}
	get := func(id string) *agg {
		a := bySchool[id]
		if a == nil {
			a = &agg{days: map[string]bool{}, feats: map[usage.Feature]int{}, users: map[string]bool{}, usersPv: map[string]bool{}}
			bySchool[id] = a
		}
		return a
	}
	out := &AnalyticsOverview{From: from, To: today, Distribution: map[string]int{}}
	featLines := map[string]*UsageLine{}
	for _, d := range rows {
		if orgID != "" && orgOf[d.TenantID] != orgID {
			continue
		}
		a := get(d.TenantID)
		ok := d.Count - d.Errors
		if d.Day < from {
			a.opsPrev += d.Count
			out.AIOperationsPrev += d.Count
			if d.UserID != "" && ok > 0 {
				a.usersPv[d.UserID] = true
			}
			continue
		}
		a.ops += d.Count
		a.days[d.Day] = true
		a.feats[d.Feature] += d.Count
		if d.Day > a.last {
			a.last = d.Day
		}
		if d.UserID != "" && ok > 0 {
			a.users[d.UserID] = true
		}
		out.AIOperations += d.Count
		switch d.Feature {
		case usage.FeatureAssessment:
			out.Assessments += ok
		case usage.FeatureQuestions:
			out.Questions += ok
		case usage.FeaturePlanGenerate, usage.FeaturePlanAnnual, usage.FeaturePlanSequence:
			out.LessonPlans += ok
		case usage.FeatureLiteracyEvaluate, usage.FeatureLiteracyEnem:
			out.EssaysCorrected += ok
		case usage.FeatureMaterial, usage.FeaturePlanTransform, usage.FeatureRecovery:
			out.Adapted += ok
		case usage.FeatureScanGrade, usage.FeatureOpenGrade, usage.FeatureOpenGradeBatch:
			out.Corrections += ok
		}
		l := featLines[string(d.Feature)]
		if l == nil {
			l = &UsageLine{Key: string(d.Feature), Label: FeatureLabel(d.Feature)}
			featLines[string(d.Feature)] = l
		}
		l.add(d, 0)
	}
	for _, l := range featLines {
		out.FeatureRanking = append(out.FeatureRanking, *l)
	}
	sort.Slice(out.FeatureRanking, func(i, j int) bool { return out.FeatureRanking[i].Operations > out.FeatureRanking[j].Operations })

	now := s.clock.Now()
	for _, sc := range schools {
		if orgID != "" && orgOf[sc.ID] != orgID {
			continue
		}
		users, err := s.users.ListUsersByTenant(ctx, sc.ID)
		if err != nil {
			return nil, err
		}
		a := get(sc.ID)
		h := SchoolHealth2{
			SchoolID: sc.ID, SchoolName: sc.Name, Status: string(sc.Status),
			OrganizationID: orgOf[sc.ID], OrganizationName: orgNames[orgOf[sc.ID]],
			DaysActive: len(a.days), Operations: a.ops, OperationsPrev: a.opsPrev, Features: len(a.feats), LastActivityDay: a.last,
		}
		if !sc.CreatedAt.IsZero() {
			h.CreatedDaysAgo = int(now.Sub(sc.CreatedAt).Hours() / 24)
		}
		activePrev := 0
		for _, u := range users {
			switch u.Role {
			case lessonplan.RoleProfessor:
				if u.Status.Effective() == domainid.StatusActive {
					h.TeachersTotal++
					if a.users[u.ID] {
						h.TeachersActive++
					}
					if a.usersPv[u.ID] {
						activePrev++
					}
				}
			case lessonplan.RoleStudent:
				h.Students++
			}
		}
		out.TeachersRegistered += h.TeachersTotal
		out.TeachersActive += h.TeachersActive
		out.TeachersActivePrev += activePrev
		out.StudentsRegistered += h.Students
		type fc struct {
			f usage.Feature
			n int
		}
		var top []fc
		for f, n := range a.feats {
			top = append(top, fc{f, n})
		}
		sort.Slice(top, func(i, j int) bool { return top[i].n > top[j].n })
		for i := 0; i < len(top) && i < 3; i++ {
			h.TopFeatures = append(h.TopFeatures, FeatureLabel(top[i].f))
		}
		h.Score, h.Class, h.Factors = healthScore(h, weights, sc.Status == school.StatusSuspended, newDays)
		out.Distribution[h.Class]++
		out.Schools = append(out.Schools, h)
	}
	sort.SliceStable(out.Schools, func(i, j int) bool {
		if out.Schools[i].Score != out.Schools[j].Score {
			return out.Schools[i].Score < out.Schools[j].Score
		}
		return out.Schools[i].SchoolName < out.Schools[j].SchoolName
	})
	return out, nil
}

// healthScore aplica o D-16. Dimensão sem base sai do cálculo e o peso dela
// vai para as outras, na proporção. Escola nova fica em implantação; sem
// professor e sem uso, sem dados — nunca nota zero automática (RF-008).
func healthScore(h SchoolHealth2, w HealthWeights, suspended bool, newDays int) (int, string, []HealthFactor) {
	pct := func(a, b int) int {
		if b <= 0 {
			return -1
		}
		v := a * 100 / b
		if v > 100 {
			v = 100
		}
		return v
	}
	growth := -1
	switch {
	case h.OperationsPrev > 0:
		growth = h.Operations * 50 / h.OperationsPrev
		if growth > 100 {
			growth = 100
		}
	case h.Operations > 0:
		growth = 100
	}
	factors := []HealthFactor{
		{Key: "professores", Label: "Professores ativos", Weight: w.Teachers, Score: pct(h.TeachersActive, h.TeachersTotal),
			Detail: itoa(h.TeachersActive) + " de " + itoa(h.TeachersTotal) + " professores usaram a IA no período"},
		{Key: "frequencia", Label: "Frequência de utilização", Weight: w.Frequency, Score: pct(h.DaysActive, frequencyTarget),
			Detail: itoa(h.DaysActive) + " dias com uso (meta " + itoa(frequencyTarget) + ")"},
		{Key: "diversidade", Label: "Diversidade de funcionalidades", Weight: w.Diversity, Score: pct(h.Features, diversityTarget),
			Detail: itoa(h.Features) + " funcionalidades distintas (meta " + itoa(diversityTarget) + ")"},
		{Key: "evolucao", Label: "Evolução da utilização", Weight: w.Growth, Score: growth,
			Detail: itoa(h.Operations) + " operações contra " + itoa(h.OperationsPrev) + " no período anterior"},
	}
	if h.TeachersTotal == 0 {
		// Sem professor ativo, frequência e diversidade não dizem nada do tamanho da escola.
		factors[0].Detail = "nenhum professor com conta ativa"
	}
	if suspended {
		for i := range factors {
			factors[i].Weight = 0
		}
		return -1, HealthNoData, factors
	}
	if newDays > 0 && h.CreatedDaysAgo < newDays {
		return -1, HealthOnboarding, factors
	}
	if h.TeachersTotal == 0 && h.Operations == 0 && h.OperationsPrev == 0 {
		return -1, HealthNoData, factors
	}
	total := 0
	for _, f := range factors {
		if f.Score >= 0 {
			total += f.Weight
		}
	}
	if total == 0 {
		return -1, HealthNoData, factors
	}
	sum := 0
	assigned := 0
	for i := range factors {
		if factors[i].Score < 0 {
			factors[i].Weight = 0
			continue
		}
		eff := factors[i].Weight * 100 / total
		factors[i].Weight = eff
		assigned += eff
		sum += factors[i].Score * eff
	}
	// Arredondamento: o que sobrou vai para a primeira dimensão com base.
	for i := range factors {
		if factors[i].Score >= 0 && assigned < 100 {
			sum += factors[i].Score * (100 - assigned)
			factors[i].Weight += 100 - assigned
			break
		}
	}
	score := (sum + 50) / 100
	return score, classify(score), factors
}

func itoa(n int) string { return strconv.Itoa(n) }
