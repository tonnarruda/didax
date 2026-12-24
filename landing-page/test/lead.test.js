// Testes de api/lead.js. Rodar: node --test landing-page/test/lead.test.js
// Ficam fora de api/ porque o Vercel publicaria qualquer arquivo de lá como função.
const assert = require('node:assert/strict');
const { test, beforeEach, afterEach } = require('node:test');

const handler = require('../api/lead.js');

const ORIGIN = 'https://didax-edu.vercel.app';
const SHEET = 'https://script.google.com/macros/s/x/exec';

let calls;
let realFetch;
let ipSeq = 0;

function validBody(extra = {}) {
  return {
    tipo: 'contato', nome: 'Ana', escola: 'Escola Azul', email: 'ana@escola.com',
    whatsapp: '(11) 90000-0000', mensagem: 'Oi', ...extra,
  };
}

function makeReq(body, headers = {}) {
  ipSeq += 1;
  return {
    method: 'POST',
    headers: { origin: ORIGIN, host: 'didax-edu.vercel.app', 'x-forwarded-for': `10.0.0.${ipSeq}`, ...headers },
    body,
  };
}

function makeRes() {
  return {
    statusCode: 0, body: null, headers: {},
    setHeader(k, v) { this.headers[k] = v; },
    status(code) { this.statusCode = code; return this; },
    json(b) { this.body = b; return this; },
  };
}

// responder() devolve { status, text } ou lança para simular queda.
function stubFetch(responder) {
  globalThis.fetch = async (url, init) => {
    calls.push({ url, init, body: JSON.parse(init.body) });
    const r = await responder(url);
    return { ok: r.status >= 200 && r.status < 300, status: r.status, text: async () => r.text ?? '' };
  };
}

const sheetOK = () => ({ status: 200, text: '{"ok":true}' });

beforeEach(() => {
  calls = [];
  realFetch = globalThis.fetch;
  process.env.LEADS_SHEET_URL = SHEET;
});

afterEach(() => {
  globalThis.fetch = realFetch;
  delete process.env.LEADS_SHEET_URL;
});

test('grava na planilha com os campos do formulário', async () => {
  stubFetch(sheetOK);
  const res = makeRes();
  await handler(makeReq(validBody({ utm_source: 'instagram', cidade_uf: 'Recife / PE' })), res);
  assert.equal(res.statusCode, 200);
  assert.equal(calls.length, 1);
  const { url, body } = calls[0];
  assert.equal(url, SHEET);
  assert.equal(body.nome, 'Ana');
  assert.equal(body.mensagem, 'Oi');
  assert.equal(body.cidade_uf, 'Recife / PE');
  assert.equal(body.utm_source, 'instagram');
  assert.equal(body.tipo, 'contato');
  assert.equal(body.consentimento, undefined, 'não registra consentimento que não foi pedido');
  assert.ok(body.recebido_em);
});

test('sem LEADS_SHEET_URL: 503, sem chamar ninguém', async () => {
  delete process.env.LEADS_SHEET_URL;
  stubFetch(sheetOK);
  const res = makeRes();
  await handler(makeReq(validBody()), res);
  assert.equal(res.statusCode, 503);
  assert.equal(calls.length, 0);
});

test('planilha devolvendo ok:false ou erro HTTP: 502', async () => {
  stubFetch(() => ({ status: 200, text: '{"ok":false}' }));
  const r1 = makeRes();
  await handler(makeReq(validBody()), r1);
  assert.equal(r1.statusCode, 502);

  stubFetch(() => ({ status: 500, text: 'erro' }));
  const r2 = makeRes();
  await handler(makeReq(validBody()), r2);
  assert.equal(r2.statusCode, 502);
});

test('planilha fora do ar ou lenta demais: 502', async () => {
  stubFetch(() => { throw new Error('timeout'); });
  const res = makeRes();
  await handler(makeReq(validBody()), res);
  assert.equal(res.statusCode, 502);
});

test('campos opcionais podem faltar; obrigatórios não', async () => {
  stubFetch(sheetOK);
  const res = makeRes();
  await handler(makeReq(validBody({ mensagem: undefined })), res);
  assert.equal(res.statusCode, 200, 'sem cargo, cidade, alunos e mensagem passa');

  const res2 = makeRes();
  await handler(makeReq(validBody({ escola: '  ' })), res2);
  assert.equal(res2.statusCode, 422);
  assert.deepEqual(res2.body.fields, ['escola']);
});

test('mensagem longa é cortada em 1000 caracteres', async () => {
  stubFetch(sheetOK);
  await handler(makeReq(validBody({ mensagem: 'm'.repeat(1500) })), makeRes());
  assert.equal(calls[0].body.mensagem.length, 1000);
});

test('sem caixa de consentimento: envio sem o campo é aceito', async () => {
  stubFetch(sheetOK);
  const res = makeRes();
  await handler(makeReq(validBody()), res);
  assert.equal(res.statusCode, 200);
  // Cliente antigo (cache) ainda mandando o campo: não quebra e não é gravado.
  await handler(makeReq(validBody({ consentimento: true })), makeRes());
  assert.equal(calls[1].body.consentimento, undefined);
});

test('recusa origem estranha e WhatsApp inválido, sem chamar a planilha', async () => {
  stubFetch(sheetOK);
  const r1 = makeRes();
  await handler(makeReq(validBody(), { origin: 'https://evil.example' }), r1);
  assert.equal(r1.statusCode, 403);
  const r3 = makeRes();
  await handler(makeReq(validBody({ whatsapp: '1234' })), r3);
  assert.equal(r3.statusCode, 422);
  assert.equal(calls.length, 0);
});

test('tipo desconhecido vira contato; honeypot finge sucesso e descarta', async () => {
  stubFetch(sheetOK);
  assert.equal(handler.buildLead(validBody({ tipo: 'admin' })).lead.tipo, 'contato');
  assert.equal(handler.buildLead(validBody({ tipo: 'demo' })).lead.tipo, 'demo');

  const res = makeRes();
  await handler(makeReq(validBody({ site: 'http://spam' })), res);
  assert.equal(res.statusCode, 200);
  assert.equal(calls.length, 0);
});

test('sem origem é recusado; domínio próprio funciona sem configurar nada', async () => {
  stubFetch(sheetOK);
  const semOrigem = makeRes();
  await handler(makeReq(validBody(), { origin: undefined }), semOrigem);
  assert.equal(semOrigem.statusCode, 403);
  const dominio = makeRes();
  await handler(makeReq(validBody(), { origin: 'https://didax.example', host: 'didax.example' }), dominio);
  assert.equal(dominio.statusCode, 200);
});

test('limite por IP: o sexto envio em 10 minutos é recusado', async () => {
  stubFetch(sheetOK);
  const status = [];
  for (let i = 0; i < 6; i += 1) {
    const res = makeRes();
    await handler(makeReq(validBody(), { 'x-forwarded-for': '2.2.2.2' }), res);
    status.push(res.statusCode);
  }
  assert.deepEqual(status, [200, 200, 200, 200, 200, 429]);
});
