package ai

// keyScanner lê o JSON da ferramenta em pedaços (input_json_delta) e avisa
// cada chave de topo assim que ela aparece. Não valida o JSON: só acompanha
// aspas, escapes e profundidade para saber quando uma string é chave do
// objeto raiz.
//
// Com onItem, também conta os objetos fechados dentro de uma lista de topo
// (ex.: cada questão de "items") e avisa a chave da lista e o total até ali.
type keyScanner struct {
	depth     int
	inString  bool
	escaped   bool
	expectKey bool
	capturing bool
	key       []rune
	onKey     func(string)

	topKey   string         // última chave de topo vista
	topArray bool           // o valor de topKey é uma lista
	items    map[string]int // objetos fechados por lista de topo
	onItem   func(key string, done int)
}

func (k *keyScanner) feed(chunk string) {
	for _, r := range chunk {
		if k.inString {
			switch {
			case k.escaped:
				k.escaped = false
				if k.capturing {
					k.key = append(k.key, r)
				}
			case r == '\\':
				k.escaped = true
			case r == '"':
				k.inString = false
				if k.capturing {
					k.capturing = false
					k.expectKey = false
					k.topKey = string(k.key)
					k.topArray = false
					if k.onKey != nil {
						k.onKey(k.topKey)
					}
				}
			default:
				if k.capturing {
					k.key = append(k.key, r)
				}
			}
			continue
		}
		switch r {
		case '"':
			k.inString = true
			if k.depth == 1 && k.expectKey {
				k.capturing = true
				k.key = k.key[:0]
			}
		case '{':
			k.depth++
			if k.depth == 1 {
				k.expectKey = true
			}
		case '[':
			k.depth++
			if k.depth == 2 {
				k.topArray = true
			}
		case '}':
			k.depth--
			// Profundidade 3 → 2: fechou um objeto direto dentro da lista de topo.
			if k.depth == 2 && k.topArray && k.onItem != nil {
				if k.items == nil {
					k.items = map[string]int{}
				}
				k.items[k.topKey]++
				k.onItem(k.topKey, k.items[k.topKey])
			}
		case ']':
			k.depth--
		case ',':
			if k.depth == 1 {
				k.expectKey = true
			}
		}
	}
}
