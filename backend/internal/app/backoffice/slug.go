package backoffice

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
)

// foldAccents troca letras acentuadas do português pela forma sem acento.
func foldAccents(s string) string { return domainid.FoldAccents(s) }

// slugPart reduz texto a [a-z0-9], com sep entre as palavras.
func slugPart(s, sep string) string { return domainid.Slug(s, sep) }

// classKey compara códigos de turma sem diferenciar caixa nem espaços nas pontas.
func classKey(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// ClassID é o ID determinístico da turma importada (IM-05): reimportar o mesmo
// código na mesma escola cai sempre na mesma turma.
func ClassID(tenantID, code string) string {
	sum := sha256.Sum256([]byte(tenantID + "\x00" + classKey(code)))
	return "cls_" + hex.EncodeToString(sum[:])[:16]
}

// legacyImportYear é o ano das turmas importadas antes do ano letivo
// (F1-18): todas de 2026, com o ID sem o ano. Mantido para a reimportação de
// 2026 continuar caindo nas mesmas turmas.
const legacyImportYear = 2026

// ClassIDForYear é o ID da turma importada num ano letivo (F1-18): o mesmo
// código em 2027 é outra turma (a "8A" de 2027 não é a "8A" de 2026, que
// depois da virada está encerrada). Em 2026 vale o ID antigo.
func ClassIDForYear(tenantID, code string, year int) string {
	if year == legacyImportYear {
		return ClassID(tenantID, code)
	}
	sum := sha256.Sum256([]byte(tenantID + "\x00" + classKey(code) + "\x00" + strconv.Itoa(year)))
	return "cls_" + hex.EncodeToString(sum[:])[:16]
}
