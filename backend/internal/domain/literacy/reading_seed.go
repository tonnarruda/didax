package literacy

import "time"

// Textos DIDAX da biblioteca de leitura (FL-01). PROVISÓRIOS: escritos pelo
// time, curtos, para os anos iniciais; a pedagogia revisa antes da liberação.
func DefaultReadingTexts(now time.Time) []*ReadingText {
	mk := func(slug, title string, grade Grade, genre Genre, content string) *ReadingText {
		return &ReadingText{ID: "rtx_didax_" + slug, Title: title, Content: content, Author: "Equipe DIDAX", Source: "Texto escrito pela equipe DIDAX para fins didáticos",
			Genre: genre, Grade: grade, Difficulty: "facil", WordCount: WordCount(content), Provisional: true, CreatedBy: "didax", CreatedAt: now}
	}
	return []*ReadingText{
		mk("gato_bolinha", "O gato Bolinha", "EF1", GenreNarrativa,
			"Bolinha é um gato preto. Ele gosta de dormir no sol. De manhã, Bolinha toma leite. De tarde, ele brinca com uma bola de lã. À noite, ele dorme na cama da Lia."),
		mk("pipa", "A pipa do Tito", "EF2", GenreNarrativa,
			"Tito ganhou uma pipa azul do avô. No domingo, os dois foram para o campo. O vento estava forte e a pipa subiu bem alto. Tito segurava a linha com cuidado. De repente, a pipa ficou presa numa árvore. O avô pegou uma vara comprida e soltou a pipa. Tito deu um abraço no avô e os dois voltaram para casa contentes."),
		mk("horta", "A horta da escola", "EF3", GenreRelato,
			"Na nossa escola tem uma horta. Cada turma cuida de um canteiro. A minha turma plantou alface, cenoura e cheiro-verde. Toda semana, regamos as plantas e tiramos o mato. Quando a alface cresceu, levamos para a cozinha da escola. Na hora do almoço, todo mundo comeu a salada que nós plantamos. Foi o almoço mais gostoso do ano."),
		mk("tartaruga", "Uma visita especial", "EF4", GenreNarrativa,
			"Certa manhã, Marina encontrou uma tartaruga pequena no quintal. O casco tinha desenhos amarelos e as patas se mexiam devagar. Marina chamou o irmão, e os dois ficaram observando o animal por um bom tempo. A mãe explicou que a tartaruga devia ter fugido do vizinho. As crianças bateram na casa ao lado e devolveram a tartaruga ao dono, que agradeceu e convidou os dois para conhecer o aquário que ele estava montando."),
		mk("biblioteca", "A biblioteca do bairro", "EF5", GenreRelato,
			"Perto da minha casa abriu uma biblioteca comunitária. Ela funciona numa sala emprestada pela associação de moradores, e quase todos os livros foram doados pelos vizinhos. Para pegar um livro emprestado, basta fazer uma carteirinha com o nome e o endereço. Aos sábados, uma voluntária lê histórias para as crianças menores. Eu já li sete livros desde a inauguração e agora estou ajudando a organizar as estantes por assunto."),
	}
}
