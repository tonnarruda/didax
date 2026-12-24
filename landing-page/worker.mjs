// Entrada da landing na Cloudflare. Os arquivos estáticos são servidos antes
// de chegar aqui; o Worker cuida de POST /api/lead, que grava o lead no KV
// da Cloudflare (binding LEADS) e manda uma cópia para a planilha.
//
// A planilha (Google Apps Script, leads-apps-script.gs) grava uma linha por
// lead e avisa o time por e-mail. A URL dela fica só no segredo
// LEADS_SHEET_URL: não aparece no navegador e não vai para o git. Sem ela,
// o lead fica só no KV e ninguém é avisado por e-mail.

const FIELDS = {
  nome: 120,
  cargo: 60,
  escola: 160,
  cidade_uf: 80,
  faixa_alunos: 40,
  email: 160,
  whatsapp: 30,
  mensagem: 1000,
  pagina: 300,
  utm_source: 80,
  utm_medium: 80,
  utm_campaign: 120,
};
const REQUIRED = ['nome', 'escola', 'email', 'whatsapp'];
const KINDS = ['contato', 'demo'];
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
// Telefone brasileiro com DDD, com ou sem +55: 10 a 13 dígitos.
const PHONE_DIGITS_RE = /^\d{10,13}$/;
// O Apps Script costuma responder em 1 a 3 s; acima disso, desiste em vez de
// deixar o visitante esperando até o limite da função.
const SHEET_TIMEOUT_MS = 10000;

// Limite por IP dentro do isolate: 5 envios a cada 10 minutos. Cada
// isolate tem o seu contador; é um freio, não uma garantia.
const RATE_MAX = 5;
const RATE_WINDOW_MS = 10 * 60 * 1000;
const hits = new Map();

function allowIP(ip, now = Date.now()) {
  const recent = (hits.get(ip) || []).filter((t) => now - t < RATE_WINDOW_MS);
  if (recent.length >= RATE_MAX) {
    hits.set(ip, recent);
    return false;
  }
  recent.push(now);
  hits.set(ip, recent);
  return true;
}

// Valida e normaliza o corpo. Devolve { lead } ou { status, error }.
export function buildLead(body, now = new Date()) {
  const lead = {};
  for (const [key, max] of Object.entries(FIELDS)) {
    if (body[key] != null) lead[key] = String(body[key]).trim().slice(0, max);
  }
  const missing = REQUIRED.filter((k) => !lead[k]);
  if (missing.length) return { status: 422, error: { error: 'missing_fields', fields: missing } };
  if (!EMAIL_RE.test(lead.email)) return { status: 422, error: { error: 'invalid_email' } };
  if (!PHONE_DIGITS_RE.test(lead.whatsapp.replace(/\D/g, ''))) {
    return { status: 422, error: { error: 'invalid_whatsapp' } };
  }
  // Sem caixa de consentimento no formulário: a base legal é o pedido de
  // contato do titular (LGPD art. 7º, V), informada na política.

  lead.tipo = KINDS.includes(body.tipo) ? body.tipo : 'contato';
  lead.recebido_em = now.toISOString();
  return { lead };
}

function json(body, status = 200, headers = {}) {
  return Response.json(body, { status, headers: { 'X-Content-Type-Options': 'nosniff', ...headers } });
}

async function handleLead(request, env) {
  if (request.method !== 'POST') return json({ error: 'method_not_allowed' }, 405, { Allow: 'POST' });

  const target = env.LEADS_SHEET_URL;
  if (!target && !env.LEADS) return json({ error: 'leads_not_configured' }, 503);

  // Só a própria landing envia. Sem Origin (curl, script) ou com outra origem,
  // o lead é recusado: o honeypot só pega robô que preenche o HTML, e qualquer
  // script encheria a planilha (L3).
  if (request.headers.get('origin') !== new URL(request.url).origin) {
    return json({ error: 'forbidden_origin' }, 403);
  }

  // CF-Connecting-IP é escrito pela Cloudflare; X-Forwarded-For o visitante forja.
  if (!allowIP(request.headers.get('cf-connecting-ip') || 'desconhecido')) {
    return json({ error: 'too_many_requests' }, 429);
  }

  let body;
  try {
    body = await request.json();
  } catch {
    return json({ error: 'invalid_json' }, 400);
  }
  if (!body || typeof body !== 'object') return json({ error: 'invalid_body' }, 400);

  // Honeypot preenchido: robô. Responde sucesso e descarta.
  if (body.site) return json({ ok: true });

  const built = buildLead(body);
  if (built.error) return json(built.error, built.status);

  const sheet = target ? await sendToSheet(target, built.lead) : 'sem_planilha';
  const saved = await saveLead(env.LEADS, built.lead, sheet);
  // Basta um dos dois ter recebido: o lead não se perdeu.
  if (!saved && sheet !== 'ok') return json({ error: 'upstream_failed' }, 502);
  return json({ ok: true });
}

// Devolve 'ok' ou 'falhou'.
async function sendToSheet(target, lead) {
  try {
    const upstream = await fetch(target, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(lead),
      redirect: 'follow',
      signal: AbortSignal.timeout(SHEET_TIMEOUT_MS),
    });
    const text = await upstream.text();
    if (upstream.ok && /"ok"\s*:\s*true/.test(text)) return 'ok';
    console.error('[lead] planilha recusou', upstream.status, text.slice(0, 200));
  } catch (err) {
    console.error('[lead] falha ao chamar a planilha', err && err.message);
  }
  return 'falhou';
}

// Grava no KV da Cloudflare, com a situação da planilha junto. A chave começa
// pela data, então a listagem já sai em ordem.
async function saveLead(kv, lead, planilha) {
  if (!kv) return false;
  try {
    await kv.put(`lead:${lead.recebido_em}:${crypto.randomUUID()}`, JSON.stringify({ ...lead, planilha }));
    return true;
  } catch (err) {
    console.error('[lead] falha ao gravar no KV', err && err.message);
    return false;
  }
}

export default {
  async fetch(request, env) {
    if (new URL(request.url).pathname === '/api/lead') return handleLead(request, env);
    return env.ASSETS.fetch(request);
  },
};
