package literacy

import "time"

// Rubricas DIDAX iniciais (SPEC-023 RB-04). PROVISÓRIAS: os critérios saem do
// PRD (§4 e §6.5), mas os descritores ainda não passaram pela pedagogia (D1
// do tasks.md). Ficam marcadas Provisional; a troca pelo texto revisado é
// uma versão nova de cada uma, sem mexer nas avaliações já feitas.

type criterionSpec struct {
	key, name, desc string
	weight          int
	// O que se observa em cada nível, do Inicial ao Avançado.
	levels [4]string
}

func buildCriteria(specs []criterionSpec) []Criterion {
	codes := []string{LevelInicial, LevelEmDesenvolvimento, LevelAdequado, LevelAvancado}
	out := make([]Criterion, 0, len(specs))
	for _, s := range specs {
		c := Criterion{Key: s.key, Name: s.name, Description: s.desc, Weight: s.weight}
		for i, d := range s.levels {
			c.Levels = append(c.Levels, Level{Code: codes[i], Label: MasteryLabels[codes[i]], Descriptor: d, Points: i})
		}
		out = append(out, c)
	}
	return out
}

var (
	critProposta = criterionSpec{"adequacao_proposta", "Adequação à proposta", "Atende ao tema, à finalidade e ao gênero pedidos.", 2, [4]string{
		"Foge do tema ou não reconhece o gênero pedido.",
		"Trata do tema em parte; o gênero aparece de forma incompleta.",
		"Atende ao tema e ao gênero, com pequenas fugas.",
		"Atende plenamente ao tema, à finalidade e ao gênero."}}
	critEstrutura = criterionSpec{"estrutura", "Estrutura e organização", "Partes do gênero e divisão em parágrafos ou blocos.", 2, [4]string{
		"Texto sem organização reconhecível.",
		"Algumas partes do gênero aparecem; a divisão é irregular.",
		"Partes do gênero presentes e paragrafação adequada na maior parte.",
		"Estrutura completa e bem distribuída, com progressão clara."}}
	critCoerencia = criterionSpec{"coerencia", "Coerência", "Ideias encadeadas, sem contradições, com sentido global.", 2, [4]string{
		"Ideias soltas ou contraditórias; o sentido global se perde.",
		"Há sentido global, com saltos ou repetições que atrapalham.",
		"Ideias encadeadas, com raras falhas de progressão.",
		"Ideias bem encadeadas e progressão consistente do começo ao fim."}}
	critCoesao = criterionSpec{"coesao", "Coesão", "Conectivos, retomadas e ligação entre frases e parágrafos.", 1, [4]string{
		"Frases justapostas, quase sem conectivos.",
		"Conectivos repetitivos ou mal empregados em vários pontos.",
		"Conectivos e retomadas adequados na maior parte do texto.",
		"Articulação variada e precisa entre frases e parágrafos."}}
	critVocabulario = criterionSpec{"vocabulario", "Vocabulário", "Escolha de palavras adequada ao gênero e à idade.", 1, [4]string{
		"Vocabulário muito restrito, com palavras inadequadas.",
		"Vocabulário simples, com repetições frequentes.",
		"Vocabulário adequado ao gênero, com alguma variedade.",
		"Vocabulário variado e preciso para o gênero e a finalidade."}}
	critOrtografia = criterionSpec{"ortografia_gramatica", "Ortografia e gramática", "Convenções da escrita esperadas para o ano.", 1, [4]string{
		"Muitos desvios que dificultam a leitura.",
		"Desvios frequentes, mas o texto é compreensível.",
		"Poucos desvios para o ano escolar.",
		"Domínio das convenções esperadas para o ano."}}
	critPontuacao = criterionSpec{"pontuacao", "Pontuação", "Uso de pontuação para organizar as frases.", 1, [4]string{
		"Pontuação ausente ou aleatória.",
		"Pontuação presente, com falhas frequentes.",
		"Pontuação adequada na maior parte do texto.",
		"Pontuação variada e a serviço do sentido."}}
	critEscritaPalavras = criterionSpec{"escrita_palavras", "Escrita de palavras", "Relação entre letras e sons, segmentação das palavras.", 2, [4]string{
		"Escrita com poucas correspondências entre letras e sons.",
		"Escreve palavras com trocas e junções frequentes.",
		"Escreve a maioria das palavras de forma legível e segmentada.",
		"Escreve com segurança, com poucas trocas para o ano."}}
	critArgumentacao = criterionSpec{"argumentacao", "Argumentação", "Ponto de vista claro e argumentos que o sustentam.", 2, [4]string{
		"Sem ponto de vista reconhecível.",
		"Ponto de vista presente, com argumentos fracos ou soltos.",
		"Ponto de vista claro, sustentado por argumentos pertinentes.",
		"Tese clara e argumentos bem desenvolvidos e articulados."}}
	critRepertorio = criterionSpec{"repertorio", "Repertório", "Informações e referências que sustentam o texto.", 1, [4]string{
		"Sem informações além do senso comum.",
		"Referências genéricas ou pouco relacionadas ao tema.",
		"Referências pertinentes ao tema.",
		"Referências pertinentes e bem usadas na argumentação."}}
	critAutoria = criterionSpec{"autoria", "Autoria", "Marcas próprias do autor, para além da cópia dos textos motivadores.", 1, [4]string{
		"Cópia ou paráfrase dos textos motivadores.",
		"Poucas marcas próprias.",
		"Marcas próprias em boa parte do texto.",
		"Autoria evidente na seleção e no tratamento das ideias."}}
)

// DefaultRubrics são as rubricas DIDAX que o sistema semeia. Ids fixos:
// semear de novo não duplica.
func DefaultRubrics(now time.Time) []*Rubric {
	mk := func(slug, name string, stage Stage, grades []Grade, genres []Genre, specs ...criterionSpec) *Rubric {
		id := "rub_didax_" + slug
		return &Rubric{ID: id + "_v1", RubricID: id, Version: 1, Name: name, Stage: stage, Grades: grades, Genres: genres,
			Criteria: buildCriteria(specs), Status: RubricActive, Provisional: true, CreatedBy: "didax", CreatedAt: now}
	}
	return []*Rubric{
		mk("ei_alfabetizacao", "Primeiros textos (1º e 2º ano)", StageEFIniciais, []Grade{"EF1", "EF2"}, nil,
			critProposta, critEscritaPalavras, critCoerencia, critPontuacao),
		mk("ei_narrativo", "Textos narrativos e relatos (3º ao 5º ano)", StageEFIniciais, []Grade{"EF3", "EF4", "EF5"},
			[]Genre{GenreNarrativa, GenreRelato, GenreReconto, GenreDescricao, GenreCarta},
			critProposta, critEstrutura, critCoerencia, critCoesao, critVocabulario, critOrtografia, critPontuacao),
		mk("ef_narrativo", "Narrar, relatar e descrever (6º ao 9º ano)", StageEFFinais, nil,
			[]Genre{GenreNarrativa, GenreRelato, GenreReconto, GenreDescricao, GenreCarta, GenreNoticia, GenreResumo},
			critProposta, critEstrutura, critCoerencia, critCoesao, critVocabulario, critOrtografia),
		// Carta também aqui: no 6º ao 9º ano a BNCC pede cartas de solicitação,
		// de reclamação e de leitor, que são argumentativas. Só a rubrica de
		// narrar deixava a carta argumentativa ser corrigida por critérios de
		// narração (QA IA-PROFESSOR A-39).
		mk("ef_argumentativo", "Textos de opinião (6º ao 9º ano)", StageEFFinais, nil,
			[]Genre{GenreOpiniao, GenreArtigoOpiniao, GenreCarta},
			critProposta, critArgumentacao, critEstrutura, critCoerencia, critCoesao, critOrtografia),
		mk("em_dissertativo", "Dissertativo-argumentativo formativo (Ensino Médio)", StageEM, nil,
			[]Genre{GenreDissertativoArg, GenreArtigoOpiniao, GenreOpiniao, GenreCarta},
			critProposta, critArgumentacao, critRepertorio, critEstrutura, critCoesao, critOrtografia, critAutoria),
		DefaultENEMRubric(now),
		mk("em_geral", "Outros gêneros (Ensino Médio)", StageEM, nil,
			[]Genre{GenreNarrativa, GenreRelato, GenreReconto, GenreDescricao, GenreCarta, GenreNoticia, GenreResumo},
			critProposta, critEstrutura, critCoerencia, critCoesao, critVocabulario, critOrtografia),
	}
}

// enemLevels são os seis níveis de cada competência (0 a 200 pontos).
func enemCompetency(key, name, desc string, levels [6]string) Criterion {
	c := Criterion{Key: key, Name: name, Description: desc, Weight: 1}
	for i, d := range levels {
		// O rótulo não leva os pontos: no 9º ano o aluno vê o nível sem a
		// pontuação (EN-09). Os pontos ficam em Points.
		c.Levels = append(c.Levels, Level{Code: "n" + itoa(i), Label: "Nível " + itoa(i), Descriptor: d, Points: i * 40})
	}
	return c
}

// DefaultENEMRubric é a matriz de redação do ENEM como rubrica DIDAX (SPEC-023
// EN-01). PROVISÓRIA: descritores resumidos da cartilha do participante, a
// revisar pela pedagogia contra a edição vigente antes da liberação (PRD §26).
func DefaultENEMRubric(now time.Time) *Rubric {
	id := "rub_didax_enem"
	return &Rubric{ID: id + "_v1", RubricID: id, Version: 1, Name: "Redação ENEM (5 competências)", Stage: StageEM,
		Grades: []Grade{"EF9", "EM1", "EM2", "EM3"}, Genres: []Genre{GenreDissertativoArg}, Kind: RubricENEM, MatrixYear: 2025,
		Status: RubricActive, Provisional: true, CreatedBy: "didax", CreatedAt: now,
		Criteria: []Criterion{
			enemCompetency("c1", "C1 · Norma padrão", "Domínio da modalidade escrita formal: ortografia, gramática, sintaxe e registro.", [6]string{
				"Desconhecimento da modalidade escrita formal.",
				"Domínio precário, com desvios gramaticais e de convenções diversificados e frequentes.",
				"Domínio insuficiente, com muitos desvios gramaticais e de convenções.",
				"Domínio mediano, com alguns desvios gramaticais e de convenções.",
				"Bom domínio, com poucos desvios gramaticais e de convenções.",
				"Excelente domínio; desvios só como excepcionalidade e sem reincidência."}),
			enemCompetency("c2", "C2 · Tema e repertório", "Compreensão da proposta, tipo dissertativo-argumentativo e repertório sociocultural.", [6]string{
				"Fuga ao tema ou não atendimento à estrutura dissertativo-argumentativa.",
				"Tangencia o tema ou apresenta domínio precário do tipo textual, com traços de outros tipos.",
				"Desenvolve o tema recorrendo à cópia dos textos motivadores ou com domínio insuficiente do tipo textual.",
				"Desenvolve o tema com argumentação previsível e domínio mediano do tipo textual.",
				"Desenvolve o tema com argumentação consistente e bom domínio do tipo textual; repertório pertinente.",
				"Desenvolve o tema com argumentação consistente, repertório sociocultural produtivo e excelente domínio do tipo textual."}),
			enemCompetency("c3", "C3 · Argumentação", "Seleção, relação, organização e interpretação de informações em defesa de um ponto de vista.", [6]string{
				"Informações, fatos e opiniões não relacionados ao tema e sem defesa de ponto de vista.",
				"Informações pouco relacionadas ao tema, incoerentes e sem defesa de ponto de vista.",
				"Informações relacionadas ao tema, mas desorganizadas ou contraditórias, limitadas aos textos motivadores.",
				"Informações relacionadas ao tema, limitadas aos textos motivadores e pouco organizadas.",
				"Informações relacionadas ao tema, organizadas, com indícios de autoria.",
				"Informações relacionadas ao tema, consistentes e organizadas, configurando autoria."}),
			enemCompetency("c4", "C4 · Coesão", "Mecanismos linguísticos para a construção da argumentação.", [6]string{
				"Não articula as informações.",
				"Articula as partes do texto de forma precária.",
				"Articula as partes do texto de forma insuficiente, com muitas inadequações.",
				"Articula as partes do texto de forma mediana, com inadequações e repertório pouco diversificado de recursos.",
				"Articula as partes do texto com poucas inadequações e repertório diversificado de recursos coesivos.",
				"Articula bem as partes do texto e apresenta repertório diversificado de recursos coesivos."}),
			enemCompetency("c5", "C5 · Proposta de intervenção", "Proposta de intervenção para o problema, respeitando os direitos humanos: ação, agente, meio ou modo, efeito e detalhamento.", [6]string{
				"Não apresenta proposta ou apresenta proposta não relacionada ao tema ou ao assunto.",
				"Apresenta proposta vaga, precária ou relacionada apenas ao assunto.",
				"Elabora, de forma insuficiente, proposta relacionada ao tema ou não articulada com a discussão.",
				"Elabora, de forma mediana, proposta relacionada ao tema e articulada à discussão.",
				"Elabora bem proposta relacionada ao tema e articulada à discussão.",
				"Elabora muito bem proposta detalhada, relacionada ao tema e articulada à discussão."}),
		}}
}

// argumentativeDefaults são as rubricas DIDAX de textos que argumentam.
var argumentativeDefaults = map[string]bool{
	"rub_didax_ef_argumentativo": true,
	"rub_didax_em_dissertativo":  true,
}

// DefaultRubricFor escolhe a rubrica DIDAX para uma proposta: a que serve à
// série e ao gênero e, quando mais de uma serve (carta), a do tipo de texto
// pedido (argumentar ou narrar/relatar). Vazio se nenhuma serve. A ENEM nunca
// é escolhida aqui: é da Redação ENEM.
func DefaultRubricFor(grade Grade, genre Genre, argumentative bool) string {
	var fallback string
	for _, r := range DefaultRubrics(time.Time{}) {
		if r.Kind == RubricENEM || !r.FitsGrade(grade) || !r.FitsGenre(genre) {
			continue
		}
		if argumentativeDefaults[r.RubricID] == argumentative {
			return r.RubricID
		}
		if fallback == "" {
			fallback = r.RubricID
		}
	}
	return fallback
}
