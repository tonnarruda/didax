package ai

// keyScanner lê o JSON da ferramenta em pedaços (input_json_delta) e avisa
// cada chave de topo assim que ela aparece. Não valida o JSON: só acompanha
// aspas, escapes e profundidade para saber quando uma string é chave do
// objeto raiz.
type keyScanner struct {
	depth     int
	inString  bool
	escaped   bool
	expectKey bool
	capturing bool
	key       []rune
	onKey     func(string)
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
					if k.onKey != nil {
						k.onKey(string(k.key))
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
		case '}', ']':
			k.depth--
		case ',':
			if k.depth == 1 {
				k.expectKey = true
			}
		}
	}
}
