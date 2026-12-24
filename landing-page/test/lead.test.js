// Testes de worker.mjs. Rodar: node --test test/*.test.js
const assert = require('node:assert/strict');
const { test, before, beforeEach, afterEach } = require('node:test');

const ORIGIN = 'https://didax.app-edu.workers.dev';
const SHEET = 'https://script.google.com/macros/s/x/exec';

let calls;
let realFetch;
let ipSeq = 0;
let worker;
let buildLead;
let env;

before(async () => {
  const mod = await import('../worker.mjs');
  worker = mod.default;
  buildLead = mod.buildLead;
});

function validBody(extra = {}) {
  return {
    tipo: 'contato', nome: 'Ana', escola: 'Escola Azul', email: 'ana@escola.com',
    whatsapp: '(11) 90000-0000', mensagem: 'Oi', ...extra,
  };
}

// Envia o corpo ao Worker e devolve { statusCode, body, headers }.
async function send(body, headers = {}, { method = 'POST', raw = false } = {}) {
  ipSeq += 1;
  const res = await worker.fetch(new Request(`${ORIGIN}/api/lead`, {
    method,
    headers: { origin: ORIGIN, 'cf-connecting-ip': `10.0.0.${ipSeq}`, ...headers },
    body: method === 'POST' ? (raw ? body : JSON.stringify(body)) : undefined,
  }), env);
  return { statusCode: res.status, body: await res.json(), headers: res.headers };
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
  env = { LEADS_SHEET_URL: SHEET, ASSETS: { fetch: async () => new Response('asset', { status: 404 }) } };
});

afterEach(() => {
  globalThis.fetch = realFetch;
});

test('grava na planilha com os campos do formulário', async () => {
  stubFetch(sheetOK);
  const res = await send(validBody({ utm_source: 'instagram', cidade_uf: 'Recife / PE' }));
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

test('sem planilha e sem KV: 503, sem chamar ninguém', async () => {
  delete env.LEADS_SHEET_URL;
  stubFetch(sheetOK);
  const res = await send(validBody());
  assert.equal(res.statusCode, 503);
  assert.equal(calls.length, 0);
});

test('planilha devolvendo ok:false ou erro HTTP: 502', async () => {
  stubFetch(() => ({ status: 200, text: '{"ok":false}' }));
  const r1 = await send(validBody());
  assert.equal(r1.statusCode, 502);

  stubFetch(() => ({ status: 500, text: 'erro' }));
  const r2 = await send(validBody());
  assert.equal(r2.statusCode, 502);
});

test('planilha fora do ar ou lenta demais: 502', async () => {
  stubFetch(() => { throw new Error('timeout'); });
  const res = await send(validBody());
  assert.equal(res.statusCode, 502);
});

test('campos opcionais podem faltar; obrigatórios não', async () => {
  stubFetch(sheetOK);
  const res = await send(validBody({ mensagem: undefined }));
  assert.equal(res.statusCode, 200, 'sem cargo, cidade, alunos e mensagem passa');

  const res2 = await send(validBody({ escola: '  ' }));
  assert.equal(res2.statusCode, 422);
  assert.deepEqual(res2.body.fields, ['escola']);
});

test('mensagem longa é cortada em 1000 caracteres', async () => {
  stubFetch(sheetOK);
  await send(validBody({ mensagem: 'm'.repeat(1500) }));
  assert.equal(calls[0].body.mensagem.length, 1000);
});

test('sem caixa de consentimento: envio sem o campo é aceito', async () => {
  stubFetch(sheetOK);
  const res = await send(validBody());
  assert.equal(res.statusCode, 200);
  // Cliente antigo (cache) ainda mandando o campo: não quebra e não é gravado.
  await send(validBody({ consentimento: true }));
  assert.equal(calls[1].body.consentimento, undefined);
});

test('recusa origem estranha e WhatsApp inválido, sem chamar a planilha', async () => {
  stubFetch(sheetOK);
  const r1 = await send(validBody(), { origin: 'https://evil.example' });
  assert.equal(r1.statusCode, 403);
  const r3 = await send(validBody({ whatsapp: '1234' }));
  assert.equal(r3.statusCode, 422);
  assert.equal(calls.length, 0);
});

test('tipo desconhecido vira contato; honeypot finge sucesso e descarta', async () => {
  stubFetch(sheetOK);
  assert.equal(buildLead(validBody({ tipo: 'admin' })).lead.tipo, 'contato');
  assert.equal(buildLead(validBody({ tipo: 'demo' })).lead.tipo, 'demo');

  const res = await send(validBody({ site: 'http://spam' }));
  assert.equal(res.statusCode, 200);
  assert.equal(calls.length, 0);
});

test('sem origem também é recusado', async () => {
  stubFetch(sheetOK);
  assert.equal((await send(validBody(), { origin: '' })).statusCode, 403);
  assert.equal(calls.length, 0);
});

test('X-Forwarded-For forjado não escapa do limite por IP', async () => {
  stubFetch(sheetOK);
  const status = [];
  for (let i = 0; i < 6; i += 1) {
    const res = await send(validBody(), { 'cf-connecting-ip': '2.2.2.2', 'x-forwarded-for': `9.9.9.${i}` });
    status.push(res.statusCode);
  }
  assert.deepEqual(status, [200, 200, 200, 200, 200, 429]);
});

test('GET: 405; JSON quebrado: 400; outro caminho vai para os arquivos', async () => {
  const get = await send(null, {}, { method: 'GET' });
  assert.equal(get.statusCode, 405);
  assert.equal(get.headers.get('allow'), 'POST');
  assert.equal((await send('{', {}, { raw: true })).statusCode, 400);
  assert.equal(await (await worker.fetch(new Request(`${ORIGIN}/nada`), env)).text(), 'asset');
});

function fakeKV(fail = false) {
  const items = [];
  return { items, put: async (key, value) => { if (fail) throw new Error('kv'); items.push({ key, value: JSON.parse(value) }); } };
}

test('sem planilha: grava no KV e responde sucesso', async () => {
  stubFetch(sheetOK);
  delete env.LEADS_SHEET_URL;
  env.LEADS = fakeKV();
  assert.equal((await send(validBody())).statusCode, 200);
  assert.equal(calls.length, 0);
  assert.match(env.LEADS.items[0].key, /^lead:\d{4}-/);
  assert.equal(env.LEADS.items[0].value.nome, 'Ana');
  assert.equal(env.LEADS.items[0].value.planilha, 'sem_planilha');
});

test('planilha fora do ar: o KV segura o lead e marca a falha', async () => {
  stubFetch(() => { throw new Error('timeout'); });
  env.LEADS = fakeKV();
  assert.equal((await send(validBody())).statusCode, 200);
  assert.equal(env.LEADS.items[0].value.planilha, 'falhou');
});

test('KV falhou: vale a planilha; os dois falharam: 502', async () => {
  env.LEADS = fakeKV(true);
  stubFetch(sheetOK);
  assert.equal((await send(validBody())).statusCode, 200);
  stubFetch(() => ({ status: 500, text: 'erro' }));
  assert.equal((await send(validBody())).statusCode, 502);
});

test('inválido e honeypot não vão para o KV', async () => {
  stubFetch(sheetOK);
  env.LEADS = fakeKV();
  await send(validBody({ whatsapp: '1' }));
  await send(validBody({ site: 'x' }));
  assert.equal(env.LEADS.items.length, 0);
});
