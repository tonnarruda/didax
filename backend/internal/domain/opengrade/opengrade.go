// Package opengrade é a correção de discursiva online por questão, para a
// turma inteira (PRD correcao-discursiva-por-questao, P3): agrupamento de
// respostas iguais, a chave do cache de resultado por escola e a divisão em
// partes e blocos de cobrança. Não chama a IA nem o banco.
package opengrade

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// BlockSize é quantas respostas novas enviadas à IA cabem num bloco de
// cobrança (RN-P3-27): 1 a 10 respostas = 1 bloco.
const BlockSize = 10

// MaxPerPart é o máximo de respostas distintas numa chamada (RN-P3-04).
const MaxPerPart = 40

// stripAccents tira os acentos depois de decompor (NFD): "inclinação" vira
// "inclinacao". Um transformador novo por chamada: o Chain guarda estado e
// não pode ser dividido entre goroutines.
func stripAccents() transform.Transformer {
	return transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
}

// Normalize é a forma da resposta usada para agrupar e para a chave do cache
// (RN-P3-08): sem espaços nas pontas, espaços repetidos viram um, minúsculas,
// sem acento e sem pontuação no fim. Conservadora de propósito: pontuação no
// meio fica, porque pode mudar o sentido ("2,5" e "25").
func Normalize(text string) string {
	s := strings.Join(strings.Fields(text), " ")
	s = strings.ToLower(s)
	if out, _, err := transform.String(stripAccents(), s); err == nil {
		s = out
	}
	s = strings.TrimRightFunc(s, func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSpace(r) })
	return s
}

// Question é o bloco da questão que a IA recebe e que entra na chave do
// cache: enunciado, gabarito e nota máxima.
type Question struct {
	Prompt string
	Answer string
	Points float64
}

// fingerprint é o bloco da questão normalizado. Mudar o enunciado, o gabarito
// ou a nota máxima muda a chave (RN-P3-11).
func (q Question) fingerprint() string {
	return Normalize(q.Prompt) + "\x1f" + Normalize(q.Answer) + "\x1f" + strconv.FormatFloat(q.Points, 'f', 2, 64)
}

// CacheKey é a chave do cache de resultado: hash de escola + bloco da questão +
// resposta normalizada (RN-P3-11). O texto da resposta nunca é gravado, só o
// hash (RN-P3-12).
func CacheKey(tenantID string, q Question, normalized string) string {
	h := sha256.Sum256([]byte(tenantID + "\x1e" + q.fingerprint() + "\x1e" + normalized))
	return hex.EncodeToString(h[:])
}

// GroupKey identifica o grupo de respostas iguais na tela e na fila, sem
// carregar o texto. Não serve de chave de cache (não tem escola nem questão).
func GroupKey(normalized string) string {
	h := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(h[:8])
}

// Parts divide n respostas distintas em partes de até MaxPerPart, do mesmo
// tamanho (RN-P3-04): 41 viram 21 e 20. Zero devolve nil.
func Parts(n int) []int {
	if n <= 0 {
		return nil
	}
	k := (n + MaxPerPart - 1) / MaxPerPart
	out := make([]int, k)
	for i := range out {
		out[i] = n / k
		if i < n%k {
			out[i]++
		}
	}
	return out
}

// Blocks é quantos blocos de cobrança as partes custam: cada parte paga os
// seus blocos, para que a falha de uma parte devolva exatamente o que ela
// custou (RN-P3-28).
func Blocks(parts []int) int {
	total := 0
	for _, p := range parts {
		total += BlocksOf(p)
	}
	return total
}

// BlocksOf é quantos blocos n respostas custam (0 para nenhuma).
func BlocksOf(n int) int {
	if n <= 0 {
		return 0
	}
	return (n + BlockSize - 1) / BlockSize
}

// Source é de onde veio a nota guardada no cache.
type Source string

const (
	SourceAI      Source = "ai"
	SourceTeacher Source = "teacher"
)

// Entry é uma nota guardada no cache de resultado da escola. Não tem o texto
// da resposta (RN-P3-12).
type Entry struct {
	Key          string
	TenantID     string
	AssessmentID string
	ItemIndex    int
	Points       float64
	Comment      string
	Source       Source
	// TeacherID é quem deu a nota, quando a origem é o professor: a tela
	// diz "corrigida antes por você" só para ele.
	TeacherID     string
	PromptVersion string
	Model         string
	UpdatedAt     time.Time
}

// ValidFor diz se a nota guardada ainda vale (RN-P3-14): a do professor vale
// até a questão mudar (a chave já muda); a da IA só com o mesmo prompt e o
// mesmo modelo.
func (e Entry) ValidFor(promptVersion, model string) bool {
	if e.Source == SourceTeacher {
		return true
	}
	return e.Source == SourceAI && e.PromptVersion == promptVersion && e.Model == model
}

// Prefer diz se a nota nova deve substituir a guardada: a do professor
// sempre; a da IA nunca passa por cima da do professor (RN-P3-13).
func Prefer(stored, incoming Entry) bool {
	return !(stored.Source == SourceTeacher && incoming.Source == SourceAI)
}

// RoundPoints arredonda a nota da IA para uma casa decimal e confere a faixa
// 0..max (RN-P3-05). ok é falso fora da faixa: a nota não é aceita.
func RoundPoints(points, max float64) (float64, bool) {
	if math.IsNaN(points) || points < 0 || points > max+1e-9 {
		return 0, false
	}
	return math.Min(max, math.Round(points*10)/10), true
}
