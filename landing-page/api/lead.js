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

module.exports = async function handler(req, res) {
  if (req.method !== 'POST') {
    res.setHeader('Allow', 'POST');
    return res.status(405).json({ error: 'method_not_allowed' });
  }

  const target = process.env.LEADS_SHEET_URL;
  if (!target) return res.status(503).json({ error: 'leads_not_configured' });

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
};
