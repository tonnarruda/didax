// Para onde vão os leads do formulário.
//
// /api/lead é a função do Vercel (api/lead.js). Ela valida os campos e repassa
// para a planilha cuja URL está na variável de ambiente LEADS_SHEET_URL.
// Sem essa variável, a função responde 503 e o formulário avisa que o envio
// não está ativo: nada é perdido em silêncio.
window.DIDAX_CONFIG = {
  LEADS_ENDPOINT: '/api/lead',
};
