// Testes de leads-apps-script.gs com planilha e e-mail falsos.
// Rodar: node --test landing-page/test/apps-script.test.js
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const { test } = require('node:test');

const SOURCE = fs.readFileSync(path.join(__dirname, '..', 'leads-apps-script.gs'), 'utf8');

// Cabeçalho da primeira versão do script, que já está na planilha de produção.
const OLD_HEADER = [
  'recebido_em', 'tipo', 'nome', 'cargo', 'escola', 'cidade_uf', 'faixa_alunos',
  'email', 'whatsapp', 'consentimento', 'pagina', 'utm_source', 'utm_medium', 'utm_campaign',
];

function fakeSheet(rows) {
  const data = rows.map((r) => r.slice());
  const width = () => data.reduce((m, r) => Math.max(m, r.length), 0);
  return {
    data,
    getLastRow: () => data.length,
    getLastColumn: () => width(),
    appendRow: (r) => data.push(r.slice()),
    getRange: (row, col, nRows = 1, nCols = 1) => ({
      getValues: () => {
        const out = [];
        for (let i = 0; i < nRows; i++) {
          const src = data[row - 1 + i] || [];
          out.push(Array.from({ length: nCols }, (_, j) => (src[col - 1 + j] ?? '')));
        }
        return out;
      },
      setValues: (vals) => vals.forEach((r, i) => r.forEach((v, j) => {
        data[row - 1 + i][col - 1 + j] = v;
      })),
    }),
  };
}

function load({ sheet, props = {} }) {
  const mails = [];
  const logs = [];
  const ctx = {
    console: { log: (m) => logs.push(m), warn() {}, error() {} },
    JSON, Date, Math, String,
    LockService: { getScriptLock: () => ({ waitLock() {}, releaseLock() {} }) },
    SpreadsheetApp: {
      getActiveSpreadsheet: () => ({ getSheets: () => [sheet], getUrl: () => 'https://docs.google.com/spreadsheets/d/x' }),
    },
    PropertiesService: { getScriptProperties: () => ({ getProperty: (k) => props[k] ?? null }) },
    MailApp: { sendEmail: (...args) => mails.push(args.length === 1 ? args[0] : { to: args[0], subject: args[1], body: args[2] }) },
    ContentService: {
      MimeType: { JSON: 'json' },
      createTextOutput: (t) => ({ text: t, setMimeType() { return this; } }),
    },
  };
  vm.createContext(ctx);
  vm.runInContext(SOURCE, ctx);
  return { ctx, mails, logs };
}

const post = (ctx, obj) => JSON.parse(ctx.doPost({ postData: { contents: JSON.stringify(obj) } }).text);

const LEAD = {
  tipo: 'contato', nome: 'Ana', escola: 'Escola Azul', email: 'ana@escola.com',
  whatsapp: '(11) 90000-0000', mensagem: 'Oi', consentimento: 'sim',
  recebido_em: '2026-12-02T12:00:00.000Z', utm_source: 'instagram',
};

test('planilha com cabeçalho antigo: acrescenta as colunas novas no fim sem mexer na linha existente', () => {
  const sheet = fakeSheet([OLD_HEADER, ['2026-12-02', 'teste', 'Teste Claude 2']]);
  const { ctx } = load({ sheet });
  assert.deepEqual(post(ctx, LEAD), { ok: true });

  const header = sheet.data[0];
  assert.deepEqual(header.slice(0, OLD_HEADER.length), OLD_HEADER, 'colunas antigas no lugar');
  assert.deepEqual(header.slice(OLD_HEADER.length), ['mensagem', 'faixa_professores']);
  assert.equal(sheet.data[1][2], 'Teste Claude 2', 'linha antiga intacta');

  const row = sheet.data[2];
  assert.equal(row[header.indexOf('nome')], 'Ana');
  assert.equal(row[header.indexOf('mensagem')], 'Oi');
  assert.equal(row[header.indexOf('utm_source')], 'instagram');
});

test('planilha vazia ganha o cabeçalho completo', () => {
  const sheet = fakeSheet([]);
  const { ctx } = load({ sheet });
  post(ctx, LEAD);
  assert.ok(sheet.data[0].includes('mensagem'));
  assert.equal(sheet.data.length, 2);
});

test('nº de professores: grava na coluna própria e vai no aviso; faixa_alunos antiga continua gravada', () => {
  const sheet = fakeSheet([]);
  const { ctx, mails } = load({ sheet, props: { NOTIFY_EMAIL: 'time@exemplo.com' } });
  post(ctx, { ...LEAD, faixa_professores: '16 a 40', faixa_alunos: '201 a 500' });
  const header = sheet.data[0];
  assert.equal(sheet.data[1][header.indexOf('faixa_professores')], '16 a 40');
  assert.equal(sheet.data[1][header.indexOf('faixa_alunos')], '201 a 500');
  assert.match(mails[0].body, /Nº de professores: 16 a 40/);
  assert.doesNotMatch(mails[0].body, /Nº de alunos/);

  post(ctx, LEAD);
  assert.match(mails[1].body, /Nº de professores: —/);
});

test('fórmula injetada vira texto', () => {
  const sheet = fakeSheet([]);
  const { ctx } = load({ sheet });
  post(ctx, { ...LEAD, nome: '=HYPERLINK("http://x")' });
  const header = sheet.data[0];
  assert.equal(sheet.data[1][header.indexOf('nome')], '\'=HYPERLINK("http://x")');
});

test('aviso por e-mail: vai para NOTIFY_EMAIL com resposta para o lead; sem a propriedade, não manda', () => {
  const withMail = load({ sheet: fakeSheet([]), props: { NOTIFY_EMAIL: 'time@exemplo.com' } });
  post(withMail.ctx, LEAD);
  assert.equal(withMail.mails.length, 1);
  const m = withMail.mails[0];
  assert.equal(m.to, 'time@exemplo.com');
  assert.equal(m.replyTo, 'ana@escola.com');
  assert.match(m.subject, /Escola Azul/);
  assert.match(m.body, /Origem: instagram/);
  assert.match(m.body, /Planilha: https:\/\/docs\.google\.com/);

  post(withMail.ctx, { ...LEAD, utm_source: undefined });
  assert.match(withMail.mails[1].body, /Origem: direto/);

  const noMail = load({ sheet: fakeSheet([]) });
  post(noMail.ctx, LEAD);
  assert.equal(noMail.mails.length, 0);
});

test('envio de teste (tipo=teste) grava mas não avisa', () => {
  const sheet = fakeSheet([]);
  const { ctx, mails } = load({ sheet, props: { NOTIFY_EMAIL: 'time@exemplo.com' } });
  post(ctx, { ...LEAD, tipo: 'teste' });
  assert.equal(sheet.data.length, 2);
  assert.equal(mails.length, 0);
});

test('e-mail fora do ar não derruba a gravação', () => {
  const sheet = fakeSheet([]);
  const { ctx } = load({ sheet, props: { NOTIFY_EMAIL: 'time@exemplo.com' } });
  ctx.MailApp.sendEmail = () => { throw new Error('cota'); };
  assert.deepEqual(post(ctx, LEAD), { ok: true });
  assert.equal(sheet.data.length, 2);
});

test('testarEmail manda o teste quando há NOTIFY_EMAIL e orienta quando não há', () => {
  const ok = load({ sheet: fakeSheet([]), props: { NOTIFY_EMAIL: 'time@exemplo.com' } });
  ok.ctx.testarEmail();
  assert.equal(ok.mails.length, 1);
  assert.equal(ok.mails[0].to, 'time@exemplo.com');

  const missing = load({ sheet: fakeSheet([]) });
  missing.ctx.testarEmail();
  assert.equal(missing.mails.length, 0);
  assert.match(missing.logs[0], /NOTIFY_EMAIL/);
});
