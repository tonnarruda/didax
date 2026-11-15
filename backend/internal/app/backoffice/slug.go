package backoffice

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

var accentFold = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n", "º", "", "ª", "",
)

// foldAccents troca letras acentuadas do português pela forma sem acento.
// Espera texto já em minúsculas.
func foldAccents(s string) string {
	return accentFold.Replace(s)
}

// slugPart reduz texto a [a-z0-9], com sep entre as palavras.
func slugPart(s, sep string) string {
	s = foldAccents(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	pendingSep := false
	for _, r := range s {
		isAlnum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if !isAlnum {
			pendingSep = b.Len() > 0
			continue
		}
		if pendingSep && sep != "" {
			b.WriteString(sep)
		}
		pendingSep = false
		b.WriteRune(r)
	}
	return b.String()
}

// GenerateUsername monta o usuário do aluno sem e-mail: "<nome>.<turma>" (IM-06).
// Ex.: "Ana Beatriz Souza", "5A" → "ana.beatriz.souza.5a".
func GenerateUsername(name, classCode string) string {
	code := slugPart(classCode, "")
	base := slugPart(name, ".")
	limit := 64 - len(code) - 1
	if len(base) > limit {
		base = strings.TrimRight(base[:limit], ".")
	}
	if code == "" {
		return base
	}
	return base + "." + code
}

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
