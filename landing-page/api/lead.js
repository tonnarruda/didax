// POST /api/lead — recebe o formulário de contato e repassa para a planilha.
//
// A planilha (Google Apps Script, leads-apps-script.gs) grava uma linha por
// lead e avisa o time por e-mail.
//
// A URL da planilha fica só na variável de ambiente LEADS_SHEET_URL do Vercel:
// não aparece no navegador e não vai para o git. Sem ela, responde 503 e o
// formulário avisa que o envio não está ativo.

const FIELDS = {
  nome: 120,
  cargo: 60,
  escola: 160,
  cidade_uf: 80,
  // faixa_alunos: página antiga em cache. A atual pede professores, base do preço.
  faixa_alunos: 40,
  faixa_professores: 40,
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

// Origens que podem enviar o formulário. Sem Origin (curl, script) ou com
// outra origem, o lead é recusado: o honeypot só pegava robô que preenche o
// HTML, e qualquer script enchia a planilha (L3). LEADS_ALLOWED_ORIGINS, se
// definida, substitui a lista (separada por vírgula).
function allowedOrigins() {
  return (process.env.LEADS_ALLOWED_ORIGINS || 'https://didax-edu.vercel.app')
    .split(',')
    .map((o) => o.trim())
    .filter(Boolean);
}

// Limite por IP dentro da instância: 5 envios a cada 10 minutos. Em serverless
// cada instância tem o seu contador; é um freio, não uma garantia.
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
function buildLead(body, now = new Date()) {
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

async function handler(req, res) {
  if (req.method !== 'POST') {
    res.setHeader('Allow', 'POST');
    return res.status(405).json({ error: 'method_not_allowed' });
  }

  const target = process.env.LEADS_SHEET_URL;
  if (!target) return res.status(503).json({ error: 'leads_not_configured' });

  const origin = req.headers.origin || '';
  if (!allowedOrigins().includes(origin)) return res.status(403).json({ error: 'forbidden_origin' });

  const ip = String(req.headers['x-forwarded-for'] || '').split(',')[0].trim() || 'desconhecido';
  if (!allowIP(ip)) return res.status(429).json({ error: 'too_many_requests' });

  let body = req.body;
  if (typeof body === 'string') {
    try {
      body = JSON.parse(body);
    } catch {
      return res.status(400).json({ error: 'invalid_json' });
    }
  }
  if (!body || typeof body !== 'object') return res.status(400).json({ error: 'invalid_body' });

  // Honeypot preenchido: robô. Responde sucesso e descarta.
  if (body.site) return res.status(200).json({ ok: true });

  const built = buildLead(body);
  if (built.error) return res.status(built.status).json(built.error);

  try {
    const upstream = await fetch(target, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(built.lead),
      redirect: 'follow',
      signal: AbortSignal.timeout(SHEET_TIMEOUT_MS),
    });
    const text = await upstream.text();
    if (!upstream.ok || !/"ok"\s*:\s*true/.test(text)) {
      console.error('[lead] planilha recusou', upstream.status, text.slice(0, 200));
      return res.status(502).json({ error: 'upstream_failed' });
    }
    return res.status(200).json({ ok: true });
  } catch (err) {
    console.error('[lead] falha ao chamar a planilha', err && err.message);
    return res.status(502).json({ error: 'upstream_unreachable' });
  }
}

module.exports = handler;
module.exports.allowIP = allowIP;
module.exports.buildLead = buildLead;
