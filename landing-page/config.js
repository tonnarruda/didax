// Para onde vão os leads do formulário.
//
// /api/lead é atendido pelo Worker (worker.mjs). Ela valida os campos e repassa
// para a planilha cuja URL está na variável secreta LEADS_SHEET_URL.
// Sem essa variável, a função responde 503 e o formulário avisa que o envio
// não está ativo: nada é perdido em silêncio.
window.DIDAX_CONFIG = {
  LEADS_ENDPOINT: '/api/lead',
};
