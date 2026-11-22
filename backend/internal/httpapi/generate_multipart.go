package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/magic"
)

// Geração com PDF do livro (FR-45): multipart com o JSON de sempre na parte
// "payload" e o PDF opcional na parte "book_file". Sem PDF, o cliente continua
// mandando JSON puro.

func isMultipart(r *http.Request) bool {
	return strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data")
}

func readGenerateMultipart(w http.ResponseWriter, r *http.Request, req *generateRequest) (*lessonplan.BookFile, string, error) {
	// Teto do corpo: o PDF mais o JSON e a moldura do multipart.
	r.Body = http.MaxBytesReader(w, r.Body, lessonplan.MaxBookFileBytes+maxBodyBytes+(64<<10))
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		return nil, "", lessonplan.Invalid("envio inválido ou maior que 12 MB",
			lessonplan.FieldError{Field: "book_file", Reason: "too_large"})
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()

	payload := r.FormValue("payload")
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(req); err != nil {
		return nil, "", lessonplan.Invalid("payload inválido: " + err.Error())
	}

	f, header, err := r.FormFile("book_file")
	if err == http.ErrMissingFile {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", lessonplan.Invalid("arquivo do livro ilegível",
			lessonplan.FieldError{Field: "book_file", Reason: "unreadable"})
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, lessonplan.MaxBookFileBytes+1))
	if err != nil {
		return nil, "", lessonplan.Invalid("arquivo do livro ilegível",
			lessonplan.FieldError{Field: "book_file", Reason: "unreadable"})
	}
	if len(data) > lessonplan.MaxBookFileBytes {
		return nil, "", lessonplan.Invalid("o PDF do livro passa de 12 MB",
			lessonplan.FieldError{Field: "book_file", Reason: "too_large"})
	}
	// Tipo pelos bytes, não pela extensão: um .pdf que não é PDF é recusado.
	mime, ok := magic.ScanMIME(data, header.Header.Get("Content-Type"))
	if !ok || mime != "application/pdf" || !bytes.HasPrefix(data, []byte("%PDF")) {
		return nil, "", lessonplan.Invalid("o arquivo do livro precisa ser PDF",
			lessonplan.FieldError{Field: "book_file", Reason: "must_be_pdf"})
	}
	return &lessonplan.BookFile{ContentType: "application/pdf", Data: data}, filepath.Base(header.Filename), nil
}
