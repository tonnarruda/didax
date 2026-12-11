package proposal

import "github.com/tonnarruda/didax/backend/internal/domain/school"

// O que cada nível inclui, no vocabulário da escola. Mesmo texto da página
// Módulos do backoffice (frontend/src/backoffice/format.js: CORE_FEATURES,
// MODULE_FEATURES): ao mudar um, mude o outro.
var (
	coreFeatures = []string{
		"Planos de aula com IA alinhados à BNCC",
		"Avaliações e banco de questões",
		"Correção automática por foto e IA",
		"Turmas, notas e relatórios",
		"Tuco, assistente de IA",
		"Calendário escolar",
	}
	moduleFeatures = map[school.Module][]string{
		school.ModuleEngajamento: {"Materiais e slides com IA", "Quiz ao vivo com telão", "Diagnóstico por habilidade BNCC", "Intervenções pedagógicas"},
		school.ModuleFamilia:     {"Portal dos responsáveis"},
		school.ModuleVidaEscolar: {"Frequência e chamada", "Boletim e fechamento de bimestre"},
		// Do Letramento, só a fluência existe hoje: a proposta não promete o resto.
		school.ModuleFluencia: {"Avaliação de fluência leitora"},
	}
)

// Features lista o que a escola recebe: o núcleo, os módulos do nível e o
// Letramento, se contratado.
func Features(pkg string, fluency bool) []string {
	out := append([]string{}, coreFeatures...)
	mods, _ := school.PackageModules(pkg)
	if fluency {
		mods = school.WithFluency(mods)
	}
	for _, m := range mods {
		out = append(out, moduleFeatures[m]...)
	}
	return out
}
