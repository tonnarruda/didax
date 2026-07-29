// Package api embute a especificação OpenAPI para que ela seja servida pelo
// próprio binário.
//
// Embutir em vez de ler do disco garante que a especificação publicada é a que
// foi compilada: não há como o contrato divergir do binário em produção porque
// alguém esqueceu de copiar um arquivo.
package api

import _ "embed"

// Spec é o conteúdo de openapi.yaml.
//
//go:embed openapi.yaml
var Spec []byte

// SpecContentType é o tipo MIME a devolver na resposta.
const SpecContentType = "application/yaml; charset=utf-8"
