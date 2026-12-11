package main

import lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"

// Níveis de desempenho de uma redação.
const (
	otimo = iota
	bom
	regular
	ruim
)

// essay é uma redação de um nível: o texto, três trechos citados como
// evidência (sempre literais do texto) e o que a correção destaca.
type essay struct {
	text       string
	quotes     [3]string
	strength   string
	difficulty string
	next       string
}

// writingTask é uma proposta aplicada a uma ou mais séries, com uma redação
// por nível (ótimo, bom, regular, ruim).
type writingTask struct {
	slug, title, theme string
	genre              lit.Genre
	rubric             string // RubricID
	enem               bool
	essays             [4]essay
	extra              *essay // quinta redação (nível ruim), quando os cinco entregam
}

// Níveis por critério para cada desempenho (I inicial, D em desenvolvimento,
// A adequado, V avançado); ENEM: nível 0 a 5 de C1 a C5.
var rubricLevels = map[string][4]map[string]string{
	"rub_didax_ei_alfabetizacao": {
		{"adequacao_proposta": "V", "escrita_palavras": "V", "coerencia": "V", "pontuacao": "A"},
		{"adequacao_proposta": "A", "escrita_palavras": "D", "coerencia": "D", "pontuacao": "D"}, // alfabetização: o "bom" ainda troca letras
		{"adequacao_proposta": "A", "escrita_palavras": "D", "coerencia": "D", "pontuacao": "I"},
		{"adequacao_proposta": "D", "escrita_palavras": "I", "coerencia": "I", "pontuacao": "I"},
	},
	"rub_didax_ei_narrativo": {
		{"adequacao_proposta": "V", "estrutura": "V", "coerencia": "V", "coesao": "A", "vocabulario": "V", "ortografia_gramatica": "A", "pontuacao": "A"},
		{"adequacao_proposta": "A", "estrutura": "A", "coerencia": "A", "coesao": "D", "vocabulario": "A", "ortografia_gramatica": "A", "pontuacao": "D"},
		{"adequacao_proposta": "A", "estrutura": "D", "coerencia": "D", "coesao": "D", "vocabulario": "D", "ortografia_gramatica": "D", "pontuacao": "I"},
		{"adequacao_proposta": "D", "estrutura": "I", "coerencia": "D", "coesao": "I", "vocabulario": "I", "ortografia_gramatica": "I", "pontuacao": "I"},
	},
	"rub_didax_ef_argumentativo": {
		{"adequacao_proposta": "V", "argumentacao": "V", "estrutura": "V", "coerencia": "V", "coesao": "A", "ortografia_gramatica": "A"},
		{"adequacao_proposta": "A", "argumentacao": "A", "estrutura": "A", "coerencia": "A", "coesao": "D", "ortografia_gramatica": "A"},
		{"adequacao_proposta": "A", "argumentacao": "A", "estrutura": "A", "coerencia": "A", "coesao": "D", "ortografia_gramatica": "D"}, // 9º ano: o regular já estrutura bem
		{"adequacao_proposta": "D", "argumentacao": "I", "estrutura": "I", "coerencia": "D", "coesao": "I", "ortografia_gramatica": "I"},
	},
	"rub_didax_em_dissertativo": {
		{"adequacao_proposta": "V", "argumentacao": "V", "repertorio": "V", "estrutura": "V", "coesao": "A", "ortografia_gramatica": "V", "autoria": "A"},
		{"adequacao_proposta": "A", "argumentacao": "A", "repertorio": "D", "estrutura": "A", "coesao": "A", "ortografia_gramatica": "A", "autoria": "D"},
		{"adequacao_proposta": "A", "argumentacao": "D", "repertorio": "I", "estrutura": "D", "coesao": "D", "ortografia_gramatica": "D", "autoria": "D"},
		{"adequacao_proposta": "D", "argumentacao": "I", "repertorio": "I", "estrutura": "I", "coesao": "I", "ortografia_gramatica": "D", "autoria": "I"},
	},
}

var enemLevels = [4][5]int{
	{5, 5, 4, 5, 5}, // 960
	{4, 4, 3, 4, 4}, // 760
	{3, 3, 2, 3, 2}, // 520
	{2, 2, 1, 2, 1}, // 320
}

// ---------------------------------------------------------------- 1º ano

var ef1Tasks = []writingTask{
	{slug: "meu_bicho", title: "Meu bicho de estimação", theme: "Escreva sobre um bicho de que você gosta", genre: lit.GenreRelato, rubric: "rub_didax_ei_alfabetizacao",
		essays: [4]essay{
			{text: "Eu tenho um cachorro chamado Pipoca. Ele é marrom e tem a orelha grande. O Pipoca gosta de correr no quintal e de comer biscoito. Quando eu chego da escola, ele pula em mim. Eu amo o Pipoca.",
				quotes:   [3]string{"Eu tenho um cachorro chamado Pipoca", "O Pipoca gosta de correr no quintal e de comer biscoito", "Quando eu chego da escola, ele pula em mim"},
				strength: "Texto completo, com começo, meio e fim", difficulty: "Pode variar mais o começo das frases", next: "Contar uma aventura do Pipoca"},
			{text: "Eu tenho um gato. O nome dele é Fumaça. Ele é cinza e dorme no sofá. O Fumaça gosta de brincar com bolinha. Eu gosto dele",
				quotes:   [3]string{"O nome dele é Fumaça", "Ele é cinza e dorme no sofá", "O Fumaça gosta de brincar com bolinha"},
				strength: "Escreve as palavras com segurança", difficulty: "Esqueceu o ponto final", next: "Revisar a pontuação no fim do texto"},
			{text: "eu tenho um pexe ele é laranja ele mora no aquario eu dou comida pra ele todo dia e ele nada muito rapido",
				quotes:   [3]string{"eu tenho um pexe", "ele mora no aquario", "eu dou comida pra ele todo dia"},
				strength: "Escreveu sobre o tema pedido", difficulty: "Frases sem pontuação e trocas de letras", next: "Separar as frases com ponto e letra maiúscula"},
			{text: "o cacoro e bonito ele brica comigo ele come racao e bebe agua o cacoro dorme na casinha dele e eu gosto do cacoro",
				quotes:   [3]string{"o cacoro e bonito", "ele brica comigo", "cacoro e bonito ele brica"},
				strength: "Começou a escrever frases", difficulty: "Muitas trocas e omissões de letras", next: "Trabalhar a relação entre letras e sons com palavras do texto"},
		}},
	{slug: "passeio", title: "Um passeio divertido", theme: "Conte um passeio que você fez", genre: lit.GenreRelato, rubric: "rub_didax_ei_alfabetizacao",
		essays: [4]essay{
			{text: "No domingo, eu fui ao parque com a minha avó. Nós andamos de bicicleta e vimos patos no lago. Depois, a vovó comprou pipoca para mim. Foi o melhor passeio do mês!",
				quotes:   [3]string{"No domingo, eu fui ao parque com a minha avó", "Nós andamos de bicicleta e vimos patos no lago", "Foi o melhor passeio do mês!"},
				strength: "Conta o passeio em ordem, com detalhes", difficulty: "Pode dizer o que sentiu em mais partes", next: "Escrever um bilhete contando o passeio a um amigo"},
			{text: "Eu fui na praia com a minha família. Eu fiz um castelo de areia. A água estava gelada. Depois nós comemos milho",
				quotes:   [3]string{"Eu fui na praia com a minha família", "Eu fiz um castelo de areia", "A água estava gelada"},
				strength: "Frases claras e em ordem", difficulty: "Faltou o ponto final", next: "Usar palavras como depois e então para ligar as partes"},
			{text: "eu fui no sitio do meu tio la tem cavalo eu andei no cavalo e dei capim pra vaca foi legau",
				quotes:   [3]string{"eu fui no sitio do meu tio", "la tem cavalo", "foi legau"},
				strength: "Relata o passeio", difficulty: "Sem pontuação e com trocas como legau", next: "Reescrever o texto em frases separadas"},
			{text: "eu fui no parqi e brinquei no balanso e no escoregador eu brinquei com a minha prima e depois nos fomos para casa",
				quotes:   [3]string{"eu fui no parqi", "e brinquei", "parqi e brinquei"},
				strength: "Escreve uma frase com sentido", difficulty: "Texto muito curto e com trocas de letras", next: "Desenhar o passeio e escrever uma frase para cada parte"},
		}},
}

// ---------------------------------------------------------------- 5º ano

var ef5Tasks = []writingTask{
	{slug: "objeto_perdido", title: "O objeto perdido", theme: "Narrativa: um objeto perdido muda o dia de alguém", genre: lit.GenreNarrativa, rubric: "rub_didax_ei_narrativo",
		essays: [4]essay{
			{text: "Naquela manhã chuvosa, Bia percebeu que o relógio do avô tinha sumido da mochila. O coração disparou: era a única lembrança que ela tinha dele. Durante o recreio, refez todo o caminho, olhou embaixo das carteiras e perguntou aos colegas. Já estava quase desistindo quando o zelador, seu Antônio, apareceu com um pacotinho na mão. Tinha encontrado o relógio perto do bebedouro. Bia agradeceu tanto que o seu Antônio ficou vermelho. Desde então, ela guarda o relógio numa caixinha e lembra que pedir ajuda também é uma forma de coragem.",
				quotes:   [3]string{"Bia percebeu que o relógio do avô tinha sumido da mochila", "Já estava quase desistindo quando o zelador, seu Antônio, apareceu", "pedir ajuda também é uma forma de coragem"},
				strength: "Narrativa com conflito, suspense e desfecho bem construídos", difficulty: "Pode variar ainda mais os conectivos", next: "Escrever a mesma história do ponto de vista do seu Antônio"},
			{text: "Um dia o Lucas perdeu a chave de casa quando voltava da escola. Ele ficou muito preocupado porque a mãe só chegava à noite. Ele voltou pela rua procurando a chave. Depois foi na padaria e perguntou se alguém tinha achado. A moça da padaria tinha guardado a chave. O Lucas ficou feliz e prometeu prestar mais atenção nas coisas dele",
				quotes:   [3]string{"o Lucas perdeu a chave de casa quando voltava da escola", "A moça da padaria tinha guardado a chave", "prometeu prestar mais atenção nas coisas dele"},
				strength: "História completa e fácil de acompanhar", difficulty: "Repete o nome do personagem e esquece o ponto final", next: "Trocar repetições por pronomes e sinônimos"},
			{text: "o Pedro perdeu a bola dele no parque ele procurou e não achou. ai ele foi pra casa triste e a mãe falou que ia comprar outra. ai no outro dia ele achou a bola no parque. fim",
				quotes:   [3]string{"o Pedro perdeu a bola dele no parque", "ai ele foi pra casa triste", "ai no outro dia ele achou a bola no parque"},
				strength: "Tem começo, meio e fim", difficulty: "Repetição de ai e pouco detalhe", next: "Descrever o que o Pedro sentiu e onde a bola estava"},
			{text: "eu perdi meu estojo na escola e procurei na sala e a professora achou e eu fiquei feliz e fui embora pra casa",
				quotes:   [3]string{"eu perdi meu estojo na escola", "a professora achou", "e eu fiquei feliz e fui embora"},
				strength: "Relaciona o texto ao tema", difficulty: "Uma frase só, ligada por e, sem desenvolvimento", next: "Planejar a história em três partes antes de escrever"},
		}},
	{slug: "carta_prefeito", title: "Uma carta para o prefeito", theme: "Carta: um problema do bairro e uma sugestão", genre: lit.GenreCarta, rubric: "rub_didax_ei_narrativo",
		essays: [4]essay{
			{text: "Senhor prefeito, meu nome é Felipe e estudo no 5º ano. Escrevo para falar da praça da Rua das Flores. Os brinquedos estão quebrados e, à noite, a praça fica escura, por isso as famílias deixaram de ir lá. Eu e meus colegas fizemos uma pesquisa e descobrimos que trinta crianças moram perto da praça. Sugerimos consertar o escorregador e colocar mais postes de luz. Assim, a praça voltaria a ser um lugar de encontro. Agradeço a atenção. Atenciosamente, Felipe.",
				quotes:   [3]string{"Escrevo para falar da praça da Rua das Flores", "descobrimos que trinta crianças moram perto da praça", "Sugerimos consertar o escorregador e colocar mais postes de luz"},
				strength: "Carta completa, com problema, dado e sugestão", difficulty: "Pode desenvolver mais uma consequência do problema", next: "Escrever um texto de opinião sobre o mesmo tema"},
			{text: "Querido prefeito, eu moro perto da escola e a rua tem muitos buracos. Quando chove a rua enche de água e as crianças molham o sapato. Eu queria pedir para o senhor arrumar a rua. Obrigada. Giovana",
				quotes:   [3]string{"a rua tem muitos buracos", "Quando chove a rua enche de água", "Eu queria pedir para o senhor arrumar a rua"},
				strength: "Apresenta o problema e o pedido", difficulty: "Faltam vírgulas e uma sugestão mais detalhada", next: "Explicar por que o pedido é importante para o bairro"},
			{text: "prefeito a minha rua tem lixo no chão e é feio. as pessoas jogam lixo e o caminhão não passa. o senhor pode mandar o caminhão. tchau",
				quotes:   [3]string{"a minha rua tem lixo no chão e é feio", "as pessoas jogam lixo e o caminhão não passa", "o senhor pode mandar o caminhão"},
				strength: "Identifica um problema real", difficulty: "Estrutura de carta incompleta e sem maiúsculas", next: "Estudar as partes da carta: saudação, assunto, pedido e despedida"},
			{text: "prefeito eu quero um parque novo porque o parque e ruim e os brinquedos estao velhos e quebrados e as criancas nao vao mais la",
				quotes:   [3]string{"eu quero um parque novo", "porque o parque e ruim", "prefeito eu quero"},
				strength: "Faz um pedido", difficulty: "Texto muito curto, sem explicar o problema", next: "Listar o que está ruim no parque antes de escrever"},
		}},
}

// ---------------------------------------------------------------- 9º ano

var ef9Tasks = []writingTask{
	{slug: "celular_escola", title: "Celular na sala de aula", theme: "Artigo de opinião: o celular deve ser proibido na sala de aula?", genre: lit.GenreArtigoOpiniao, rubric: "rub_didax_ef_argumentativo",
		essays: [4]essay{
			{text: "A proibição do celular em sala de aula, adotada por várias redes de ensino, divide opiniões. Na minha visão, a medida é necessária, desde que acompanhada de educação digital. Em primeiro lugar, as notificações constantes interrompem a concentração, e estudos mostram que voltar ao foco pode levar vários minutos. Além disso, o celular facilita a comparação e a exposição nas redes, o que aumenta a ansiedade entre os adolescentes. Por outro lado, a tecnologia pode ser uma aliada quando usada com objetivo, como em pesquisas orientadas pelo professor. Portanto, proibir o uso livre e planejar momentos de uso pedagógico é o caminho mais equilibrado.",
				quotes:   [3]string{"Na minha visão, a medida é necessária, desde que acompanhada de educação digital", "as notificações constantes interrompem a concentração", "proibir o uso livre e planejar momentos de uso pedagógico é o caminho mais equilibrado"},
				strength: "Tese clara, argumentos desenvolvidos e contra-argumento", difficulty: "Pode citar a fonte dos estudos", next: "Produzir uma dissertação no modelo ENEM sobre o tema"},
			{text: "Eu acho que o celular deve ser proibido na sala de aula. Primeiro, porque os alunos ficam distraídos com jogos e mensagens e não prestam atenção na explicação. Segundo, porque algumas pessoas usam o celular para colar na prova. Mas o celular também pode ajudar em pesquisas. Por isso, o professor poderia deixar usar só quando for para estudar.",
				quotes:   [3]string{"Eu acho que o celular deve ser proibido na sala de aula", "os alunos ficam distraídos com jogos e mensagens", "o professor poderia deixar usar só quando for para estudar"},
				strength: "Opinião clara com dois argumentos", difficulty: "Argumentos pouco desenvolvidos", next: "Explicar cada argumento com um exemplo"},
			{text: "Na minha opinião o celular não deveria ser proibido porque todo mundo usa celular hoje em dia e é importante. Também da pra pesquisar as coisas. Os professores não gostam mas o celular é muito útil e a gente precisa dele. Então não deve proibir.",
				quotes:   [3]string{"todo mundo usa celular hoje em dia e é importante", "Também da pra pesquisar as coisas", "Então não deve proibir"},
				strength: "Apresenta um ponto de vista", difficulty: "Argumentos genéricos e repetidos", next: "Diferenciar opinião de argumento com dados ou exemplos"},
			{text: "o celular e bom e ruim. tem gente que usa e tem gente que nao usa. eu uso o celular pra jogar e falar com meus amigo.",
				quotes:   [3]string{"o celular e bom e ruim", "tem gente que usa e tem gente que nao usa", "eu uso o celular pra jogar"},
				strength: "Relaciona o tema à própria experiência", difficulty: "Não assume posição nem argumenta", next: "Escolher um lado e escrever uma razão para ele"},
		}},
	{slug: "ultimo_ano", title: "O que levo do Ensino Fundamental", theme: "Relato: um aprendizado marcante dos últimos anos", genre: lit.GenreArtigoOpiniao, rubric: "rub_didax_ef_argumentativo",
		essays: [4]essay{
			{text: "Ao terminar o Ensino Fundamental, percebo que o aprendizado mais importante não esteve em uma disciplina, mas na convivência. Defendo que a escola ensina, sobretudo, a lidar com a diferença. No projeto de ciências do 8º ano, por exemplo, meu grupo reunia colegas com opiniões opostas, e só concluímos o trabalho quando aprendemos a ouvir antes de responder. Esse exercício, repetido em debates e trabalhos, preparou-nos para conflitos que vão muito além da sala de aula. Assim, mais do que conteúdos, levo a certeza de que dialogar é uma habilidade que se aprende.",
				quotes:   [3]string{"Defendo que a escola ensina, sobretudo, a lidar com a diferença", "só concluímos o trabalho quando aprendemos a ouvir antes de responder", "dialogar é uma habilidade que se aprende"},
				strength: "Tese original sustentada por exemplo bem escolhido", difficulty: "A conclusão poderia retomar o exemplo", next: "Ampliar o texto com um segundo argumento"},
			{text: "O que eu levo do Ensino Fundamental são os amigos e a vontade de estudar. Nos primeiros anos eu não gostava de ler, mas a professora do 6º ano me apresentou livros de aventura e eu mudei de ideia. Hoje eu leio bastante. Acho que a escola serve para descobrir do que a gente gosta.",
				quotes:   [3]string{"a professora do 6º ano me apresentou livros de aventura", "Hoje eu leio bastante", "a escola serve para descobrir do que a gente gosta"},
				strength: "Relato claro com uma ideia central", difficulty: "Argumentação ainda pouco desenvolvida", next: "Explicar por que essa descoberta foi importante"},
			{text: "Eu aprendi muitas coisas no fundamental como matematica portugues e ciencias. Teve coisas boas e ruins. Os professores ajudaram. Agora vou pro ensino medio e vai ser diferente.",
				quotes:   [3]string{"Eu aprendi muitas coisas no fundamental", "Teve coisas boas e ruins", "Agora vou pro ensino medio e vai ser diferente"},
				strength: "Relaciona o texto ao tema", difficulty: "Ideias soltas, sem um aprendizado marcante", next: "Escolher um único momento e desenvolvê-lo"},
			{text: "a escola e legal mais tem muita prova. eu gostei do recreio e dos meus amigos. as vezes era chato mais as vezes era bom.",
				quotes:   [3]string{"a escola e legal mais tem muita prova", "eu gostei do recreio", "tem muita prova"},
				strength: "Expressa uma opinião sobre a escola", difficulty: "Texto muito curto e fora da proposta", next: "Reler a proposta e planejar o texto em tópicos"},
		}},
}

// ------------------------------------------------- Ensino Médio (formativo)

var emWritingTask = writingTask{slug: "voluntariado", title: "Voluntariado na escola", theme: "Artigo de opinião: o voluntariado deveria fazer parte do currículo?", genre: lit.GenreArtigoOpiniao, rubric: "rub_didax_em_dissertativo",
	essays: [4]essay{
		{text: "Incluir o voluntariado no currículo do Ensino Médio pode parecer contraditório, já que o trabalho voluntário pressupõe escolha. Ainda assim, defendo a proposta, desde que o estudante escolha a causa. Experiências como a da Agenda 2030 da ONU mostram que jovens envolvidos em projetos comunitários desenvolvem empatia e senso de pertencimento. Além disso, o contato com realidades diferentes ajuda a escolher uma carreira com mais consciência. A escola, portanto, não imporia uma tarefa, mas abriria portas que muitos alunos nunca encontrariam sozinhos.",
			quotes:   [3]string{"defendo a proposta, desde que o estudante escolha a causa", "jovens envolvidos em projetos comunitários desenvolvem empatia", "não imporia uma tarefa, mas abriria portas"},
			strength: "Tese com ressalva, repertório pertinente e conclusão autoral", difficulty: "O repertório poderia ser mais detalhado", next: "Treinar o mesmo tema no formato ENEM"},
		{text: "Acredito que o voluntariado deveria fazer parte do currículo escolar. Ao ajudar outras pessoas, o aluno aprende a trabalhar em grupo e a valorizar o que tem. Além disso, muitas instituições precisam de ajuda, como asilos e ONGs. No entanto, é preciso que a escola organize as atividades para que não atrapalhem os estudos. Dessa forma, todos ganham.",
			quotes:   [3]string{"Acredito que o voluntariado deveria fazer parte do currículo escolar", "o aluno aprende a trabalhar em grupo", "é preciso que a escola organize as atividades"},
			strength: "Posição clara e texto bem organizado", difficulty: "Falta repertório que sustente os argumentos", next: "Buscar um dado ou exemplo real para cada argumento"},
		{text: "O voluntariado é importante porque ajuda as pessoas. Muitas pessoas precisam de ajuda no Brasil. Se a escola colocar no currículo os alunos vão ajudar mais. Mas alguns alunos não vão querer. Então a escola tem que pensar bem.",
			quotes:   [3]string{"O voluntariado é importante porque ajuda as pessoas", "Muitas pessoas precisam de ajuda no Brasil", "Mas alguns alunos não vão querer"},
			strength: "Reconhece um ponto contrário", difficulty: "Argumentos circulares e sem desenvolvimento", next: "Usar conectivos para relacionar causa e consequência"},
		{text: "eu acho que nao porque os alunos ja tem muita coisa pra fazer e nao tem tempo. o voluntariado e bom mais nao precisa ser obrigado",
			quotes:   [3]string{"os alunos ja tem muita coisa pra fazer", "nao tem tempo", "nao precisa ser obrigado"},
			strength: "Assume uma posição", difficulty: "Texto curto, sem estrutura de introdução e conclusão", next: "Planejar o texto em introdução, desenvolvimento e conclusão"},
	},
	extra: &essay{text: "voluntario e quando a pessoa ajuda sem ganhar nada. na escola nao da certo porque ninguem vai querer ir. e melhor cada um decidir.",
		quotes:   [3]string{"voluntario e quando a pessoa ajuda sem ganhar nada", "na escola nao da certo porque ninguem vai querer ir", "e melhor cada um decidir"},
		strength: "Define o conceito do tema", difficulty: "Argumento sem sustentação e desvios de norma", next: "Reescrever com um argumento desenvolvido por parágrafo"}}

// ------------------------------------------------------------------ ENEM

var enemTasks = []writingTask{
	{slug: "saude_mental", title: "Simulado · Saúde mental dos jovens", theme: "Os desafios para a promoção da saúde mental dos jovens no Brasil", genre: lit.GenreDissertativoArg, rubric: "rub_didax_enem", enem: true,
		essays: [4]essay{
			{text: "Segundo a Organização Mundial da Saúde, a depressão está entre as principais causas de adoecimento na adolescência. No Brasil, esse cenário revela que a saúde mental dos jovens ainda é tratada como tema secundário, seja pela falta de atendimento especializado, seja pelo estigma que cerca o sofrimento psíquico.\n\nEm primeiro lugar, a escassez de psicólogos na rede pública dificulta o diagnóstico precoce. Embora a Lei 13.935, de 2019, preveja esses profissionais nas escolas, sua aplicação ainda é desigual entre os estados.\n\nAlém disso, o preconceito impede que muitos jovens peçam ajuda. Como afirma o sociólogo Erving Goffman, o estigma reduz o indivíduo a uma marca negativa, o que leva ao silêncio.\n\nPortanto, cabe ao Ministério da Educação, em parceria com as secretarias estaduais, garantir a presença de psicólogos nas escolas, por meio de concursos e formação continuada, a fim de acolher os estudantes. Paralelamente, a mídia deve promover campanhas que combatam o estigma.",
				quotes:   [3]string{"a saúde mental dos jovens ainda é tratada como tema secundário", "Embora a Lei 13.935, de 2019, preveja esses profissionais nas escolas", "cabe ao Ministério da Educação, em parceria com as secretarias estaduais, garantir a presença de psicólogos nas escolas"},
				strength: "Repertório legitimado e proposta completa", difficulty: "O segundo argumento pode ser mais aprofundado", next: "Manter o padrão e variar os conectivos entre parágrafos"},
			{text: "A saúde mental dos jovens brasileiros é um problema cada vez mais discutido. Muitos adolescentes sofrem com ansiedade e depressão, mas não recebem o cuidado necessário.\n\nUm dos motivos é a falta de profissionais de psicologia nas escolas e nos postos de saúde. Sem atendimento, os jovens não conseguem tratamento no início do problema.\n\nOutro motivo é o uso excessivo das redes sociais, que faz os jovens se compararem com vidas perfeitas e se sentirem inferiores.\n\nDessa forma, o governo deve contratar mais psicólogos para as escolas, para que os alunos tenham onde buscar ajuda. Além disso, as famílias devem conversar mais com os filhos.",
				quotes:   [3]string{"Muitos adolescentes sofrem com ansiedade e depressão", "o uso excessivo das redes sociais, que faz os jovens se compararem com vidas perfeitas", "o governo deve contratar mais psicólogos para as escolas"},
				strength: "Estrutura dissertativa clara", difficulty: "Repertório pouco legitimado e proposta sem detalhamento", next: "Detalhar a proposta: agente, ação, meio e finalidade"},
			{text: "Hoje em dia muitos jovens tem problemas de saúde mental. Isso acontece por causa da pressão da escola, da família e das redes sociais.\n\nOs jovens ficam muito tempo no celular e isso faz mal. Também tem muita cobrança para passar no vestibular.\n\nPor isso é importante cuidar da saúde mental. O governo tem que fazer alguma coisa para ajudar os jovens.",
				quotes:   [3]string{"muitos jovens tem problemas de saúde mental", "Também tem muita cobrança para passar no vestibular", "O governo tem que fazer alguma coisa para ajudar os jovens"},
				strength: "Compreende o tema", difficulty: "Argumentos superficiais e proposta vaga", next: "Desenvolver cada causa com explicação e exemplo"},
			{text: "a saude mental e importante pra todo mundo. os jovens tem que se cuidar e fazer exercicio e dormir bem. se a pessoa estiver triste tem que falar com alguem.",
				quotes:   [3]string{"a saude mental e importante pra todo mundo", "os jovens tem que se cuidar e fazer exercicio", "tem que falar com alguem"},
				strength: "Aborda o tema", difficulty: "Sem estrutura dissertativa e com desvios de norma", next: "Estudar a estrutura da redação ENEM em quatro parágrafos"},
		}},
	{slug: "desinformacao", title: "Simulado · Desinformação nas redes", theme: "Caminhos para combater a desinformação nas redes sociais no Brasil", genre: lit.GenreDissertativoArg, rubric: "rub_didax_enem", enem: true,
		essays: [4]essay{
			{text: "Na obra 1984, George Orwell descreve uma sociedade em que a verdade é manipulada para controlar a população. Embora ficcional, o cenário dialoga com o Brasil atual, em que a desinformação nas redes sociais ameaça o debate público, seja pela lógica dos algoritmos, seja pela baixa educação midiática.\n\nDe início, as plataformas priorizam conteúdos que geram engajamento, e notícias falsas, por apelarem à emoção, circulam mais depressa que as verdadeiras, como apontou estudo do MIT publicado na revista Science.\n\nAlém disso, a escola ainda não forma leitores capazes de checar fontes, apesar de a BNCC prever o trabalho com o campo jornalístico-midiático.\n\nLogo, o Ministério da Educação deve incluir a educação midiática como prática obrigatória nas escolas, por meio de formação docente e materiais didáticos, a fim de formar cidadãos críticos. Ademais, o Congresso deve exigir transparência dos algoritmos das plataformas.",
				quotes:   [3]string{"a desinformação nas redes sociais ameaça o debate público", "notícias falsas, por apelarem à emoção, circulam mais depressa que as verdadeiras", "o Ministério da Educação deve incluir a educação midiática como prática obrigatória nas escolas"},
				strength: "Repertório produtivo e argumentação articulada", difficulty: "A segunda proposta pode ser detalhada", next: "Seguir treinando temas de cidadania digital"},
			{text: "A desinformação nas redes sociais é um grande problema no Brasil. Muitas pessoas compartilham notícias falsas sem verificar se são verdadeiras, o que pode causar prejuízos à sociedade.\n\nIsso acontece porque as notícias falsas costumam ter títulos chamativos e despertam emoções fortes. Assim, as pessoas compartilham por impulso.\n\nAlém disso, muitas pessoas não sabem como checar uma informação, pois não aprenderam isso na escola.\n\nPortanto, as escolas devem ensinar os alunos a verificar as fontes, por meio de aulas sobre o tema, para que eles não espalhem mentiras. Também as plataformas devem apagar as notícias falsas.",
				quotes:   [3]string{"Muitas pessoas compartilham notícias falsas sem verificar", "as notícias falsas costumam ter títulos chamativos e despertam emoções fortes", "as escolas devem ensinar os alunos a verificar as fontes"},
				strength: "Argumentos coerentes e proposta com finalidade", difficulty: "Falta repertório legitimado", next: "Incluir uma referência (dado, lei ou autor) por argumento"},
			{text: "As fake news estão em todo lugar hoje. As pessoas recebem no whatsapp e mandam para todo mundo sem ler direito.\n\nIsso é ruim porque as pessoas acreditam em mentira e isso pode prejudicar alguém. Na eleição teve muita fake news.\n\nEntão as pessoas devem tomar cuidado antes de compartilhar e o governo deve punir quem espalha.",
				quotes:   [3]string{"As pessoas recebem no whatsapp e mandam para todo mundo sem ler direito", "Na eleição teve muita fake news", "o governo deve punir quem espalha"},
				strength: "Identifica o problema", difficulty: "Argumentação superficial e proposta incompleta", next: "Explicar as causas do problema antes de propor a solução"},
			{text: "eu acho que fake news e muito ruim. as pessoas mente na internet. tem que tomar cuidado com tudo que ve.",
				quotes:   [3]string{"fake news e muito ruim", "as pessoas mente na internet", "tem que tomar cuidado com tudo que ve"},
				strength: "Reconhece o tema", difficulty: "Texto muito curto e sem proposta de intervenção", next: "Reescrever com introdução, dois argumentos e proposta"},
		}},
}

// ------------------------------- textos próprios de cada turma (sem repetir)

var em3WritingTask = writingTask{slug: "maioridade_digital", title: "Idade mínima nas redes sociais", theme: "Artigo de opinião: deve haver idade mínima rígida para usar redes sociais?", genre: lit.GenreArtigoOpiniao, rubric: "rub_didax_em_dissertativo",
	essays: [4]essay{
		{text: "A discussão sobre uma idade mínima para as redes sociais ganhou força depois que a Austrália aprovou, em 2024, a proibição de contas para menores de dezesseis anos. Defendo que o Brasil adote um limite semelhante, mas acompanhado de responsabilidade das plataformas. A neurociência mostra que o córtex pré-frontal, responsável pelo autocontrole, só amadurece por volta dos vinte anos, o que torna os adolescentes mais vulneráveis a mecanismos de recompensa imediata. Ainda assim, proibir sem fiscalizar seria inútil: cabe às empresas verificar a idade de forma segura. Assim, a lei protegeria a infância sem transferir toda a culpa às famílias.",
			quotes:   [3]string{"Defendo que o Brasil adote um limite semelhante, mas acompanhado de responsabilidade das plataformas", "o córtex pré-frontal, responsável pelo autocontrole, só amadurece por volta dos vinte anos", "a lei protegeria a infância sem transferir toda a culpa às famílias"},
			strength: "Repertório atual e tese com condição", difficulty: "Pode antecipar a objeção da liberdade de expressão", next: "Treinar o mesmo tema no formato ENEM"},
		{text: "Sou a favor de uma idade mínima para usar redes sociais. Os adolescentes ainda estão formando sua personalidade e podem ser influenciados por conteúdos perigosos, como desafios que colocam a vida em risco. Além disso, o uso exagerado atrapalha o sono e os estudos. Porém, só a lei não resolve, porque muitos mentem a idade no cadastro. Por isso, os pais também precisam acompanhar o que os filhos fazem na internet.",
			quotes:   [3]string{"Sou a favor de uma idade mínima para usar redes sociais", "desafios que colocam a vida em risco", "muitos mentem a idade no cadastro"},
			strength: "Argumentos claros e reconhecimento de um limite da proposta", difficulty: "Repertório genérico", next: "Usar um dado ou caso real para sustentar o argumento"},
		{text: "As redes sociais fazem parte da vida dos jovens e é difícil proibir. Tem coisas boas como falar com os amigos e coisas ruins como o cyberbullying. Acho que deveria ter uma idade mínima mas cada família sabe o que é melhor para o filho. Então depende.",
			quotes:   [3]string{"é difícil proibir", "coisas ruins como o cyberbullying", "cada família sabe o que é melhor para o filho"},
			strength: "Apresenta lados da questão", difficulty: "Não sustenta uma posição até o fim", next: "Definir a tese na introdução e defendê-la nos parágrafos"},
		{text: "eu acho que nao precisa de idade minima porque todo mundo ja usa rede social desde pequeno e nao tem problema. meus primos usam e sao normais",
			quotes:   [3]string{"todo mundo ja usa rede social desde pequeno", "nao tem problema", "meus primos usam e sao normais"},
			strength: "Assume uma posição", difficulty: "Generaliza a partir de casos pessoais", next: "Diferenciar experiência pessoal de argumento"},
	},
	extra: &essay{text: "rede social e legal mais tem gente que exagera. tem que ter idade sim pra criança pequena nao ver coisa errada e os pais tem que olhar o celular deles",
		quotes:   [3]string{"rede social e legal mais tem gente que exagera", "pra criança pequena nao ver coisa errada", "os pais tem que olhar o celular deles"},
		strength: "Relaciona o tema à proteção da infância", difficulty: "Ideias soltas e desvios de norma", next: "Organizar o texto em parágrafos com um argumento cada"}}

var enemEM1 = []writingTask{
	{slug: "mobilidade", title: "Simulado · Mobilidade urbana", theme: "Desafios para a mobilidade urbana nas grandes cidades brasileiras", genre: lit.GenreDissertativoArg, rubric: "rub_didax_enem", enem: true,
		essays: [4]essay{
			{text: "A Constituição Federal de 1988 incluiu o transporte entre os direitos sociais. Na prática, porém, milhões de brasileiros gastam horas diárias em deslocamentos precários, o que revela os desafios da mobilidade urbana, ligados tanto ao modelo centrado no automóvel quanto à desigualdade na ocupação das cidades.\n\nPor um lado, o incentivo histórico ao carro particular congestionou as vias e reduziu o investimento em transporte coletivo.\n\nPor outro, a expulsão dos mais pobres para as periferias, processo que o geógrafo Milton Santos chamou de urbanização corporativa, alonga as viagens de quem mais depende do ônibus.\n\nPortanto, o Ministério das Cidades, em parceria com as prefeituras, deve priorizar corredores exclusivos e integração tarifária, por meio de recursos federais, a fim de reduzir o tempo de deslocamento dos trabalhadores.",
				quotes:   [3]string{"A Constituição Federal de 1988 incluiu o transporte entre os direitos sociais", "processo que o geógrafo Milton Santos chamou de urbanização corporativa", "deve priorizar corredores exclusivos e integração tarifária"},
				strength: "Repertório legitimado e argumentação articulada", difficulty: "O primeiro argumento pode ganhar um dado", next: "Manter o padrão em temas de políticas públicas"},
			{text: "A mobilidade urbana é um grande problema nas cidades brasileiras. Todos os dias as pessoas enfrentam trânsito, ônibus lotados e perdem muito tempo indo para o trabalho e para a escola.\n\nUm dos motivos é a grande quantidade de carros nas ruas, que causa congestionamentos.\n\nOutro motivo é a falta de investimento no transporte público, que é caro e de baixa qualidade.\n\nAssim, o governo deve investir em metrô e ônibus de qualidade, para que as pessoas deixem o carro em casa e o trânsito melhore.",
				quotes:   [3]string{"as pessoas enfrentam trânsito, ônibus lotados", "a grande quantidade de carros nas ruas", "o governo deve investir em metrô e ônibus de qualidade"},
				strength: "Estrutura completa e argumentos coerentes", difficulty: "Falta repertório e detalhamento da proposta", next: "Incluir o meio e o detalhamento na proposta de intervenção"},
			{text: "Nas cidades grandes o trânsito é muito ruim. As pessoas ficam horas no ônibus e chegam cansadas.\n\nTem muito carro e pouca rua. Também os ônibus atrasam muito.\n\nO governo tinha que melhorar o transporte para as pessoas.",
				quotes:   [3]string{"As pessoas ficam horas no ônibus e chegam cansadas", "Tem muito carro e pouca rua", "O governo tinha que melhorar o transporte"},
				strength: "Compreende o tema", difficulty: "Argumentos sem desenvolvimento e proposta vaga", next: "Explicar a causa de cada problema"},
			{text: "o transito e muito ruim e as pessoas ficam estressada. eu pego onibus todo dia e demora muito pra chegar na escola.",
				quotes:   [3]string{"o transito e muito ruim", "as pessoas ficam estressada", "demora muito pra chegar na escola"},
				strength: "Relaciona o tema à própria vivência", difficulty: "Sem estrutura dissertativa", next: "Estudar a estrutura da redação ENEM"},
		}},
	{slug: "desperdicio", title: "Simulado · Desperdício de alimentos", theme: "Caminhos para reduzir o desperdício de alimentos no Brasil", genre: lit.GenreDissertativoArg, rubric: "rub_didax_enem", enem: true,
		essays: [4]essay{
			{text: "Segundo a FAO, cerca de um terço dos alimentos produzidos no mundo é perdido ou desperdiçado. No Brasil, país que voltou ao Mapa da Fome em anos recentes, esse paradoxo expõe falhas na cadeia de distribuição e nos hábitos de consumo.\n\nEm primeiro lugar, perdas no transporte e no armazenamento ocorrem antes mesmo de o alimento chegar ao mercado, em razão de estradas precárias e da falta de refrigeração.\n\nAlém disso, o padrão estético exigido pelo consumidor faz frutas e legumes perfeitamente comestíveis serem descartados.\n\nDiante disso, o Ministério da Agricultura deve ampliar a rede de bancos de alimentos, por meio de parcerias com supermercados e incentivos fiscais à doação, a fim de destinar o excedente a quem precisa.",
				quotes:   [3]string{"cerca de um terço dos alimentos produzidos no mundo é perdido ou desperdiçado", "o padrão estético exigido pelo consumidor faz frutas e legumes perfeitamente comestíveis serem descartados", "o Ministério da Agricultura deve ampliar a rede de bancos de alimentos"},
				strength: "Dado legitimado e proposta completa", difficulty: "Pode explorar mais o paradoxo da fome", next: "Variar os operadores argumentativos"},
			{text: "O desperdício de alimentos é um problema sério no Brasil, onde muitas pessoas ainda passam fome. Toneladas de comida vão para o lixo todos os dias.\n\nIsso acontece porque muitos alimentos estragam no transporte e nos mercados.\n\nAlém disso, as famílias compram mais do que precisam e acabam jogando fora.\n\nPortanto, os supermercados devem doar os alimentos que não foram vendidos, por meio de parcerias com ONGs, para ajudar quem passa fome.",
				quotes:   [3]string{"Toneladas de comida vão para o lixo todos os dias", "as famílias compram mais do que precisam", "os supermercados devem doar os alimentos que não foram vendidos"},
				strength: "Proposta com agente, ação, meio e finalidade", difficulty: "Repertório ausente", next: "Buscar um dado oficial sobre o tema"},
			{text: "Muita comida é jogada fora no Brasil. Isso é errado porque tem gente passando fome.\n\nNos restaurantes sobra muita comida e jogam fora. Em casa também.\n\nAs pessoas tem que ter consciência e não desperdiçar.",
				quotes:   [3]string{"Muita comida é jogada fora no Brasil", "Nos restaurantes sobra muita comida e jogam fora", "As pessoas tem que ter consciência"},
				strength: "Identifica o problema", difficulty: "Proposta genérica e argumentos curtos", next: "Desenvolver cada argumento com explicação"},
			{text: "nao pode desperdisar comida porque e feio e tem gente com fome. eu como tudo que tem no prato e nao deixo sobrar.",
				quotes:   [3]string{"nao pode desperdisar comida", "tem gente com fome", "eu como tudo que tem no prato"},
				strength: "Reconhece o tema", difficulty: "Sem desenvolvimento e com desvios de norma", next: "Reescrever com introdução, argumentos e proposta"},
		}},
}

var enemEM3Extra = writingTask{slug: "ia_trabalho", title: "Simulado · Inteligência artificial e trabalho", theme: "Os impactos da inteligência artificial no mercado de trabalho brasileiro", genre: lit.GenreDissertativoArg, rubric: "rub_didax_enem", enem: true,
	essays: [4]essay{
		{text: "Na Revolução Industrial, as máquinas a vapor substituíram artesãos e redesenharam o trabalho. Hoje, a inteligência artificial provoca transformação semelhante no Brasil, ao automatizar tarefas e exigir novas competências, o que pode aprofundar desigualdades se não houver preparo.\n\nDe um lado, funções repetitivas, como atendimento e digitação, tendem a desaparecer, atingindo sobretudo trabalhadores com menor escolaridade.\n\nDe outro, surgem ocupações que exigem formação técnica, ainda pouco acessível: segundo o IBGE, a maioria dos jovens brasileiros não conclui o ensino superior.\n\nLogo, o Ministério do Trabalho, aliado às escolas técnicas federais, deve oferecer programas gratuitos de requalificação, por meio de cursos modulares e bolsas, a fim de que a tecnologia amplie oportunidades em vez de excluir.",
			quotes:   [3]string{"a inteligência artificial provoca transformação semelhante no Brasil", "funções repetitivas, como atendimento e digitação, tendem a desaparecer", "deve oferecer programas gratuitos de requalificação"},
			strength: "Analogia histórica produtiva e proposta detalhada", difficulty: "O dado do IBGE pode ser mais preciso", next: "Seguir treinando temas de tecnologia e sociedade"},
		{text: "A inteligência artificial está mudando o mercado de trabalho no Brasil. Muitas tarefas que eram feitas por pessoas agora são feitas por programas de computador.\n\nIsso pode causar desemprego, principalmente para quem faz trabalhos repetitivos.\n\nPor outro lado, surgem novas profissões ligadas à tecnologia, mas é preciso ter estudo para ocupá-las.\n\nPortanto, o governo deve criar cursos de tecnologia gratuitos, por meio das escolas públicas, para preparar os trabalhadores para as novas profissões.",
			quotes:   [3]string{"Muitas tarefas que eram feitas por pessoas agora são feitas por programas", "Isso pode causar desemprego", "o governo deve criar cursos de tecnologia gratuitos"},
			strength: "Argumentação equilibrada e proposta coerente", difficulty: "Falta repertório", next: "Incluir referência histórica ou dado"},
		{text: "A inteligência artificial está em todo lugar. Ela faz muitas coisas que as pessoas faziam antes.\n\nIsso é bom porque facilita a vida, mas é ruim porque as pessoas perdem o emprego.\n\nAs pessoas precisam estudar para não ficar sem trabalho no futuro.",
			quotes:   [3]string{"Ela faz muitas coisas que as pessoas faziam antes", "as pessoas perdem o emprego", "As pessoas precisam estudar"},
			strength: "Reconhece os dois lados", difficulty: "Argumentos superficiais e proposta sem agente", next: "Detalhar quem faz o quê na proposta"},
		{text: "a ia e muito legal eu uso pra fazer trabalho da escola. mais tem gente que tem medo de perder o emprego.",
			quotes:   [3]string{"a ia e muito legal", "eu uso pra fazer trabalho da escola", "tem gente que tem medo de perder o emprego"},
			strength: "Aproxima o tema da experiência", difficulty: "Foge da estrutura e do foco do tema", next: "Reler a proposta e planejar os parágrafos"},
	}}

var enemEF9Pending = writingTask{slug: "lixo_eletronico", title: "Simulado · Lixo eletrônico", theme: "O desafio do descarte de lixo eletrônico no Brasil", genre: lit.GenreDissertativoArg, rubric: "rub_didax_enem", enem: true,
	essays: [4]essay{
		{text: "O Brasil é um dos maiores produtores de lixo eletrônico da América Latina, mas recicla uma parcela pequena do que descarta. Celulares, baterias e computadores contêm metais pesados que contaminam o solo quando jogados no lixo comum.\n\nUm dos motivos é a falta de pontos de coleta acessíveis, já que poucas cidades oferecem esse serviço.\n\nAlém disso, a população desconhece os riscos e guarda aparelhos velhos em casa ou os descarta de forma errada.\n\nPortanto, as prefeituras devem instalar pontos de coleta em escolas e mercados, com campanhas nas redes sociais, para que o lixo eletrônico seja reciclado com segurança.",
			quotes: [3]string{"contêm metais pesados que contaminam o solo", "a falta de pontos de coleta acessíveis", "as prefeituras devem instalar pontos de coleta em escolas e mercados"}},
		{text: "O lixo eletrônico é um problema cada vez maior porque as pessoas trocam de celular com frequência. Quando é jogado no lixo comum, ele polui a natureza.\n\nMuitas pessoas não sabem onde descartar os aparelhos.\n\nPor isso, o governo deveria criar mais lugares para entregar o lixo eletrônico e explicar para a população como fazer.",
			quotes: [3]string{"as pessoas trocam de celular com frequência", "Muitas pessoas não sabem onde descartar os aparelhos", "o governo deveria criar mais lugares para entregar o lixo eletrônico"}},
		{text: "Lixo eletrônico é celular, computador e outras coisas que não funcionam mais. Muita gente joga no lixo normal e isso faz mal para o meio ambiente. As pessoas deviam reciclar mais.",
			quotes: [3]string{"Muita gente joga no lixo normal", "isso faz mal para o meio ambiente", "As pessoas deviam reciclar mais"}},
		{text: "eu tenho um celular velho na gaveta e nao sei o que fazer com ele. acho que tem que jogar fora mais nao sei onde.",
			quotes: [3]string{"eu tenho um celular velho na gaveta", "nao sei o que fazer com ele", "nao sei onde"}},
	}}
