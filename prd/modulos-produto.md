# Didax: módulos do produto

8 de dezembro de 2026 · Ton

## Resumo

O Didax passa a ser vendido como um núcleo, o **Didax Essencial**, mais quatro módulos pagos: **Engajamento**, **Família**, **Vida escolar** e **Fluência leitora**.

Todas essas funcionalidades já existem no sistema. O trabalho é ligar e desligar cada módulo por escola, pelo backoffice, sem apagar nada do que existe.

Escolas novas nascem só com o Essencial. Escolas que já usam o Didax continuam com tudo ligado.

Três dos quatro módulos pagos estão prontos para vender hoje. A Fluência leitora ainda não está.

## Núcleo: Didax Essencial

O Essencial é tudo o que o piloto vende: planejar, avaliar, corrigir e mostrar à gestão onde a turma está. Ele é grande de propósito. Se tirarmos qualquer bloco, a história de venda quebra.

| Bloco | O que entra | Por que fica no núcleo |
| --- | --- | --- |
| Planejamento | Plano anual, sequência de aulas de cada unidade gerada pela IA, planos de aula, adaptações, calendário, biblioteca | É o uso diário do professor. Sem ele não há hábito. |
| Avaliação e correção | Banco de questões, provas, correção por folha de respostas com QR Code, correção de questões abertas | É o gancho comercial: devolve horas ao professor. |
| Diagnóstico | Diagnóstico por habilidade da BNCC, atividades de recuperação, intervenções | É o que a coordenação compra. |
| Gestão | Painéis da coordenação e da direção, turmas e alunos, histórico da escola | Quem paga é a gestão, e ela precisa ver valor desde o primeiro dia. |
| Assistente de IA | Tuco (chat) e geração de conteúdo | O custo da IA já é controlado pela franquia de créditos de cada escola. |

A IA não é um módulo. A alavanca de preço dela é a **franquia mensal de créditos**, que já existe e é ajustada por escola no backoffice. Escola que usa mais IA compra mais crédito.

## Módulos pagos

| Módulo | O que entra | Para quem vender | Situação |
| --- | --- | --- | --- |
| **Engajamento** | Materiais de aula gerados pela IA (slides e atividades), quiz e quiz ao vivo em sala: telão, alunos entrando pelo celular com QR Code, placar e relatório | Escola privada e prefeitura | Pronto |
| **Família** | Portal dos responsáveis: notas, atividades e boletim do filho | Escola privada, como argumento de retenção de matrícula | Pronto |
| **Vida escolar** | Frequência (chamada) e boletim | Escola que não tem outro sistema para esses registros | Pronto |
| **Fluência leitora** | Leitura em voz alta gravada pelo aluno, com pontuação de fluência | Prefeitura (pauta de alfabetização) | Não vendável ainda |

**Engajamento.** É o módulo de conteúdo para a sala de aula. Materiais, quiz comum e quiz ao vivo são vendidos juntos porque já ficam na mesma tela do sistema: o quiz é uma aba de Materiais. Separar não faria sentido para quem compra e dobraria o trabalho de teste.

**Família.** Hoje o módulo é só o portal. Ainda não existe aviso automático para os responsáveis (e-mail, push ou WhatsApp); os avisos atuais do sistema são internos, para professor e gestão. Se o aviso para a família for parte da promessa de venda, ele precisa ser construído.

**Vida escolar.** Frequência e boletim são registro oficial da escola. Escola privada costuma já ter um sistema de gestão (ERP), e rede municipal costuma ter diário próprio ou da secretaria. No núcleo, isso geraria dado duplicado e a pergunta "qual sistema vale?". Por isso o módulo vem desligado e só é ligado onde a escola não tem outro sistema. Se a Família estiver ligada sem a Vida escolar, o portal mostra notas e atividades, mas não o boletim.

**Fluência leitora.** A funcionalidade existe, mas está desligada porque ainda não há transcrição real do áudio. O próprio sistema avisa que a pontuação não é nota oficial. Ela entra no catálogo, mas **não pode ser vendida** até isso ser resolvido.

## Pacotes de referência

Os pacotes são combinações de módulos prontas no backoffice. Mudar um pacote ou o preço não exige nova versão do sistema.

| Cliente | Pacote |
| --- | --- |
| Escola privada | Essencial + Família + Engajamento |
| Prefeitura | Essencial + Engajamento; Fluência quando estiver pronta; Rede, se confirmada (ver Riscos) |
| Piloto | Só o Essencial |

O piloto usa só o Essencial de propósito. Com os módulos pagos ligados, não daria para saber qual parte do produto gerou valor.

## Como liberamos

- **Backoffice:** cada escola ganha uma aba "Módulos", com um interruptor por módulo e um botão para aplicar um pacote. Toda mudança fica registrada na auditoria.
- **Escolas atuais:** continuam com tudo ligado. Nada é apagado.
- **Escola nova:** nasce com o Essencial.
- **Módulo desligado:** some do menu e das telas, e o sistema recusa o acesso mesmo por link direto. Os dados ficam guardados: se o módulo for religado, tudo volta como estava.
- **Esforço estimado:** 3 a 5 dias de desenvolvimento, com testes. É uma estimativa; o maior risco é algum módulo aparecer em uma tela que não previmos.
- **Ordem:** fica pronto antes da migração do banco de dados, porque o piloto precisa disso e a mudança é pequena.

## Riscos e decisões pendentes

1. **Visão de rede para prefeitura (não verificado).** Um contrato na faixa de R$ 65 mil/ano tende a pedir que a secretaria compare escolas. Hoje os painéis são por escola. Se as prefeituras do piloto pedirem isso, vira um quinto módulo ("Rede"), e é algo a construir, não só um interruptor. Precisamos confirmar com o Igor.
2. **Aviso para a família.** Decidir se entra na promessa do módulo Família. Se entrar, é desenvolvimento novo.
3. **Fluência leitora.** Decidir se investimos na transcrição real agora ou se o módulo fica fora da primeira oferta.
4. **Preço.** Os valores citados (R$ 240 por professor, R$ 3.700 por escola, R$ 65 mil/ano por prefeitura) ainda não estão ligados a pacotes. A estrutura acima permite qualquer combinação, mas a tabela de preços por pacote precisa ser definida.
