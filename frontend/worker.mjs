// Entrada do app da escola na Cloudflare. Os arquivos do build são servidos
// direto; o Worker só repassa /v1/* para a API. Assim o navegador fala com um
// domínio só: sem CORS, e o cookie de refresh (SameSite=Lax) segue first-party.
export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (!url.pathname.startsWith('/v1/')) return env.ASSETS.fetch(request);
    const target = new URL(url.pathname + url.search, env.API_ORIGIN);
    // O corpo passa em fluxo: upload de prova e geração com IA não ficam na memória.
    return fetch(new Request(target, request), { redirect: 'manual' });
  },
};
