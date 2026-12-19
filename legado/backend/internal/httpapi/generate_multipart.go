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

// generateFiles são os arquivos do multipart: o PDF do livro (FR-45, plano
// anual) e o material de referência do plano de aula (P2.3).
type generateFiles struct {
	Book, Ref         *lessonplan.BookFile
	BookName, RefName string
}

func readGenerateMultipart(w http.ResponseWriter, r *http.Request, req *generateRequest) (generateFiles, error) {
	var out generateFiles
	// Teto do corpo: os dois arquivos mais o JSON e a moldura do multipart.
	r.Body = http.MaxBytesReader(w, r.Body, 2*lessonplan.MaxBookFileBytes+maxBodyBytes+(64<<10))
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		return out, lessonplan.Invalid("envio inválido ou maior que 12 MB",
			lessonplan.FieldError{Field: "book_file", Reason: "too_large"})
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()

	payload := r.FormValue("payload")
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(req); err != nil {
		return out, lessonplan.Invalid("payload inválido: " + err.Error())
	}

	var err error
	if out.Book, out.BookName, err = readPart(r, "book_file", "o PDF do livro", map[string]bool{"application/pdf": true}); err != nil {
		return out, err
	}
	refTypes := map[string]bool{"application/pdf": true, "image/png": true, "image/jpeg": true, "image/webp": true}
	if out.Ref, out.RefName, err = readPart(r, "reference_file", "o material de referência", refTypes); err != nil {
		return out, err
	}
	return out, nil
}

// readPart lê um arquivo opcional do multipart e confere o tipo pelos bytes,
// não pela extensão: um .pdf que não é PDF é recusado.
func readPart(r *http.Request, field, what string, allowed map[string]bool) (*lessonplan.BookFile, string, error) {
	f, header, err := r.FormFile(field)
	if err == http.ErrMissingFile {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", lessonplan.Invalid(what+" está ilegível",
			lessonplan.FieldError{Field: field, Reason: "unreadable"})
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, lessonplan.MaxBookFileBytes+1))
	if err != nil {
		return nil, "", lessonplan.Invalid(what+" está ilegível",
			lessonplan.FieldError{Field: field, Reason: "unreadable"})
	}
	if len(data) > lessonplan.MaxBookFileBytes {
		return nil, "", lessonplan.Invalid(what+" passa de 12 MB",
			lessonplan.FieldError{Field: field, Reason: "too_large"})
	}
	mime, ok := magic.ScanMIME(data, header.Header.Get("Content-Type"))
	if !ok || !allowed[mime] || (mime == "application/pdf" && !bytes.HasPrefix(data, []byte("%PDF"))) {
		reason, msg := "must_be_pdf", what+" precisa ser PDF"
		if len(allowed) > 1 {
			reason, msg = "unsupported_type", what+" precisa ser PDF, PNG, JPEG ou WEBP"
		}
		return nil, "", lessonplan.Invalid(msg, lessonplan.FieldError{Field: field, Reason: reason})
	}
	return &lessonplan.BookFile{ContentType: mime, Data: data}, filepath.Base(header.Filename), nil
}
