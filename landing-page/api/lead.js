// POST /api/lead — recebe o formulário de demonstração e repassa para a planilha.
//
// A URL da planilha (Google Apps Script) fica só na variável de ambiente
// LEADS_SHEET_URL do Vercel: não aparece no navegador e não vai para o git.
// Sem ela, responde 503 e o formulário avisa que o envio não está ativo.

const FIELDS = {
  nome: 120,
  cargo: 60,
  escola: 160,
  cidade_uf: 80,
  faixa_alunos: 40,
  email: 160,
  whatsapp: 30,
  pagina: 300,
  utm_source: 80,
  utm_medium: 80,
  utm_campaign: 120,
};
const REQUIRED = ['nome', 'cargo', 'escola', 'cidade_uf', 'faixa_alunos', 'email', 'whatsapp'];
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
// Telefone brasileiro com DDD, com ou sem +55: 10 a 13 dígitos.
const PHONE_DIGITS_RE = /^\d{10,13}$/;

// Origens que podem enviar o formulário. Sem Origin (curl, script) ou com
// outra origem, o lead é recusado: o honeypot só pegava robô que preenche o
// HTML, e qualquer script enchia a planilha (L3). LEADS_ALLOWED_ORIGINS, se
// definida, substitui a lista (separada por vírgula).
const ALLOWED_ORIGINS = (process.env.LEADS_ALLOWED_ORIGINS || 'https://didax-edu.vercel.app')
  .split(',')
  .map((o) => o.trim())
  .filter(Boolean);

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

async function handler(req, res) {
  if (req.method !== 'POST') {
    res.setHeader('Allow', 'POST');
    return res.status(405).json({ error: 'method_not_allowed' });
  }

  const target = process.env.LEADS_SHEET_URL;
  if (!target) return res.status(503).json({ error: 'leads_not_configured' });

  const origin = req.headers.origin || '';
  if (!ALLOWED_ORIGINS.includes(origin)) return res.status(403).json({ error: 'forbidden_origin' });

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

  const lead = {};
  for (const [key, max] of Object.entries(FIELDS)) {
    if (body[key] != null) lead[key] = String(body[key]).trim().slice(0, max);
  }
  const missing = REQUIRED.filter((k) => !lead[k]);
  if (missing.length) return res.status(422).json({ error: 'missing_fields', fields: missing });
  if (!EMAIL_RE.test(lead.email)) return res.status(422).json({ error: 'invalid_email' });
  if (!PHONE_DIGITS_RE.test(lead.whatsapp.replace(/\D/g, ''))) {
    return res.status(422).json({ error: 'invalid_whatsapp' });
  }
  if (body.consentimento !== true) return res.status(422).json({ error: 'consent_required' });

  lead.consentimento = 'sim';
  lead.tipo = 'demo';
  lead.recebido_em = new Date().toISOString();

  try {
    const upstream = await fetch(target, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(lead),
      redirect: 'follow',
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
