package main

import lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"

// seedText é um texto de uma rodada, com as perguntas de compreensão.
type seedText struct {
	slug, title string
	genre       lit.Genre
	content     string // vazio: usa o texto DIDAX de mesmo slug
	questions   []lit.ReadingQuestion
}

func mcq(id, prompt string, answer int, choices ...string) lit.ReadingQuestion {
	return lit.ReadingQuestion{ID: id, Kind: "mcq", Prompt: prompt, Choices: choices, Answer: answer}
}

// textsByGrade: três textos por série (março, agosto, novembro), de dificuldade
// parecida. Textos escritos para esta semente; os do 1º e do 5º ano começam com
// o texto DIDAX da série.
var textsByGrade = map[lit.Grade][3]seedText{
	"EF1": {
		{slug: "gato_bolinha", title: "O gato Bolinha", genre: lit.GenreNarrativa, questions: []lit.ReadingQuestion{
			mcq("q1", "Qual é a cor do Bolinha?", 1, "Branco", "Preto", "Amarelo"),
			mcq("q2", "Onde Bolinha dorme à noite?", 2, "No sol", "Na caixa", "Na cama da Lia"),
		}},
		{slug: "bolo_vovo", title: "O bolo da vovó", genre: lit.GenreNarrativa,
			content: "A vovó fez um bolo de milho. O cheiro foi para a rua toda. Pedro e Nina correram para a cozinha. A vovó deu um pedaço para cada um. O bolo estava quente e muito gostoso.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "Que bolo a vovó fez?", 0, "De milho", "De chocolate", "De cenoura"),
				mcq("q2", "Como estava o bolo?", 2, "Frio e duro", "Queimado", "Quente e gostoso"),
			}},
		{slug: "dia_de_chuva", title: "Dia de chuva", genre: lit.GenreNarrativa,
			content: "Hoje choveu o dia todo. Tom não pôde jogar bola no pátio. Ele pegou papel e lápis de cor. Tom desenhou um sol bem grande. Depois, colou o desenho na janela para chamar o sol de volta.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "Por que Tom não jogou bola?", 1, "Estava doente", "Choveu o dia todo", "Perdeu a bola"),
				mcq("q2", "Para que Tom colou o desenho na janela?", 0, "Para chamar o sol", "Para enfeitar a sala", "Para mostrar à mãe"),
			}},
	},
	"EF5": {
		{slug: "biblioteca", title: "A biblioteca do bairro", genre: lit.GenreRelato, questions: []lit.ReadingQuestion{
			mcq("q1", "Onde funciona a biblioteca?", 2, "Na escola", "Na prefeitura", "Numa sala da associação de moradores"),
			mcq("q2", "De onde vieram quase todos os livros?", 0, "Foram doados pelos vizinhos", "Foram comprados pela escola", "Vieram de outra cidade"),
		}},
		{slug: "rio_da_cidade", title: "O rio da nossa cidade", genre: lit.GenreRelato,
			content: "O rio que corta a nossa cidade já foi limpo e cheio de peixes. Os moradores mais antigos contam que, quando eram crianças, nadavam nele nas tardes de verão. Com o tempo, o esgoto das casas e o lixo jogado nas margens deixaram a água escura e com mau cheiro. No ano passado, os alunos da escola resolveram agir. Eles fizeram cartazes, conversaram com os vizinhos e organizaram um mutirão de limpeza num sábado de manhã. Recolheram mais de duzentos quilos de lixo. O rio ainda não está limpo, mas muita gente passou a cuidar dele.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "O que deixou a água do rio escura?", 1, "A chuva forte", "O esgoto e o lixo", "Os peixes"),
				mcq("q2", "O que os alunos organizaram?", 2, "Uma festa no rio", "Uma corrida", "Um mutirão de limpeza"),
			}},
		{slug: "inventor_mirim", title: "O inventor mirim", genre: lit.GenreNarrativa,
			content: "Rafael adorava desmontar coisas velhas para descobrir como funcionavam. Um dia, a avó reclamou que não conseguia ouvir a campainha quando estava no quintal. Rafael passou a semana pensando no problema. Com um fio comprido, uma lanterna antiga e um pouco de ajuda do pai, ele montou uma luz que piscava no quintal sempre que alguém tocava a campainha. A avó ficou tão orgulhosa que mostrou a invenção para todas as amigas. Rafael descobriu que inventar é, antes de tudo, prestar atenção no que as pessoas precisam.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "Qual era o problema da avó?", 0, "Não ouvia a campainha no quintal", "Não enxergava à noite", "Perdia as chaves"),
				mcq("q2", "O que Rafael descobriu sobre inventar?", 1, "Que é preciso ter muito dinheiro", "Que é prestar atenção no que as pessoas precisam", "Que só adultos inventam"),
			}},
	},
	"EF9": {
		{slug: "noticias_falsas", title: "Antes de compartilhar", genre: lit.GenreRelato,
			content: "Todos os dias recebemos dezenas de mensagens pelo celular. Algumas trazem notícias que parecem urgentes, com títulos chamativos e pedidos para que sejam enviadas a todos os contatos. Antes de compartilhar, porém, vale fazer algumas perguntas simples. Quem escreveu aquilo? A notícia aparece em algum jornal conhecido? A data é recente ou o assunto é antigo e voltou a circular? Muitas informações falsas se espalham justamente porque mexem com nossas emoções, como o medo ou a indignação, e nos fazem agir sem pensar. Checar a fonte leva poucos minutos e pode evitar que uma mentira chegue a centenas de pessoas. Ser um leitor atento também é uma forma de cuidar da comunidade.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "Por que muitas informações falsas se espalham?", 2, "Porque são curtas", "Porque são publicadas em jornais", "Porque mexem com as emoções"),
				mcq("q2", "Qual é a ideia principal do texto?", 0, "Verificar a informação antes de compartilhar", "Não usar o celular", "Ler só jornais impressos"),
			}},
		{slug: "agua_virtual", title: "A água que não vemos", genre: lit.GenreRelato,
			content: "Quando pensamos em economizar água, lembramos logo do banho curto e da torneira fechada. Existe, no entanto, uma quantidade enorme de água que não aparece diante dos nossos olhos. Ela está escondida na produção dos alimentos, das roupas e dos objetos que usamos. Para produzir uma única camiseta de algodão, por exemplo, são necessários milhares de litros de água, desde a irrigação da plantação até o tingimento do tecido. Esse consumo invisível é chamado de água virtual. Conhecer esse conceito ajuda a entender que nossas escolhas de compra também afetam os rios e as reservas do planeta, e que consumir com moderação é uma forma de cuidar da água.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "O que é água virtual, segundo o texto?", 1, "A água da chuva", "A água usada na produção do que consumimos", "A água do banho"),
				mcq("q2", "Que exemplo o texto usa?", 0, "Uma camiseta de algodão", "Um carro", "Um copo de suco"),
			}},
		{slug: "museu_da_lingua", title: "Palavras que viajam", genre: lit.GenreRelato,
			content: "A língua portuguesa que falamos no Brasil é resultado de muitos encontros. Palavras como abacaxi, mandioca e pipoca vieram das línguas indígenas. Outras, como caçula, moleque e cochilar, chegaram com os povos africanos escravizados, que mantiveram viva parte de sua cultura mesmo em condições terríveis. Imigrantes italianos, árabes, japoneses e alemães também deixaram suas marcas no vocabulário e no jeito de falar de várias regiões. Por isso, não existe uma única forma correta de falar português, e sim variedades que convivem e se transformam. Estudar a origem das palavras é também estudar a história do país e das pessoas que o construíram.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "De onde veio a palavra caçula?", 2, "Do italiano", "Das línguas indígenas", "De línguas africanas"),
				mcq("q2", "O que o texto defende sobre o português falado no Brasil?", 1, "Que só existe uma forma correta", "Que há variedades que convivem e se transformam", "Que ele não mudou com o tempo"),
			}},
	},
	"EM1": {
		{slug: "sono_adolescente", title: "O relógio do adolescente", genre: lit.GenreRelato,
			content: "Muitos pais reclamam que os filhos adolescentes dormem tarde e acordam com dificuldade. A ciência mostra que não se trata apenas de preguiça. Durante a adolescência, o relógio biológico se desloca, e o hormônio que provoca o sono passa a ser liberado mais tarde, à noite. Assim, o jovem sente sono depois e, se precisa acordar muito cedo para a escola, acumula horas de descanso perdidas ao longo da semana. A falta de sono prejudica a memória, a atenção e o humor, e pode afetar o desempenho escolar. Por isso, alguns países já discutem atrasar o início das aulas. Enquanto isso, evitar telas antes de deitar e manter horários regulares ajuda a proteger o sono.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "Por que o adolescente sente sono mais tarde?", 0, "O relógio biológico se desloca", "Ele toma muito café", "Ele não gosta de dormir"),
				mcq("q2", "Qual medida o texto cita para proteger o sono?", 2, "Dormir à tarde", "Estudar de madrugada", "Evitar telas antes de deitar"),
			}},
		{slug: "cidades_esponja", title: "Cidades que absorvem a chuva", genre: lit.GenreRelato,
			content: "Nas grandes cidades, a maior parte do chão é coberta por asfalto e concreto. Quando chove forte, a água não tem para onde ir: escorre pelas ruas, sobrecarrega os bueiros e provoca alagamentos. Alguns urbanistas propõem um caminho diferente, o das chamadas cidades esponja. A ideia é criar parques, jardins de chuva, calçadas permeáveis e telhados verdes que absorvam e armazenem a água, devolvendo-a aos poucos ao solo e aos rios. Além de reduzir as enchentes, essas áreas diminuem o calor e melhoram a qualidade do ar. Transformar uma cidade inteira leva décadas, mas cada praça bem planejada já faz diferença no dia de uma tempestade.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "Por que as cidades alagam com a chuva forte?", 1, "Porque têm muitos rios", "Porque o chão é coberto por asfalto e concreto", "Porque chove todos os dias"),
				mcq("q2", "Além de reduzir enchentes, o que as áreas verdes fazem?", 0, "Diminuem o calor e melhoram o ar", "Aumentam o trânsito", "Deixam as ruas mais estreitas"),
			}},
		{slug: "carta_ao_futuro", title: "Uma carta para daqui a dez anos", genre: lit.GenreRelato,
			content: "No primeiro dia de aula, a professora propôs um exercício curioso: cada aluno escreveria uma carta para si mesmo, que só seria aberta dez anos depois. No começo, a turma riu. Ninguém sabia o que dizer para uma pessoa que ainda não existia. Aos poucos, porém, as folhas foram se enchendo de perguntas. Você terminou a faculdade? Ainda mora no mesmo bairro? Continua amigo das mesmas pessoas? Escrever para o futuro obrigou cada um a pensar no presente, nos medos e nas vontades daquele momento. As cartas foram guardadas numa caixa de metal, lacrada diante de todos. Talvez o mais importante não seja a resposta, mas o simples gesto de imaginar quem queremos ser.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "Quando as cartas serão abertas?", 2, "No fim do ano", "Em cinco anos", "Dez anos depois"),
				mcq("q2", "Segundo o texto, o que a atividade provocou?", 0, "Reflexão sobre o presente e sobre quem se quer ser", "Uma briga na turma", "Medo do futuro"),
			}},
	},
	"EM3": {
		{slug: "algoritmos", title: "Quem escolhe o que você vê", genre: lit.GenreRelato,
			content: "Ao abrir uma rede social, temos a impressão de que vemos o mundo como ele é. Na verdade, o que aparece na tela é selecionado por algoritmos, programas que analisam nossos cliques, curtidas e o tempo que passamos em cada conteúdo. O objetivo dessas plataformas é nos manter conectados pelo maior tempo possível, e para isso elas tendem a mostrar mais do que já concordamos ou do que provoca reações fortes. O resultado pode ser a formação de bolhas, nas quais as pessoas raramente encontram opiniões diferentes. Reconhecer esse mecanismo não significa abandonar a tecnologia, mas usá-la de forma consciente: buscar fontes variadas, desconfiar do que parece perfeito demais e lembrar que a tela é sempre um recorte.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "Qual é o objetivo das plataformas, segundo o texto?", 1, "Informar com neutralidade", "Manter o usuário conectado o maior tempo possível", "Mostrar opiniões variadas"),
				mcq("q2", "O que o texto propõe?", 2, "Abandonar as redes sociais", "Usar só uma fonte", "Usar a tecnologia de forma consciente"),
			}},
		{slug: "trabalho_futuro", title: "O trabalho que ainda não existe", genre: lit.GenreRelato,
			content: "Estudos sobre o mercado de trabalho indicam que boa parte das profissões que os jovens de hoje vão exercer ainda não foi inventada. A automação e a inteligência artificial já substituem tarefas repetitivas em fábricas, escritórios e até em consultórios. Diante desse cenário, muitos se perguntam o que vale a pena aprender. A resposta mais comum entre especialistas não está em uma técnica específica, que pode envelhecer rapidamente, mas em competências duradouras: ler e escrever com clareza, resolver problemas, trabalhar em equipe e continuar aprendendo ao longo da vida. Paradoxalmente, quanto mais máquinas inteligentes existirem, mais valor terão as habilidades humanas de comunicação, empatia e julgamento crítico.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "Segundo os especialistas, o que vale a pena aprender?", 0, "Competências duradouras, como resolver problemas", "Uma única técnica", "Apenas programação"),
				mcq("q2", "Qual é o paradoxo apresentado no texto?", 2, "Máquinas criam mais empregos repetitivos", "A escola ficará desnecessária", "Com mais máquinas, as habilidades humanas valem mais"),
			}},
		{slug: "patrimonio", title: "O que uma cidade guarda", genre: lit.GenreRelato,
			content: "Um casarão antigo no centro da cidade pode parecer apenas um prédio velho, à espera de ser demolido para dar lugar a um estacionamento. Para quem conhece sua história, no entanto, ele guarda memórias de famílias, festas, greves e mudanças que ajudaram a formar a comunidade. Preservar o patrimônio histórico não significa congelar a cidade no passado, mas reconhecer que o presente foi construído sobre ele. Muitas cidades encontraram soluções criativas, transformando prédios antigos em escolas, bibliotecas e centros culturais. Quando um bairro perde todas as suas referências, perde também parte de sua identidade, e os moradores passam a se sentir estranhos no lugar onde sempre viveram.",
			questions: []lit.ReadingQuestion{
				mcq("q1", "O que o texto diz sobre preservar o patrimônio?", 1, "Que é congelar a cidade no passado", "Que é reconhecer que o presente foi construído sobre ele", "Que impede o crescimento"),
				mcq("q2", "Que solução criativa o texto cita?", 0, "Transformar prédios antigos em centros culturais", "Construir estacionamentos", "Mudar os moradores de bairro"),
			}},
	},
}
