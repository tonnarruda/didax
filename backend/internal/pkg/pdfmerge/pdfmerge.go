// Package pdfmerge junta PDFs na ordem dada (pdfcpu, Go puro). É usado para
// montar a prova impressa com a folha de respostas de cada aluno na frente
// (PRD correcao-impressa-sem-ia, RN-P1-02).
package pdfmerge

import (
	"bytes"
	"fmt"
	"io"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func init() {
	// Sem isso o pdfcpu grava um config.yml no diretório do usuário e, se não
	// conseguir, encerra o processo (os.Exit) na primeira chamada.
	model.ConfigPath = "disable"
}

// Merge devolve um PDF com as páginas de cada parte, na ordem.
func Merge(parts [][]byte) (out []byte, err error) {
	if len(parts) == 0 {
		return nil, fmt.Errorf("pdfmerge: nada para juntar")
	}
	defer func() {
		// O pdfcpu entra em pânico com alguns arquivos malformados.
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("pdfmerge: %v", r)
		}
	}()
	rs := make([]io.ReadSeeker, len(parts))
	for i, p := range parts {
		rs[i] = bytes.NewReader(p)
	}
	var buf bytes.Buffer
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed
	if err := api.MergeRaw(rs, &buf, false, conf); err != nil {
		return nil, fmt.Errorf("pdfmerge: %w", err)
	}
	return buf.Bytes(), nil
}
