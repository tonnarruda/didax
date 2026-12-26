# Motor de Avaliação de Leitura: fluxo das tasks

| Campo | Valor |
|---|---|
| Origem | [PRD DIDAX-PRD-FL-001](DIDAX-AI-Reading-Assessment-Engine.md) |
| Data | 25/12/2026 |
| Status | T01 a T11 implementadas na branch `reading-ai-engine`; S01 feita, só para uso local. Etapa 2: ferramentas e minutas prontas (V01 a V04); faltam pessoas, autorizações e gravações |

## Resumo

O Didax já grava, transcreve, alinha e mede a leitura em voz alta. Este plano evolui esse módulo em três frentes:

1. **Etapa 1, no backend Go e nas telas atuais:** corrige a medição e completa confiança, revisão e histórico.
2. **Etapa 2, com especialistas:** compara reconhecedores de fala com gravações reais de crianças.
3. **Etapa 3, serviço de áudio em Python:** o [reading-ai-engine](../reading-ai-engine/README.md), com qualidade do som, alinhamento forçado e entonação.

As etapas 1 e 2 podem correr em paralelo. O serviço da etapa 3 nasce já (S01), porque o benchmark usa o mesmo código. Ele só é ligado em produção (S08) depois da decisão V05.

**Regra que vale até o fim da etapa 2:** nenhum resultado é publicado sem aprovação do professor. O índice de confiança só ordena e sinaliza a revisão.

**Decisão de 25/12/2026:** o serviço é separado, como o PRD sugere, e fica dentro deste repositório. O modelo definitivo e a hospedagem só são escolhidos depois do benchmark, como pede a seção 21.

## Fluxo

```mermaid
flowchart TD
    subgraph E1[Etapa 1: backend Go e telas atuais]
        T01[T01 Acentos na comparação]
        T02[T02 Modelo e versão da análise]
        T03[T03 Repetições e autocorreções]
        T04[T04 Índice de confiança]
        T05[T05 Reprocessamento com histórico]
        T06[T06 Correção por palavra]
        T07[T07 Aprovar ou rejeitar]
        T08[T08 Fila de revisão e amostra]
        T09[T09 Telas de revisão]
        T10[T10 Relatórios e exportação]
    end
    subgraph E2[Etapa 2: validação com especialistas]
        V01[V01 Autorizações e LGPD]
        V02[V02 Gravações de referência]
        V03[V03 Rubrica de prosódia]
        V04[V04 Benchmark]
        V05{V05 Metas atingidas?}
    end
    subgraph E3[Etapa 3: serviço de áudio]
        S01[S01 Serviço e contrato]
        S02[S02 Qualidade do áudio]
        S03[S03 Alinhamento forçado]
        S04[S04 Prosódia acústica]
        S05[S05 Calibrar a confiança]
        S06[S06 Carga e monitoramento]
        S07[S07 Piloto]
        S08[S08 Ligar ao backend]
    end
    T01 --> T03 --> T04
    T02 --> T04
    T02 --> T05
    T02 --> T06 --> T07
    T04 --> T08
    T07 --> T08 --> T09
    T05 --> T09
    T07 --> T10
    V01 --> V02 --> V04
    V02 --> S02
    V02 --> S03
    T01 --> V04
    T02 --> V04
    V04 --> V05
    V05 -->|Não: testar outro modelo| V04
    S01 --> V04
    V05 -->|Sim| S08
    S01 --> S08
    T02 --> S08
    S01 --> S02 --> S05
    S01 --> S03 --> S04 --> S05
    T04 --> S05
    S05 --> S07
    S06 --> S07
    S08 --> S06
    V03 --> S04
    V04 --> S05
    T09 --> S07
```

## Etapa 1: backend Go e telas atuais

| Task | O que fazer | Pronto quando | Depende de | PRD |
|---|---|---|---|---|
| **T01 Acentos** (feita) | Antes, "avó" e "avô" eram iguais na comparação. Tratar diferença só de acento ou cedilha como caso duvidoso, para o professor decidir | "avô" lido no lugar de "avó" aparece sinalizado e pede revisão, contado como correto até o professor ajustar; caixa, pontuação e grafias de mesmo som (à/a, têm/tem) seguem ignoradas | nenhuma | 5.2 |
| **T02 Modelo e versão** (feita) | Guardar em cada análise o modelo usado, a versão do cálculo e a transcrição original | Toda análise nova mostra modelo e versão; leituras antigas abrem sem erro | nenhuma | 8.3, 13.3 |
| **T03 Repetições e autocorreções** (feita) | Separar repetição e autocorreção de palavra acrescentada; marcar hesitação pelas pausas | Repetir palavra ou se corrigir não reduz a precisão; os casos aparecem na contagem | T01 | 5.2 |
| **T04 Índice de confiança** (feita) | Calcular nota de 0 a 100 com reconhecimento, alinhamento e palavras duvidosas, guardando os motivos | Abaixo de 70 exige revisão; a tela diz o motivo; limites configuráveis e marcados como provisórios | T02, T03 | 5.6 |
| **T05 Reprocessamento** (feita, com nova gravação depois da rejeição) | Permitir nova análise da mesma gravação, criando outra versão | A versão anterior continua consultável; ajustes humanos não são apagados; áudio já descartado gera aviso claro | T02 | 9, FL-016 |
| **T06 Correção por palavra** (feita) | Permitir marcar cada palavra como correta, trocada, omitida ou acrescentada e editar a transcrição | Os indicadores são recalculados; ficam registrados autor, data, antes, depois e motivo | T02 | 6.2, 6.3 |
| **T07 Aprovar ou rejeitar** (feita; aprovar é publicar) | Criar a decisão do revisor, com justificativa na rejeição, e o ajuste da prosódia | Leitura rejeitada não chega ao aluno nem aos indicadores | T06 | 6.2 |
| **T08 Fila e amostra** (feita) | Listar pendências com motivo e tempo de espera; sortear 10% para revisão | Só aparece o que o perfil pode ver; o sorteio é registrado e reproduzível | T04, T07 | 6.1, 10.3 |
| **T09 Telas de revisão** (feita) | Levar a fila, a confiança, o áudio por trecho e a correção por palavra às telas atuais | O professor revisa sem sair da página; layout conferido com as telas existentes, inclusive vazio e texto longo | T05, T08 | 6.2, 10 |
| **T10 Relatórios e exportação** (feita) | Consolidar por turma e escola; exportar CSV e Excel; comparar início e fim do período | Só entram leituras aprovadas; textos não equivalentes não são comparados | T07 | FL-013 a FL-015 |
| **T11 Diagnóstico** (feita) | A IA (Sonnet) classifica o leitor pelas referências oficiais e explica dificuldades e próximos passos | A categoria que contraria os cortes é recusada; gravação pouco confiável fica inconclusiva; o professor pode mudar a categoria; o aluno não vê a categoria | T04, T06, T07 | 5.4, 6 |

### Categorias e referências da T11

| Categoria | Critério | Apto |
|---|---|---|
| Pré-leitor | Até 10 palavras corretas por minuto, ou parou até a décima palavra | Não |
| Leitor iniciante | Menos da metade da velocidade da série | Não |
| Leitor em desenvolvimento | Metade da velocidade ou mais, sem cumprir velocidade e precisão | Não |
| Leitor fluente | Cumpre a velocidade da série e acerta mais de 90% das palavras | Sim |

| Série | Palavras corretas por minuto | Fonte da velocidade |
|---|---|---|
| 1º ano | 60 | MEC, Caderno da PNA (2019, p. 34) |
| 2º ano | mais de 65 | CAEd/UFJF |
| 3º ano | 90 | MEC, Caderno da PNA |
| 4º ano | 100 | MEC, Caderno da PNA |
| 5º ano | 130 | MEC, Caderno da PNA |
| 6º ano em diante | sem referência; não há categoria | |

Limites conhecidos, para conferir com os especialistas:

- **A tabela da PNA foi lida em artigo que a cita**, porque o site do MEC não abriu para leitura automática. Conferir no documento original.
- **A PNA fala em número médio de palavras lidas por minuto**, sem precisão. A precisão de 90% é do CAEd, definida para o 2º ano, e foi estendida às outras séries.
- **O corte de iniciante para em desenvolvimento não é oficial.** O CAEd tem uma faixa só entre pré-leitor e fluente. A divisão é do Didax e não muda quem está apto.
- **São metas de fim de ano.** No começo do ano, "ainda não apto" é esperado para boa parte da turma.

Além das tasks, a tela **Textos de leitura** permite cadastrar, editar, arquivar e reativar textos da escola, com série e dificuldade. Sem dois textos de mesma série e dificuldade, a comparação de início e fim só acontece com releitura.

O consolidado por **rede** (FL-014) não está em T10: depende de definir como as escolas de uma rede se agrupam e quem pode ver esses dados.

## Etapa 2: validação com especialistas

Esta etapa depende de pessoas e autorizações, não só de código. O que não depende delas está pronto:

| Task | Pronto | Falta |
|---|---|---|
| V01 | [Minuta das autorizações](DIDAX-FL-VAL-003-autorizacoes-lgpd.md), com o termo para o responsável | Parecer e aprovação |
| V02 | [Protocolo de gravação e marcação](DIDAX-FL-VAL-001-protocolo-gravacoes.md) e planilhas com conferência automática | Gravações e dois especialistas |
| V03 | [Rascunho da rubrica](DIDAX-FL-VAL-002-rubrica-prosodia.md) e cálculo da concordância | Revisão e teste com especialistas |
| V04 | Comando `leitura-benchmark`, que mede com a mesma regra da produção | Rodar com as gravações da V02 |
| V05 | O relatório diz se cada meta foi atingida, não foi ou ainda é inconclusiva | A decisão |

| Task | O que fazer | Pronto quando | Depende de |
|---|---|---|---|
| **V01 Autorizações** | Definir base legal, autorização dos responsáveis, retenção e envio de voz a terceiros | Documento aprovado antes da primeira coleta | nenhuma |
| **V02 Gravações de referência** | Reunir leituras de níveis, sotaques, aparelhos e ruídos variados, avaliadas por especialistas | Cada gravação tem marcação humana por palavra; tamanho da amostra definido com os especialistas | V01 |
| **V03 Rubrica de prosódia** | Definir níveis e critérios com especialistas em alfabetização | Dois avaliadores chegam a resultados próximos usando a rubrica | nenhuma |
| **V04 Benchmark** | Comparar reconhecedores em qualidade, tempo e custo por gravação | Relatório com resultados por nível de leitura e condição de áudio | V02, S01, T01, T02 |
| **V05 Decisão** | Escolher o modelo ou repetir o teste | Decisão registrada com os números | V04 |

### Metas de referência do PRD (seção 13.3)

- Erro de transcrição abaixo de 10% em áudios elegíveis.
- Erro médio de até 5 palavras corretas por minuto.
- Concordância de pelo menos 85% na classificação dos erros.
- Correlação de pelo menos 0,80 na prosódia. Só pode ser medida depois de S04.

**Ponto de atenção do benchmark:** medir quantos erros reais da criança o modelo "conserta" na transcrição. Esse caso gera acerto falso com confiança alta.

## Etapa 3: serviço de áudio em Python

| Task | O que fazer | Pronto quando | Depende de |
|---|---|---|---|
| **S01 Serviço e contrato** (feita, uso local) | Criar o `reading-ai-engine` com contrato, primeiro modelo e comando de benchmark | Analisa um áudio localmente por HTTP; testes passam | nenhuma |
| **S02 Qualidade do áudio** | Calibrar com gravações reais a detecção de silêncio, volume, distorção e ruído, que já existe com limites provisórios; avaliar detecção de mais de uma voz | Áudio inválido não recebe nota e o aluno é orientado a regravar | S01, V02 |
| **S03 Alinhamento forçado** | Localizar no áudio cada palavra do texto esperado | Resultado igual ou melhor que o alinhamento atual nas gravações de referência | S01, V02 |
| **S04 Prosódia acústica** | Medir entonação, ritmo, pausas e continuidade conforme a rubrica | Meta de correlação medida e registrada | S03, V03 |
| **S05 Calibrar a confiança** | Ajustar os limites e medir resultados errados que seriam publicados | Limites definidos com dados; decisão formal sobre publicação automática | S02, S04, T04, V04 |
| **S06 Carga e monitoramento** | Medir fila, falhas, tempo e custo por gravação; testar pico e queda do provedor | O volume máximo previsto é processado e os alertas funcionam | S08 |
| **S07 Piloto** | Rodar com um grupo pequeno de turmas | Critérios da seção 17 do PRD conferidos | S05, S06, T09 |
| **S08 Ligar ao backend** | Escolher a hospedagem e chamar o serviço pela fila atual, no lugar da transcrição de hoje | Se o serviço cair, a leitura segue para revisão manual; dá para voltar à transcrição anterior por configuração | V05, S01, T02 |

## Decisões tomadas

| Decisão | Regra |
|---|---|
| Amostra (T08) | 10% das leituras aprovadas de cada turma desde o último sorteio, arredondado para cima e no mínimo uma. A coordenação inicia o sorteio; semente, universo e sorteadas ficam gravados |
| Quem confere (T08) | A coordenação, no recorte dela. Ela confirma ou devolve ao professor, sem mudar a medida. Direção e administração só acompanham |
| Leitura sem áudio (T08) | Com mais de 80 dias do envio, ou de aluno anonimizado, não entra no sorteio e aparece contada à parte |
| Recorte da coordenação | Quem vê só as turmas que coordena vê só atividades, produções, leituras, evolução, intervenções e painel dessas turmas, em todo o Letramento. A biblioteca de propostas continua da escola inteira |
| Início e fim do período (T10) | Compara a primeira e a última leitura aprovada do aluno só quando o tipo de avaliação, a série e a dificuldade do texto são os mesmos. Texto sem dificuldade informada só se compara com ele mesmo. Texto relido e medida feita por versão diferente do sistema aparecem como aviso, sem bloquear |
| Textos da escola | Quem cadastrou ou a administração edita e arquiva; os do DIDAX não mudam. Depois de usado numa avaliação, o conteúdo não muda mais. Mudança de série ou dificuldade vale só para as próximas avaliações |
| Médias do relatório (T10) | Usam a última leitura de cada aluno no período, contada pelo dia em que ele leu. A escola aparece por série e por turma, sem uma média única. Aluno que trocou de turma é comparado dentro de cada turma |
| Exportação (T10) | CSV com uma linha por leitura; Excel com leituras, início e fim, turmas e séries. Segue o recorte de quem baixa e fica no histórico da escola |
| Benchmark (V04) | A comparação com os especialistas é feita no backend, com a regra da produção; o serviço em Python só transcreve. Modelos são comparados só nas gravações que todos transcreveram |
| Meta atingida (V05) | Só quando o intervalo de 95% inteiro cumpre a meta, com pelo menos 20 alunos. O mínimo é provisório |
| Tipo de erro (V04) | O PRD não define a conta. Entre as palavras que a pessoa ou o sistema marcou como erro, é a parte em que os dois deram o mesmo tipo |

## Decisões pendentes

| Decisão | Bloqueia |
|---|---|
| Hospedagem do serviço: custo e necessidade de GPU | S08 |
| Prazo e exigências do edital citado no PRD | prioridade da etapa 3 |
| Regra da amostra no Termo de Referência do edital: confirmar se é compatível com a adotada na T08 | contratação |
| Retenção do áudio: hoje são 90 dias, o que limita auditoria e reprocessamento | T05, V01 |
| Especialistas e origem das gravações | V02, V03 |
| Autorização do responsável: o sistema não registra nem confere antes de gravar | V01 e o uso atual |
| Volume máximo por janela de aplicação | S06 |

## Adaptações do PRD ao Didax

- **Banco:** o PRD cita PostgreSQL; o plano mantém o MongoDB atual.
- **Fila e arquivos:** o PRD sugere Cloudflare; o plano usa a fila e o armazenamento que já existem.
- **Rotas:** as da seção 9 são propostas. As novas funções entram nas rotas atuais de leitura, sem duplicar o módulo.
- **Acesso ao áudio:** hoje o áudio passa pelo backend, com verificação de permissão. As URLs temporárias só são necessárias se isso mudar.

## Regra de conclusão

Toda task de código termina com testes automatizados, tratamento de falhas, isolamento entre escolas verificado e documentação atualizada. A etapa 1 usa reconhecedor simulado nos testes; ela **não** comprova a qualidade com vozes infantis, o que só a etapa 2 faz.

## Referências no código

- Comparação, medição e prosódia: [domain/literacy/reading.go](../backend/internal/domain/literacy/reading.go)
- Tentativa, ajustes e publicação: [domain/literacy/reading_attempt.go](../backend/internal/domain/literacy/reading_attempt.go)
- Fluxo e transcrição: [app/literacy/reading.go](../backend/internal/app/literacy/reading.go)
- Fila: [app/literacy/jobs.go](../backend/internal/app/literacy/jobs.go)
- Reconhecedor de fala: [adapters/stt/stt.go](../backend/internal/adapters/stt/stt.go)
- Serviço de áudio: [reading-ai-engine](../reading-ai-engine/README.md)
- Telas: [ReadingActivityPage.jsx](../frontend/src/pages/ReadingActivityPage.jsx) e [ReadingHomePage.jsx](../frontend/src/pages/ReadingHomePage.jsx)
