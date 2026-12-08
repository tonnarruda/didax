# TASKS — Folha de respostas com QR Code

## F0 · Armazenamento persistente
- [x] Adapter R2 (S3 SigV4 em Go puro, sem SDK) implementando `ports.BlobStorage`, com cifra AES-GCM antes do envio
- [x] `R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET` no config e no `render.yaml`; sem elas, disco local
- [x] Scans de correção e áudios de fluência passam a usar o storage escolhido

## F1 · Folha de respostas
- [x] `domain/answersheet`: folha, layout v1 (geometria em mm), token HMAC, payload do QR, conferência da versão da prova (SC-02 a SC-05)
- [x] Porta e repositórios (memrepo e Mongo `answer_sheets`) com os índices únicos
- [x] PDF das folhas (fpdf + QR do gozxing) e rota `GET /v1/assessments/{id}/answer-sheets.pdf` (SC-01)

## F2 · Leitura (OMR em Go)
- [x] `pkg/omr`: decodificação com redução de tamanho, QR, marcas de canto, orientação, homografia, preenchimento por bolha, estados e confiança, nitidez, imagem normalizada (SC-13 a SC-17)
- [x] Gerador sintético de folhas preenchidas para teste (perspectiva, rotação 0/90/180/270, ruído, desfoque, X leve, rasura, duas marcadas)
- [x] `pkg/pdfimages`: imagem de cada página do PDF (pdfcpu) (SC-11)

## F3 · Lote, fila, revisão e lançamento
- [x] `domain/scan` (lote, página, estados) e repositórios (`scan_batches`, `scan_pages`), fila com lease entre escolas
- [x] `app/scan`: envio, worker, identificação, lançamento pelo serviço de correções (SC-20, SC-22, SC-26), revisão, reprocessar, descartar
- [x] Rotas, `openapi.yaml`, ligação no `main.go`
- [x] Front: botão Folhas de resposta, modal Ler folhas com QR, tela do lote e revisão

## F5 · Folha v2 (08/12/2026)
- [x] Layout v2 único: QR à esquerda, cabeçalho com escola, aluno, turma e ano, 3 colunas de 30 com moldura e letras no topo; v1 removida (folha v1 recusada com `old_sheet_version`, novo download gera v2)
- [x] Leitor: melhor quadrilátero (não o primeiro), só manchas pretas como marca, área mínima e escala das marcas conferidas
- [x] Teste de taxa da v2 (20 folhas na suíte; 100 folhas avulso: 0 erradas, 0 perdidas)

## F6 · PDF vetorial (08/12/2026)
- [x] Páginas do PDF renderizadas pelo PDFium (WebAssembly, sem cgo, sem acesso ao disco), com anotações e formulários; extração da imagem embutida como reserva
- [x] Teste: folha v2 real preenchida como desenho vetorial é lida (QR, aluno e respostas)

## F7 · Marcas de 4 mm (08/12/2026)
- [x] Marcas de canto reduzidas de 8 para 4 mm; leitor ajustado (forma, extremos, exclusão do QR, penalidade de tamanho)
- [x] Baterias sintéticas: 100 folhas sem erro; desfoque 1–3: 0 erradas, 3 de 60 "Não lidas"

## F4 · Verificação
- [x] Testes de domínio, OMR sintético, serviço e HTTP
- [x] Smoke no navegador (07/12/2026, API local, folhas sintéticas): folhas baixadas, 3 fotos enviadas, 2 notas lançadas direto (uma de cabeça para baixo), 1 revisada (X leve e duas marcadas) e lançada; notas conferidas; lote em 375 px sem rolagem horizontal. Sem evidência anotada por caso: falta a rodada de QA formal
- [ ] Massa real: imprimir, preencher e fotografar folhas (celulares diferentes, luz, inclinação) e medir a concordância (meta 99%, PRD 12.3)
- [x] Privacidade: anonimizar ou excluir o aluno apaga folhas, páginas lidas e imagens (F4-03)
- [x] Chave do QR guardada no banco (`app_secrets`), gerada na primeira subida; `SHEET_TOKEN_KEY` opcional
- [ ] Configurar no Render: `R2_*` (conta Cloudflare com cartão)
