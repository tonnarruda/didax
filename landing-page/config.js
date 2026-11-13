// Para onde vão os leads dos formulários.
//
// Ainda não foi decidido. Enquanto LEADS_ENDPOINT estiver vazio, o formulário
// NÃO finge que enviou: mostra um erro honesto e nada é gravado.
//
// O endpoint recebe POST com JSON:
//   { tipo: "demo" | "lista_espera", ...campos do formulário, pagina, enviado_em, utm_* }
// e deve responder 2xx em caso de sucesso.
//
// Opções que aceitam isso sem backend próprio: Formspree, Google Apps Script
// (gravando numa planilha), webhook do HubSpot/RD Station, ou uma rota nova no
// backend do Didax.
window.DIDAX_CONFIG = {
  LEADS_ENDPOINT: '',
};
