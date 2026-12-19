// Package airoute é a escolha de provedor e modelo de IA por funcionalidade
// (DIDAX-RF-001), configurada no backoffice. Cada gravação é uma versão nova da
// tabela inteira; nada é editado. Sem rota, a tarefa usa o padrão do código
// (cabeçalho do prompt ou AI_MODEL, no provedor padrão). Não há escolha
// automática nem fallback (DIDAX-BACKOFFICE-001 §3.5).
package airoute

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Assignment é o provedor e o modelo de uma tarefa.
type Assignment struct {
	Provider string
	Model    string
}

// Table é uma versão da configuração.
type Table struct {
	Version int
	Routes  map[string]Assignment
	At      time.Time
	By      string
	Note    string
}

// Options é o que pode ser escolhido: tarefas existentes, provedores
// configurados e se um modelo tem preço (sem preço o custo não seria somado).
type Options struct {
	Tasks     map[string]bool
	Providers map[string]bool
	Priced    func(provider, model string) bool
}

const maxNote = 300

// Validate confere a tabela nova contra as opções.
func Validate(routes map[string]Assignment, note string, o Options) error {
	n := strings.TrimSpace(note)
	if n == "" {
		return lessonplan.Invalid("informe o motivo da mudança", lessonplan.FieldError{Field: "note", Reason: "required"})
	}
	if utf8.RuneCountInString(n) > maxNote {
		return lessonplan.Invalid("motivo muito longo (máx. 300 caracteres)", lessonplan.FieldError{Field: "note", Reason: "too_long"})
	}
	for _, task := range SortedTasks(routes) {
		a := routes[task]
		field := "routes." + task
		if !o.Tasks[task] {
			return lessonplan.Invalid("funcionalidade desconhecida: "+task, lessonplan.FieldError{Field: field, Reason: "unknown_task"})
		}
		if !o.Providers[a.Provider] {
			return lessonplan.Invalid("provedor não configurado no servidor: "+a.Provider, lessonplan.FieldError{Field: field + ".provider", Reason: "unknown_provider"})
		}
		if strings.TrimSpace(a.Model) == "" {
			return lessonplan.Invalid("informe o modelo de "+task, lessonplan.FieldError{Field: field + ".model", Reason: "required"})
		}
		if o.Priced != nil && !o.Priced(a.Provider, a.Model) {
			return lessonplan.Invalid("o modelo "+a.Model+" não tem preço cadastrado para "+a.Provider+": cadastre o preço antes, para o custo ser somado",
				lessonplan.FieldError{Field: field + ".model", Reason: "unpriced"})
		}
	}
	return nil
}

// Normalize apara os campos e descarta rotas vazias (vazia = usar o padrão).
func Normalize(routes map[string]Assignment) map[string]Assignment {
	out := make(map[string]Assignment, len(routes))
	for task, a := range routes {
		task = strings.TrimSpace(task)
		a = Assignment{Provider: strings.TrimSpace(a.Provider), Model: strings.TrimSpace(a.Model)}
		if task == "" || (a.Provider == "" && a.Model == "") {
			continue
		}
		out[task] = a
	}
	return out
}

// Same indica se duas tabelas têm as mesmas rotas.
func Same(a, b map[string]Assignment) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// SortedTasks lista as tarefas em ordem estável.
func SortedTasks(routes map[string]Assignment) []string {
	out := make([]string, 0, len(routes))
	for k := range routes {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Diff descreve as mudanças, para a auditoria.
func Diff(before, after map[string]Assignment) string {
	var parts []string
	seen := map[string]bool{}
	for _, t := range SortedTasks(after) {
		seen[t] = true
		b, ok := before[t]
		a := after[t]
		switch {
		case !ok:
			parts = append(parts, t+": padrão → "+a.Provider+"/"+a.Model)
		case b != a:
			parts = append(parts, t+": "+b.Provider+"/"+b.Model+" → "+a.Provider+"/"+a.Model)
		}
	}
	for _, t := range SortedTasks(before) {
		if !seen[t] {
			parts = append(parts, t+": "+before[t].Provider+"/"+before[t].Model+" → padrão")
		}
	}
	return strings.Join(parts, "; ")
}
