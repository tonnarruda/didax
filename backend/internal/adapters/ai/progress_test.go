package ai

import (
	"reflect"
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
