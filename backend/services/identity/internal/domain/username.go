package domain

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Regras do nome de usuário (FR-29). Reproduzem as do sistema anterior
// (main d0d46d2, internal/domain/identity/username.go) para os usuários saírem
// iguais aos de antes.

var accentFold = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n", "º", "", "ª", "",
)

// FoldAccents troca letras acentuadas do português pela forma sem acento.
// Espera texto já em minúsculas.
func FoldAccents(s string) string { return accentFold.Replace(s) }

// Slug reduz texto a [a-z0-9], com sep entre as palavras e sem acentos.
func Slug(s, sep string) string {
	s = FoldAccents(strings.ToLower(strings.TrimSpace(s)))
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

// Partículas que não contam como sobrenome ("Maria da Silva" → maria.silva).
var nameParticles = map[string]bool{
	"de": true, "da": true, "do": true, "das": true, "dos": true, "e": true,
	"di": true, "del": true, "van": true, "von": true,
}

// Títulos abreviados que abrem o nome no cadastro ("Prof. Ana Silva").
var nameTitles = map[string]bool{
	"prof": true, "profa": true, "coord": true, "dr": true, "dra": true,
	"sr": true, "sra": true, "me": true, "ma": true,
}

// Limites do nome de usuário.
const (
	MinUsernameLength = 3
	MaxUsernameLength = 64
	maxUsernameBase   = 60   // deixa espaço para o sufixo numérico
	maxUsernameTries  = 1000 // limita a busca por um sufixo livre
)

var validUsername = regexp.MustCompile(`^[a-z0-9]+(\.[a-z0-9]+)*$`)

// UsernameFromName monta o usuário padrão "nome.sobrenome": primeiro nome e
// último sobrenome, sem acento, partícula nem título abreviado.
// Ex.: "Ana Beatriz Souza Lima" → "ana.lima"; "Célia" → "celia".
// Nome curto demais ("Li") é devolvido como está: UsernameCandidate completa
// com sufixo. Devolve vazio quando o nome não tem letra nem número.
func UsernameFromName(name string) string {
	var words []string
	for i, raw := range strings.Fields(name) {
		w := Slug(raw, "")
		if w == "" {
			continue
		}
		if i == 0 && strings.HasSuffix(raw, ".") && nameTitles[w] {
			continue
		}
		words = append(words, w)
	}
	for len(words) > 1 && nameParticles[words[len(words)-1]] {
		words = words[:len(words)-1]
	}
	if len(words) == 0 {
		return ""
	}
	first, last := words[0], words[len(words)-1]
	base := first
	if len(words) > 1 {
		base = first + "." + last
	}
	if len(base) > maxUsernameBase {
		base = strings.TrimRight(base[:maxUsernameBase], ".")
	}
	return base
}

// UsernameCandidate é o i-ésimo candidato (1 = a base, sem sufixo). Base com
// menos de 3 caracteres sempre leva sufixo de dois dígitos: "li" → "li01".
func UsernameCandidate(base string, i int) string {
	if i < 1 {
		i = 1
	}
	if len(base) < MinUsernameLength {
		return fmt.Sprintf("%s%02d", base, i)
	}
	if i == 1 {
		return base
	}
	return base + strconv.Itoa(i)
}

// PickUsername devolve o primeiro usuário livre a partir do nome: "ana.silva",
// "ana.silva2", "ana.silva3"… O usuário é único no sistema todo (o login não
// informa a escola), então homônimos de escolas diferentes também ganham sufixo.
// taken diz se o candidato já está em uso.
func PickUsername(name string, taken func(candidate string) (bool, error)) (string, error) {
	base := UsernameFromName(name)
	if base == "" {
		return "", errs.NewInvalid("name", "no_username")
	}
	for i := 1; i <= maxUsernameTries; i++ {
		c := UsernameCandidate(base, i)
		used, err := taken(c)
		if err != nil {
			return "", err
		}
		if !used {
			return c, nil
		}
	}
	return "", errs.NewConflict("não há nome de usuário livre para este nome")
}

// ValidUsername diz se s tem o formato de nome de usuário (FR-29). Usado para
// recusar lixo antes de consultar o banco no login.
func ValidUsername(s string) bool {
	return len(s) >= MinUsernameLength && len(s) <= MaxUsernameLength && validUsername.MatchString(s)
}
