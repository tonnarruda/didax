package backoffice

import (
	"crypto/sha256"
	"encoding/hex"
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
