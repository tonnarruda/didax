# Materiais

Professores criam, editam, publicam, geram e exportam materiais didáticos. Os tipos são `slides`, `worksheet` e `other`; os estados são `draft`, `published` e `archived`; as origens são `manual`, `ai` e `duplicate`.

## Slides

Material do tipo `slides` tem uma lista ordenada de slides. Cada slide tem `title`, `bullets` (lista de tópicos) e `notes` (fala do professor, não aparece na projeção nem na impressão).

- **MAT-S1** A geração com IA de um material `slides` devolve a lista de slides, um por bloco do roteiro, e não só texto corrido.
- **MAT-S2** O professor edita os slides: título, tópicos e notas; adiciona, remove e reordena slides.
- **MAT-S3** Slide sem título, sem tópicos e sem notas é descartado ao salvar. Um material tem no máximo 60 slides.
- **MAT-S4** Com slides, o `body` é derivado deles (título e tópicos em texto), para a busca e a lista continuarem funcionando. O professor não edita o `body` de um material com slides.
- **MAT-S5** A exportação e a impressão de um material com slides geram uma página por slide, em formato paisagem, sem as notas.
- **MAT-S6** O professor apresenta os slides em tela cheia, avançando e voltando pelo teclado, e pode mostrar as notas durante a apresentação.
- **MAT-S7** Material `slides` antigo, só com texto, pode ser convertido em slides: cada bloco separado por linha em branco vira um slide, com a primeira linha como título.
- **MAT-G1** A exportação de material sem slides preserva as quebras de linha do conteúdo.
