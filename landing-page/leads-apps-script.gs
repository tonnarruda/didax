/**
 * Recebe os leads da landing page do Didax: grava uma linha por lead e avisa
 * o time por e-mail.
 *
 * Instalar (uma vez):
 * 1. Na planilha ("Didax · Leads da landing"): Extensões → Apps Script.
 *    Apague o conteúdo, cole este arquivo inteiro e salve.
 * 2. Engrenagem "Configurações do projeto" → Propriedades do script → adicione
 *    NOTIFY_EMAIL com o e-mail que recebe o aviso de cada lead (vários: separe
 *    por vírgula). Sem ela, grava mas não avisa.
 * 3. No editor, escolha a função "testarEmail" e clique em Executar. Autorize
 *    o envio de e-mail; chega uma mensagem de teste.
 * 4. Implantar → Nova implantação → App da Web (Executar como: Eu; Quem pode
 *    acessar: Qualquer pessoa). A URL /exec vira LEADS_SHEET_URL no Vercel.
 *
 * Atualizar o código depois: Implantar → Gerenciar implantações → lápis →
 * Versão: "Nova versão". "Nova implantação" gera OUTRA URL e a landing
 * continua chamando a antiga.
 *
 * As colunas são lidas pelo nome no cabeçalho: coluna nova é acrescentada no
 * fim, sem mexer nas linhas que já existem.
 */

var COLUMNS = [
  'recebido_em', 'tipo', 'nome', 'cargo', 'escola', 'cidade_uf', 'faixa_alunos',
  'email', 'whatsapp', 'mensagem', 'consentimento', 'pagina',
  'utm_source', 'utm_medium', 'utm_campaign', 'faixa_professores',
];

function doPost(e) {
  var data;
  var lock = LockService.getScriptLock();
  lock.waitLock(10000);
  try {
    data = JSON.parse(e.postData.contents);
    var sheet = leadsSheet();
    var header = ensureHeader(sheet);
    sheet.appendRow(header.map(function (c) {
      var v = data[c] == null ? '' : String(data[c]);
      // Evita injeção de fórmula ao abrir a planilha (=, +, -, @).
      return /^[=+\-@]/.test(v) ? "'" + v : v;
    }));
  } catch (err) {
    return json({ ok: false, error: String(err) });
  } finally {
    lock.releaseLock();
  }
  // Fora do lock e sem derrubar a gravação: o lead já está salvo.
  try {
    notify(data);
  } catch (err) {
    console.error('aviso por e-mail falhou: ' + err);
  }
  return json({ ok: true });
}

function leadsSheet() {
  return SpreadsheetApp.getActiveSpreadsheet().getSheets()[0];
}

// Garante o cabeçalho com todas as COLUMNS e devolve a ordem real das colunas.
function ensureHeader(sheet) {
  if (sheet.getLastRow() === 0) {
    sheet.appendRow(COLUMNS);
    return COLUMNS.slice();
  }
  var width = Math.max(sheet.getLastColumn(), 1);
  var header = sheet.getRange(1, 1, 1, width).getValues()[0].map(String);
  var missing = COLUMNS.filter(function (c) { return header.indexOf(c) === -1; });
  if (missing.length) {
    sheet.getRange(1, header.length + 1, 1, missing.length).setValues([missing]);
    header = header.concat(missing);
  }
  return header;
}

function notifyEmail() {
  return PropertiesService.getScriptProperties().getProperty('NOTIFY_EMAIL') || '';
}

function notify(d) {
  var to = notifyEmail();
  if (!to || !d || d.tipo === 'teste') return;
  var lines = [
    'Novo pedido de contato pela landing do Didax.',
    '',
    'Nome: ' + (d.nome || ''),
    'Cargo: ' + (d.cargo || '—'),
    'Escola: ' + (d.escola || ''),
    'Cidade/UF: ' + (d.cidade_uf || '—'),
    'Nº de professores: ' + (d.faixa_professores || '—'),
    'E-mail: ' + (d.email || ''),
    'WhatsApp: ' + (d.whatsapp || ''),
    '',
    'Mensagem:',
    d.mensagem || '—',
    '',
    'Origem: ' + ([d.utm_source, d.utm_medium, d.utm_campaign].filter(Boolean).join(' / ') || 'direto'),
    'Recebido em: ' + (d.recebido_em || ''),
    '',
    'Planilha: ' + SpreadsheetApp.getActiveSpreadsheet().getUrl(),
  ];
  var mail = {
    to: to,
    subject: 'Novo lead Didax: ' + (d.escola || d.nome || 'sem nome'),
    body: lines.join('\n'),
  };
  // Responder o aviso vai direto para quem pediu contato.
  if (d.email) mail.replyTo = d.email;
  MailApp.sendEmail(mail);
}

/** Rode pelo editor: autoriza o envio e manda um e-mail de teste. */
function testarEmail() {
  var to = notifyEmail();
  if (!to) {
    console.log('Defina NOTIFY_EMAIL em Configurações do projeto → Propriedades do script.');
    return;
  }
  ensureHeader(leadsSheet());
  MailApp.sendEmail(to, 'Didax · avisos de lead ligados', 'A partir de agora cada lead da landing chega neste e-mail.');
  console.log('E-mail de teste enviado para ' + to);
}

function json(obj) {
  return ContentService.createTextOutput(JSON.stringify(obj)).setMimeType(ContentService.MimeType.JSON);
}
