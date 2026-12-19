package literacy

// Genre é o gênero textual da proposta. A lista é fechada por etapa
// (SPEC-023 PP-02, RN-011): a rubrica e a correção dependem dele.
type Genre string

const (
	GenreNarrativa       Genre = "narrativa"
	GenreRelato          Genre = "relato"
	GenreDescricao       Genre = "descricao"
	GenreCarta           Genre = "carta"
	GenreReconto         Genre = "reconto"
	GenreNoticia         Genre = "noticia"
	GenreOpiniao         Genre = "texto_opiniao"
	GenreArtigoOpiniao   Genre = "artigo_opiniao"
	GenreResumo          Genre = "resumo"
	GenreDissertativoArg Genre = "dissertativo_argumentativo"
)

var genreLabels = map[Genre]string{
	GenreNarrativa:       "Narrativa",
	GenreRelato:          "Relato",
	GenreDescricao:       "Descrição",
	GenreCarta:           "Bilhete ou carta",
	GenreReconto:         "Reconto",
	GenreNoticia:         "Notícia",
	GenreOpiniao:         "Texto de opinião",
	GenreArtigoOpiniao:   "Artigo de opinião",
	GenreResumo:          "Resumo",
	GenreDissertativoArg: "Dissertativo-argumentativo",
}

var initialGenres = []Genre{GenreNarrativa, GenreRelato, GenreDescricao, GenreCarta, GenreReconto}

// genresByStage: cada etapa herda os gêneros da anterior (PP-02).
var genresByStage = map[Stage][]Genre{
	StageEFIniciais: initialGenres,
	StageEFFinais:   append(append([]Genre{}, initialGenres...), GenreNoticia, GenreOpiniao, GenreArtigoOpiniao, GenreResumo),
	StageEM:         append(append([]Genre{}, initialGenres...), GenreNoticia, GenreOpiniao, GenreArtigoOpiniao, GenreResumo, GenreDissertativoArg),
}

// GenresFor lista os gêneros aceitos na etapa.
func GenresFor(s Stage) []Genre { return append([]Genre(nil), genresByStage[s]...) }

// AllowedIn diz se o gênero vale na etapa.
func (g Genre) AllowedIn(s Stage) bool {
	for _, x := range genresByStage[s] {
		if x == g {
			return true
		}
	}
	return false
}

// AllowedForGrade diz se o gênero vale na série. O 9º ano também aceita o
// dissertativo-argumentativo: é o começo da trilha ENEM (PRD §4.3, §7.2).
func (g Genre) AllowedForGrade(gr Grade) bool {
	return g.AllowedIn(gr.Stage()) || (g == GenreDissertativoArg && gr == "EF9")
}

// Valid diz se o gênero existe.
func (g Genre) Valid() bool { _, ok := genreLabels[g]; return ok }

// Label é o nome do gênero na tela.
func (g Genre) Label() string {
	if l, ok := genreLabels[g]; ok {
		return l
	}
	return string(g)
}
