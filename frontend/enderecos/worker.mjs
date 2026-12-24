// Endereço de uma escola (colegio-azul-didax): só repassa para o Worker
// didax-app. Atualizar o app não exige publicar isto de novo.
export default {
  fetch: (request, env) => env.APP.fetch(request),
}
