package ai

import (
	"reflect"
	"strconv"
	"testing"
)

func TestKeyScannerEmitsTopLevelKeysAcrossChunks(t *testing.T) {
	var got []string
	k := keyScanner{onKey: func(s string) { got = append(got, s) }}
	json := `{"title":"Fra\"ções","objectives":["a","b"],"stages":[{"name":"x","skills":["EF"]}],"notes":"{\"k\":1}"}`
	// Pedaços pequenos, cortando chaves e strings no meio, como o stream real.
	for i := 0; i < len(json); i += 3 {
		end := i + 3
		if end > len(json) {
			end = len(json)
		}
		k.feed(json[i:end])
	}
	want := []string{"title", "objectives", "stages", "notes"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("chaves = %v, quer %v (sem as aninhadas name/skills, sem k do texto)", got, want)
	}
}

// Cada objeto fechado direto numa lista de topo conta um item; objetos
// aninhados, chaves dentro de strings e listas de strings não contam.
func TestKeyScannerCountsTopLevelArrayItems(t *testing.T) {
	var got []string
	k := keyScanner{onItem: func(key string, n int) { got = append(got, key+"="+strconv.Itoa(n)) }}
	json := `{"items":[{"prompt":"a {x} }","choices":["A","B"],"meta":{"k":1}},{"prompt":"b"}],"tags":["t"],"stages":[{"n":1}]}`
	for i := 0; i < len(json); i += 2 {
		k.feed(json[i:min(i+2, len(json))])
	}
	want := []string{"items=1", "items=2", "stages=1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("itens = %v, quer %v", got, want)
	}
}
