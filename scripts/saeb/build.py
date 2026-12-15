"""Monta backend/data/saeb.json a partir das matrizes do Saeb alinhadas à BNCC.

Fontes (Inep):
- MT 2º/5º/9º e CN/CH 5º/9º: Documentos de Referência do Saeb, versão 1.0.
- LP 2º e Linguagens 5º/9º: Matrizes de Referência de Língua Portuguesa/Linguagens (2022).

Só Matemática tem código oficial. Nas outras áreas o código é do Didax, derivado
da posição oficial (ano, componente, eixo do conhecimento, eixo cognitivo, número).
"""
import json
import re
import sys

mt_path, cn_path, out_path = sys.argv[1:4]

SRC_REF = "Inep — Documentos de Referência do Saeb, versão 1.0"
SRC_LG = "Inep — Matrizes de Referência de Língua Portuguesa/Linguagens (2022)"
MATRIX = "saeb-bncc"

out = []


def add(**kw):
    kw.setdefault("matrix", MATRIX)
    kw.setdefault("examples", None)
    if kw["examples"] is None:
        del kw["examples"]
    out.append(kw)


# ---------------------------------------------------------------- Matemática
MT_AXES = {"N": "Números", "A": "Álgebra", "G": "Geometria",
           "M": "Grandezas e medidas", "E": "Probabilidade e estatística"}
MT_COG = {"1": "Compreender e aplicar conceitos e procedimentos",
          "2": "Resolver problemas e argumentar"}


def clean_mt(code, text):
    text = text.replace("(continuação)", "")
    text = re.sub(r"(?:\b[A-ZÁÉÍÓÚÂÊÔÃÕÇa-zé] ){2,}[A-ZÁÉÍÓÚÂÊÔÃÕÇa-z]\b", "", text)
    if code == "9A1.1":
        text = text.split(" Álgebra está contemplada")[0]
    return re.sub(r"\s+", " ", text).strip()


for item in json.load(open(mt_path)):
    code = item["code"]
    add(code=code, grade=int(code[0]), area="MT", component="MT",
        component_name="Matemática", knowledge_axis=MT_AXES[code[1]],
        cognitive_axis=MT_COG[code[2]], description=clean_mt(code, item["text"]),
        official_code=True, source=SRC_REF, source_page=item["page"] or 89)

# ------------------------------------------------- Língua Portuguesa — 2º ano
LP2 = [
    ("S", "Apropriação do Sistema de Escrita Alfabética", [
        "Relacionar elementos sonoros das palavras com sua representação escrita.",
        "Ler palavras.",
        "Escrever palavras.",
    ]),
    ("L", "Leitura", [
        "Ler frases.",
        "Localizar informações explícitas em textos.",
        "Reconhecer a finalidade de um texto.",
        "Inferir o assunto de um texto.",
        "Inferir informações em textos verbais.",
        "Inferir informações em textos que articulam linguagem verbal e não verbal.",
    ]),
    ("P", "Produção textual", ["Escrever texto."]),
]
for letter, axis, items in LP2:
    for i, desc in enumerate(items, 1):
        add(code=f"2LP-{letter}{i}", grade=2, area="LG", component="LP",
            component_name="Língua Portuguesa", knowledge_axis=axis,
            cognitive_axis="", description=desc, official_code=False,
            source=SRC_LG, source_page=4)

# ------------------------------------------------ Linguagens — 5º e 9º anos
COG_LG = {"R": "Reconhecer", "A": "Analisar", "V": "Avaliar", "P": "Produzir"}
COMP = {"LP": "Língua Portuguesa", "AR": "Arte", "EF": "Educação Física",
        "LI": "Língua Inglesa"}

# (ano, componente, prefixo do eixo, eixo, página, {cog: [habilidades]})
LG = [
    (5, "LP", "L.", "Leitura", 5, {
        "R": [
            "Identificar a ideia central do texto.",
            "Localizar informação explícita.",
            "Reconhecer diferentes gêneros textuais.",
            "Identificar elementos constitutivos de textos narrativos.",
            "Reconhecer diferentes modos de organização composicional de textos em versos.",
            "Identificar as marcas de organização de textos dramáticos.",
        ],
        "A": [
            "Analisar elementos constitutivos de gêneros textuais diversos.",
            "Analisar relações de causa e consequência.",
            "Analisar o uso de recursos de persuasão em textos verbais e/ou multimodais.",
            "Distinguir fatos de opiniões em textos.",
            "Analisar informações apresentadas em gráficos, infográficos ou tabelas.",
            "Inferir informações implícitas em textos.",
            "Inferir o sentido de palavras ou expressões em textos.",
            "Analisar os efeitos de sentido de recursos multissemióticos em textos que circulam em diferentes suportes.",
            "Analisar a construção de sentidos de textos em versos com base em seus elementos constitutivos.",
        ],
        "V": [
            "Avaliar a fidedignidade de informações sobre um mesmo fato veiculadas em diferentes mídias.",
        ],
    }),
    (5, "LP", "A.", "Análise linguística/semiótica", 6, {
        "R": [
            "Reconhecer os usos da pontuação.",
            "Reconhecer em textos o significado de palavras derivadas a partir de seus afixos.",
            "Identificar as variedades linguísticas em textos.",
            "Identificar os mecanismos de progressão textual.",
            "Identificar os mecanismos de referenciação lexical e pronominal.",
        ],
        "A": [
            "Analisar os efeitos de sentido decorrentes do uso da pontuação.",
            "Analisar os efeitos de sentido de verbos de enunciação.",
            "Analisar os efeitos de sentido decorrentes do uso dos adjetivos.",
            "Analisar os efeitos de sentido decorrentes do uso dos advérbios.",
        ],
        "V": ["Julgar a eficácia de argumentos em textos."],
    }),
    (5, "LP", "P.", "Produção de textos", 6, {
        "P": ["Produzir texto em língua portuguesa, de acordo com o gênero textual e o tema demandados."],
    }),
    (5, "AR", "", "Arte", 7, {
        "R": [
            "Reconhecer elementos constitutivos das artes visuais, dança, música e teatro.",
            "Identificar formas distintas de artes visuais em diferentes suportes e mídias.",
            "Identificar características do sistema de circulação das artes visuais, dança, música e teatro em diferentes contextos (teatros, palcos, museus, galerias, artistas, artesãos, curadores, produtores etc.).",
            "Identificar distintas formas e/ou gêneros de expressão da dança, da música e do teatro em diferentes contextos e práticas.",
            "Identificar as características de instrumentos musicais variados, bem como o potencial musical do corpo humano.",
            "Reconhecer diferentes formas de notação musical.",
            "Reconhecer a influência de distintas matrizes estéticas e culturais nas manifestações das artes visuais, dança, música e teatro na cultura brasileira.",
        ],
        "A": [
            "Analisar expressões do teatro e da dança na vida cotidiana.",
            "Analisar relações entre as partes corporais e seu todo na estética da dança.",
        ],
        "V": [
            "Avaliar nas linguagens artísticas a diversidade do patrimônio cultural da humanidade (material e imaterial), em especial o brasileiro, a partir de suas diferentes matrizes.",
        ],
    }),
    (5, "EF", "", "Educação Física", 8, {
        "R": [
            "Identificar elementos constitutivos dos esportes, da ginástica e das lutas.",
            "Identificar as brincadeiras e os jogos populares como patrimônio histórico-cultural.",
            "Identificar a importância do respeito ao oponente e às normas de segurança na vivência das práticas corporais (jogos, lutas, ginásticas, esportes e dança).",
            "Valorizar o patrimônio histórico representado pelas brincadeiras e jogos, com ênfase naqueles de origem indígena e africana.",
            "Valorizar o patrimônio histórico representado pelas danças populares, com ênfase naquelas de matriz indígena e africana.",
        ],
        "A": [
            "Comparar os elementos constitutivos de danças populares do Brasil e do mundo com aqueles de danças de matrizes indígena e africana.",
            "Analisar os esportes e as lutas nas suas manifestações profissional e de lazer.",
            "Analisar o protagonismo do trabalho coletivo na vivência dos jogos populares e dos esportes.",
        ],
        "V": [
            "Avaliar situações de preconceito no contexto das práticas corporais.",
            "Avaliar meios para superar situações de preconceito no contexto das práticas corporais.",
        ],
    }),
    (9, "LP", "L.", "Leitura", 9, {
        "R": [
            "Identificar o uso de recursos persuasivos em textos verbais e não verbais.",
            "Identificar elementos constitutivos de textos pertencentes ao domínio jornalístico/midiático.",
            "Identificar formas de organização de textos normativos, legais e/ou reivindicatórios.",
            "Identificar teses/opiniões/posicionamentos explícitos e argumentos em textos.",
            "Identificar elementos constitutivos de gêneros de divulgação científica.",
        ],
        "A": [
            "Analisar elementos constitutivos de textos pertencentes ao domínio literário.",
            "Analisar a intertextualidade entre textos literários ou entre estes e outros textos verbais ou não verbais.",
            "Inferir a presença de valores sociais, culturais e humanos em textos literários.",
            "Analisar efeitos de sentido produzido pelo uso de formas de apropriação textual (paráfrase, citação etc.).",
            "Inferir informações implícitas em distintos textos.",
            "Distinguir fatos de opiniões em textos.",
            "Inferir, em textos multissemióticos, efeitos de humor, ironia e/ou crítica.",
            "Analisar marcas de parcialidade em textos jornalísticos.",
            "Analisar a relação temática entre diferentes gêneros jornalísticos.",
            "Analisar os efeitos de sentido decorrentes dos mecanismos de construção de textos jornalísticos/midiáticos.",
        ],
        "V": [
            "Avaliar diferentes graus de parcialidade em textos jornalísticos.",
            "Avaliar a fidedignidade de informações sobre um mesmo fato divulgado em diferentes veículos e mídias.",
        ],
    }),
    (9, "LP", "A.", "Análise linguística/semiótica", 10, {
        "R": ["Identificar os recursos de modalização em textos diversos."],
        "A": [
            "Analisar o uso de figuras de linguagem como estratégia argumentativa.",
            "Analisar os efeitos de sentido dos tempos, modos e/ou vozes verbais com base no gênero textual e na intenção comunicativa.",
            "Analisar os mecanismos que contribuem para a progressão textual.",
            "Analisar os processos de referenciação lexical e pronominal.",
            "Analisar as variedades linguísticas em textos.",
            "Analisar os efeitos de sentido produzidos pelo uso de modalizadores em textos diversos.",
        ],
        "V": [
            "Avaliar a adequação das variedades linguísticas em contextos de uso.",
            "Avaliar a eficácia das estratégias argumentativas em textos de diferentes gêneros.",
        ],
    }),
    (9, "LP", "P.", "Produção de textos", 10, {
        "P": ["Produzir texto em língua portuguesa, de acordo com o gênero textual e o tema demandados."],
    }),
    (9, "AR", "", "Arte", 11, {
        "R": [
            "Reconhecer artistas que contribuíram para o desenvolvimento e a disseminação de diferentes gêneros e estilos nas artes visuais, dança, música e teatro.",
            "Identificar diferentes formas de registro das artes por meio de notação ou procedimentos e técnicas de áudio e audiovisual.",
            "Identificar os usos de diferentes tecnologias e recursos digitais na produção e circulação das linguagens artísticas.",
        ],
        "A": [
            "Analisar formas, gêneros e estilos distintos de artes visuais e dança, em diferentes contextos, por meio de seus elementos constitutivos.",
            "Analisar formas, gêneros e estilos distintos de música e teatro em diferentes contextos, por meio de seus elementos constitutivos.",
            "Analisar o papel dos profissionais e a utilização dos equipamentos culturais no sistema de produção e circulação das artes visuais, dança, música e teatro.",
            "Analisar a função do tema como projeto integrador das diferentes linguagens artísticas.",
        ],
        "V": [
            "Avaliar nas linguagens artísticas a diversidade do patrimônio cultural da humanidade (material e imaterial), em especial o brasileiro, a partir de suas diferentes matrizes.",
            "Avaliar produções que inter-relacionam diferentes linguagens artísticas.",
            "Avaliar o papel das diversas linguagens artísticas no questionamento de estereótipos e preconceitos.",
        ],
    }),
    (9, "EF", "", "Educação Física", 11, {
        "R": [
            "Identificar as diferentes valências físicas necessárias à realização de práticas corporais (jogos eletrônicos, lutas, práticas corporais de aventura, ginásticas, esportes e dança).",
            "Identificar o valor do patrimônio urbano e natural nas vivências das práticas corporais de aventura urbana e na natureza.",
            "Identificar as características (códigos, rituais, elementos técnico-táticos, indumentária, materiais, instalações, instituições) das lutas.",
        ],
        "A": [
            "Analisar as práticas corporais frente à disponibilidade de locais para sua vivência.",
            "Diferenciar os esportes com base nos critérios de sua lógica interna.",
            "Diferenciar as danças urbanas, seus elementos constitutivos e seu valor cultural nas demais manifestações da dança.",
            "Analisar as transformações históricas, o processo de esportivização e a midiatização das práticas corporais, com ênfase nas lutas.",
        ],
        "V": [
            "Avaliar a multiplicidade de padrões de estética corporal disseminados pela mídia, que geram uma prática excessiva de exercícios e o uso de recursos ergogênicos.",
            "Avaliar os problemas presentes nos esportes e abordados pela mídia, tais como doping, violência ou corrupção.",
            "Avaliar a relação entre as práticas corporais e a promoção da saúde.",
        ],
    }),
    (9, "LI", "", "Língua Inglesa", 12, {
        "R": [
            "Identificar a finalidade de um texto em língua inglesa, com base em sua estrutura, organização textual, pistas gráficas e/ou aspectos linguísticos.",
            "Identificar o assunto de um texto, a partir de sua organização, de palavras cognatas e/ou de palavras formadas por afixação.",
            "Localizar informações específicas, a partir de diferentes objetivos de leitura, em textos em língua inglesa.",
            "Reconhecer elementos de forma e/ou conteúdo de textos de cunho artístico-cultural (artes, literatura, música, dança, festividades, entre outros) em língua inglesa.",
            "Identificar os recursos verbais e/ou não verbais que contribuem para a construção da argumentação em textos em língua inglesa.",
        ],
        "A": [
            "Contrapor perspectivas sobre um mesmo assunto em textos em língua inglesa.",
            "Distinguir fatos de opiniões em textos em língua inglesa.",
        ],
        "V": [
            "Avaliar o uso do léxico (tais como palavras polissêmicas ou expressões metafóricas) em textos em língua inglesa.",
            "Avaliar a qualidade e a validade das informações veiculadas em textos de língua inglesa, incluindo textos provenientes de ambientes virtuais.",
            "Avaliar a presença, no mundo globalizado, da língua inglesa e/ou de produtos culturais de países de língua inglesa.",
        ],
    }),
]
for grade, comp, prefix, axis, page, cells in LG:
    for cog, items in cells.items():
        for i, desc in enumerate(items, 1):
            add(code=f"{grade}{comp}-{prefix}{cog}{i}", grade=grade, area="LG",
                component=comp, component_name=COMP[comp], knowledge_axis=axis,
                cognitive_axis=COG_LG[cog], description=desc, official_code=False,
                source=SRC_LG, source_page=page)

# ------------------------------------------------- Ciências da Natureza
CN_AXES = {1: "Matéria e energia", 2: "Vida e evolução", 3: "Terra e universo"}
CN_COG = {"A": "Reconhecer e identificar (baixa complexidade)",
          "B": "Compreender e analisar (média complexidade)",
          "C": "Avaliar e propor (alta complexidade)"}
for cell in json.load(open(cn_path)):
    g, e, c = cell["grade"], cell["eixo"], cell["cog"]
    add(code=f"{g}CN-{c}{e}", grade=g, area="CN", component="CN",
        component_name="Ciências da Natureza", knowledge_axis=CN_AXES[e],
        cognitive_axis=CN_COG[c],
        description=f"{CN_COG[c].split(' (')[0]} — {CN_AXES[e]}",
        examples=cell["examples"], official_code=False, source=SRC_REF,
        source_page=cell["page"] or 112)

# --------------------------------------------------- Ciências Humanas
CH_AXES = {
    1: "Tempo e espaço: fontes e formas de representação",
    2: "Natureza e questões socioambientais",
    3: "Culturas, identidades e diversidades",
    4: "Poder, Estado e instituições",
    5: "Cidadania, direitos humanos e movimentos sociais",
    6: "Relações de trabalho, produção e circulação",
}
CH_COG = {"A": "Reconhecimento e recuperação", "B": "Compreensão e análise",
          "C": "Avaliação e proposição"}
for g in (5, 9):
    for e, axis in CH_AXES.items():
        for c, cog in CH_COG.items():
            add(code=f"{g}CH-{c}{e}", grade=g, area="CH", component="CH",
                component_name="Ciências Humanas", knowledge_axis=axis,
                cognitive_axis=cog, description=f"{cog} — {axis}",
                official_code=False, source=SRC_REF, source_page=124)

codes = [o["code"] for o in out]
dups = {c for c in codes if codes.count(c) > 1}
assert not dups, dups
for o in out:
    assert o["description"] and o["description"].strip() == o["description"], o
json.dump(out, open(out_path, "w"), ensure_ascii=False, indent=1)
out_path_count = {}
for o in out:
    k = f'{o["grade"]}º {o["component"]}'
    out_path_count[k] = out_path_count.get(k, 0) + 1
print(len(out), dict(sorted(out_path_count.items())))
