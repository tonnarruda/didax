package llm

// keyScanner acha, no JSON parcial que chega em pedaços, as chaves do objeto de
// nível superior, na ordem em que aparecem (FR-69; main: progress.go). Não monta
// o objeto: só acompanha profundidade, string e escape.
type keyScanner struct {
	depth    int
	inString bool
	escaped  bool
	buf      []rune
	pending  string // última string fechada na profundidade 1, esperando ":" para virar chave
	seen     map[string]bool
	emit     func(string)
}

func newKeyScanner(emit func(string)) *keyScanner {
	return &keyScanner{seen: map[string]bool{}, emit: emit}
}

// Write consome o próximo pedaço do JSON.
func (k *keyScanner) Write(chunk string) {
	for _, r := range chunk {
		if k.inString {
			switch {
			case k.escaped:
				k.escaped = false
				k.buf = append(k.buf, r)
			case r == '\\':
				k.escaped = true
			case r == '"':
				k.inString = false
				if k.depth == 1 {
					k.pending = string(k.buf)
				}
			default:
				if k.depth == 1 {
					k.buf = append(k.buf, r)
				}
			}
			continue
		}
		switch r {
		case '"':
			k.inString, k.buf = true, k.buf[:0]
		case '{', '[':
			k.depth++
			k.pending = ""
		case '}', ']':
			k.depth--
			k.pending = ""
		case ':':
			// pending só existe para string fechada na profundidade 1: é chave do topo.
			if k.pending != "" && !k.seen[k.pending] {
				k.seen[k.pending] = true
				if k.emit != nil {
					k.emit(k.pending)
				}
			}
			k.pending = ""
		case ',':
			k.pending = ""
		}
	}
}
