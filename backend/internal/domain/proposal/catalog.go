package proposal

import "github.com/tonnarruda/didax/backend/internal/domain/school"

// O que cada nível inclui, no vocabulário da escola. Mesmo texto da página
// Módulos do backoffice (frontend/src/backoffice/format.js: CORE_FEATURES,
// MODULE_FEATURES) e da seção Planos da landing (landing-page/index.html): ao
// mudar um, mude os outros.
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
		school.ModuleGestao: {"Materiais e slides com IA", "Quiz ao vivo com telão", "Diagnóstico por habilidade BNCC",
			"Intervenções pedagógicas", "Portal dos responsáveis", "Frequência e chamada", "Boletim e fechamento de bimestre"},
		// Letramento (SPEC-023, fases 1 a 4). Mesmo texto da landing (landing-page/index.html).
		school.ModuleFluencia: {"Produção textual com correção por IA", "Redação ENEM pelas cinco competências",
			"Fluência leitora com perfis de leitor", "Intervenções de leitura e escrita", "Evolução em leitura e escrita"},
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
