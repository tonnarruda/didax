package literacy

import "strings"

// longPauseSeconds é a pausa que, no meio da frase, conta como hesitação.
const longPauseSeconds = 0.8

// classifyInsertions separa das adições o que o aluno repetiu e as tentativas
// que ele mesmo corrigiu. Só olha as palavras vizinhas: a janela tem o tamanho
// do trecho a mais, para "o menino, o menino" casar inteiro sem confundir um
// "o" acrescentado com outro "o" distante.
func classifyInsertions(al []AlignedWord) {
	for i := 0; i < len(al); {
		if al[i].Op != OpInsertion {
			i++
			continue
		}
		end := i
		for end < len(al) && al[end].Op == OpInsertion {
			end++
		}
		before := al[max(0, i-(end-i)):i]
		after := al[end:min(len(al), end+(end-i))]
		for k := i; k < end; k++ {
			switch {
			case repeats(al[k].Read, before) || repeats(al[k].Read, after):
				al[k].Op = OpRepetition
			case corrected(al[k].Read, after):
				al[k].Op = OpSelfCorrection
			}
		}
		i = end
	}
}

func repeats(read string, near []AlignedWord) bool {
	for _, n := range near {
		if n.Op == OpCorrect && spokenWord(n.Ref) == spokenWord(read) {
			return true
		}
	}
	return false
}

// corrected diz se a palavra foi uma tentativa da que veio certa logo depois:
// o começo dela ("pes… pescava") ou uma parecida ("pecava, pescava").
func corrected(read string, after []AlignedWord) bool {
	w := foldWord(read)
	for _, n := range after {
		if n.Op != OpCorrect {
			continue
		}
		ref := foldWord(n.Ref)
		if (len([]rune(w)) >= 2 && strings.HasPrefix(ref, w)) || similarity(w, ref) >= 0.6 {
			return true
		}
	}
	return false
}

// midPhrasePause diz se há pausa longa entre duas palavras lidas, sem
// pontuação que a justifique.
func midPhrasePause(a, b AlignedWord) bool {
	// Sem tempo (palavra marcada pelo professor) não há pausa a medir.
	if a.End <= 0 || b.End <= 0 {
		return false
	}
	return a.Read != "" && b.Read != "" && !strings.ContainsAny(a.Ref, ".,;:!?") && b.Start-a.End > longPauseSeconds
}

// MarkHesitations marca as palavras lidas depois de uma pausa longa no meio da
// frase. Só faz sentido no texto: nas listas de palavras a pausa é esperada.
func MarkHesitations(al []AlignedWord) {
	for k := 0; k+1 < len(al); k++ {
		al[k+1].Hesitation = midPhrasePause(al[k], al[k+1])
	}
}
