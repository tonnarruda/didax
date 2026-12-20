// Package search é o documento indexado de plano, avaliação ou material.
package search

// Doc é um item pesquisável da escola.
type Doc struct {
	ID       string `json:"id"`
	TenantID string `json:"-"`
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Path     string `json:"path"`
}
