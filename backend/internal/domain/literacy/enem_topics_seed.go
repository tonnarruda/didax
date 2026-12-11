package literacy

import "time"

// Temas DIDAX do banco ENEM (EN-06). PROVISÓRIOS: escritos pelo time, com
// textos de apoio genéricos (sem dados, notícias ou citações inventados e
// sem reproduzir conteúdo protegido, PRD §7.8). A pedagogia revisa antes da
// liberação.
const didaxSource = "Texto escrito pela equipe DIDAX para fins didáticos"

func seedTopic(slug, theme, context, area, difficulty string, texts ...string) *Topic {
	t := &Topic{ID: "top_didax_" + slug, Theme: theme, Context: context, Area: area, Grades: []Grade{"EF9", "EM1", "EM2", "EM3"},
		Source: didaxSource, Year: 2026, Difficulty: difficulty, Provisional: true, CreatedBy: "didax"}
	for i, body := range texts {
		t.MotivatingTexts = append(t.MotivatingTexts, MotivatingText{Title: "Texto " + itoa(i+1), Body: body, Source: didaxSource})
	}
	return t
}

// DefaultTopics são os temas DIDAX semeados (ids fixos: semear de novo não duplica).
func DefaultTopics(now time.Time) []*Topic {
	ts := []*Topic{
		seedTopic("desperdicio", "Caminhos para combater o desperdício de alimentos no Brasil",
			"Discuta por que alimentos em boas condições são descartados ao longo da produção, do transporte e do consumo, e o que pode mudar.", "Sociedade e consumo", "media",
			"Entre a colheita e a mesa, muitos alimentos se perdem por transporte inadequado, armazenamento ruim ou aparência fora do padrão exigido pelo comércio.",
			"Em casa, compras sem planejamento e o desconhecimento sobre o aproveitamento integral dos alimentos também contribuem para que comida em bom estado vá para o lixo."),
		seedTopic("telas", "O uso excessivo de telas por crianças e adolescentes",
			"Reflita sobre os efeitos do tempo prolongado diante de celulares, computadores e televisão no desenvolvimento, na saúde e na convivência.", "Saúde e tecnologia", "facil",
			"Especialistas em saúde recomendam limitar o tempo de tela na infância e na adolescência, equilibrando-o com sono, atividade física e convivência presencial.",
			"Aplicativos e jogos são desenhados para prender a atenção por mais tempo, o que torna o autocontrole mais difícil, sobretudo para os mais jovens."),
		seedTopic("inclusao_trabalho", "Desafios para a inclusão de pessoas com deficiência no mercado de trabalho",
			"Discuta as barreiras físicas, comunicacionais e de atitude que dificultam a contratação e a permanência de pessoas com deficiência no emprego.", "Cidadania e direitos", "media",
			"A legislação brasileira prevê a reserva de vagas para pessoas com deficiência em empresas de maior porte, mas cumprir a regra não basta para garantir inclusão de fato.",
			"Ambientes sem acessibilidade e a falta de preparo das equipes ainda afastam profissionais com deficiência de oportunidades compatíveis com sua formação."),
		seedTopic("leitura", "A importância da leitura na formação de cidadãos críticos",
			"Reflita sobre o papel do hábito de leitura na capacidade de interpretar informações, argumentar e participar da vida pública.", "Educação e cultura", "facil",
			"Ler com frequência amplia o vocabulário e a capacidade de compreender pontos de vista diferentes do próprio.",
			"O acesso a bibliotecas, livros e mediadores de leitura não é igual em todas as regiões e famílias do país."),
		seedTopic("evasao", "Caminhos para reduzir a evasão escolar no Brasil",
			"Discuta os motivos que levam estudantes a abandonar a escola e as medidas que podem mantê-los estudando.", "Educação", "media",
			"Necessidade de trabalhar, distância da escola e desinteresse pelas aulas estão entre os motivos citados por jovens que deixam os estudos.",
			"Acompanhamento próximo das faltas e vínculo com professores e colegas são apontados por educadores como fatores que ajudam a manter o estudante na escola."),
		seedTopic("lixo_eletronico", "Os desafios do descarte de lixo eletrônico",
			"Discuta o destino de aparelhos eletrônicos sem uso e os riscos do descarte inadequado para o ambiente e a saúde.", "Meio ambiente", "dificil",
			"Celulares, baterias e computadores contêm materiais que podem contaminar solo e água quando descartados com o lixo comum.",
			"Pontos de coleta e programas de logística reversa existem, mas muitos consumidores não sabem onde nem como entregar seus aparelhos antigos."),
		seedTopic("desinformacao", "A circulação de notícias falsas e seus efeitos na sociedade",
			"Reflita sobre por que informações falsas se espalham com rapidez e como isso afeta decisões individuais e coletivas.", "Comunicação e cidadania", "dificil",
			"Mensagens com títulos alarmantes tendem a ser compartilhadas antes de qualquer verificação da fonte.",
			"Checar a origem da informação, comparar veículos e desconfiar de conteúdos sem autoria são hábitos recomendados para evitar a desinformação."),
		seedTopic("voluntariado", "Desafios para a valorização do trabalho voluntário no Brasil",
			"Discuta o papel do voluntariado na comunidade e o que dificulta a participação de mais pessoas.", "Sociedade", "facil",
			"Ações voluntárias aparecem em escolas, hospitais, associações de bairro e campanhas de solidariedade.",
			"Falta de tempo e de informação sobre onde ajudar estão entre as razões apontadas por quem gostaria de ser voluntário e não é."),
	}
	for _, t := range ts {
		t.CreatedAt = now
	}
	return ts
}
