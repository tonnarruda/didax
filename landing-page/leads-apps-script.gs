/**
 * Recebe os leads da landing page do Didax e grava uma linha por lead.
 *
 * Como instalar (uma vez, ~3 minutos):
 * 1. Crie uma planilha no Google Sheets (ex.: "Didax · Leads da landing").
 * 2. Menu Extensões → Apps Script. Apague o conteúdo e cole este arquivo inteiro. Salve.
 * 3. Implantar → Nova implantação → tipo "App da Web".
 *    - Executar como: Eu
 *    - Quem pode acessar: Qualquer pessoa
 * 4. Autorize o acesso à planilha e copie a URL que termina em /exec.
 * 5. Entregue essa URL para virar a variável LEADS_SHEET_URL no Vercel.
 *    Ela não vai para o git nem para o navegador: só a função /api/lead a conhece.
 */

var COLUMNS = [
  'recebido_em', 'tipo', 'nome', 'cargo', 'escola', 'cidade_uf', 'faixa_alunos',
  'email', 'whatsapp', 'consentimento', 'pagina', 'utm_source', 'utm_medium', 'utm_campaign',
];

function doPost(e) {
  var lock = LockService.getScriptLock();
  lock.waitLock(10000);
  try {
    var data = JSON.parse(e.postData.contents);
    var sheet = SpreadsheetApp.getActiveSpreadsheet().getSheets()[0];
    if (sheet.getLastRow() === 0) sheet.appendRow(COLUMNS);
    sheet.appendRow(COLUMNS.map(function (c) {
      var v = data[c] == null ? '' : String(data[c]);
      // Evita injeção de fórmula ao abrir a planilha (=, +, -, @).
      return /^[=+\-@]/.test(v) ? "'" + v : v;
    }));
    return json({ ok: true });
  } catch (err) {
    return json({ ok: false, error: String(err) });
  } finally {
    lock.releaseLock();
  }
}

function json(obj) {
  return ContentService.createTextOutput(JSON.stringify(obj)).setMimeType(ContentService.MimeType.JSON);
}
