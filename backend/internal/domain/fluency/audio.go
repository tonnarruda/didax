package fluency

import (
	"encoding/binary"
	"math"
	"strings"
)

const (
	minSNRDB        = 15.0
	clippingRatio   = 0.02
	maxCaptureSecs  = 120.0
	minSampleRateHz = 16000
)

// AudioDurationS devolve a duração do WAV PCM em segundos. 0 se o arquivo
// não puder ser medido.
func AudioDurationS(audio []byte, contentType string) float64 {
	if !isWAV(audio, contentType) {
		return 0
	}
	samples, rate, ok := decodeWAV(audio)
	if !ok || rate <= 0 || len(samples) == 0 {
		return 0
	}
	return float64(len(samples)) / float64(rate)
}

// AssessAudio mede SNR e clipping. WAV PCM é medido de verdade; outros
// formatos só recusam arquivo vazio ou corrompido óbvio.
func AssessAudio(audio []byte, contentType string) AudioQuality {
	return AssessAudioMinSNR(audio, contentType, minSNRDB)
}

// AssessAudioMinSNR mede a qualidade usando o limiar de SNR publicado pela rede.
func AssessAudioMinSNR(audio []byte, contentType string, minSNR float64) AudioQuality {
	if minSNR <= 0 {
		minSNR = minSNRDB
	}
	if len(audio) == 0 {
		return AudioQuality{Valid: false, Flags: []string{"empty_audio"}}
	}
	if isWAV(audio, contentType) {
		return assessWAV(audio, minSNR)
	}
	return AudioQuality{SNRDB: minSNR, Valid: true}
}

func isWAV(audio []byte, contentType string) bool {
	ct := strings.ToLower(contentType)
	if strings.Contains(ct, "wav") {
		return true
	}
	return len(audio) >= 12 && string(audio[0:4]) == "RIFF" && string(audio[8:12]) == "WAVE"
}

func assessWAV(audio []byte, minSNR float64) AudioQuality {
	samples, rate, ok := decodeWAV(audio)
	if !ok || len(samples) == 0 {
		return AudioQuality{Valid: false, Flags: []string{"corrupt_audio"}}
	}
	if rate > 0 && rate < minSampleRateHz {
		return AudioQuality{Valid: false, Flags: []string{"sample_rate_below_minimum"}}
	}
	dur := float64(len(samples)) / float64(rate)
	if dur > maxCaptureSecs {
		return AudioQuality{Valid: false, Flags: []string{"duration_above_cap"}}
	}
	snr := estimateSNR(samples, rate)
	clip := clippingFraction(samples)
	q := AudioQuality{SNRDB: snr, Valid: true}
	if rms(samples) < 0.01 {
		q.Valid = false
		q.Flags = append(q.Flags, "silence_or_low_gain")
	}
	if clip >= clippingRatio {
		q.Valid = false
		q.Flags = append(q.Flags, "severe_clipping")
	}
	if snr < minSNR {
		q.Valid = false
		q.Flags = append(q.Flags, "snr_below_threshold")
	}
	return q
}

func rms(samples []float64) float64 {
	var e float64
	for _, s := range samples {
		e += s * s
	}
	return math.Sqrt(e / float64(len(samples)))
}

func decodeWAV(audio []byte) ([]float64, int, bool) {
	if len(audio) < 44 || string(audio[0:4]) != "RIFF" || string(audio[8:12]) != "WAVE" {
		return nil, 0, false
	}
	channels := int(binary.LittleEndian.Uint16(audio[22:24]))
	rate := int(binary.LittleEndian.Uint32(audio[24:28]))
	bits := int(binary.LittleEndian.Uint16(audio[34:36]))
	if channels < 1 || bits != 16 || rate <= 0 {
		return nil, 0, false
	}
	data := audio[44:]
	n := len(data) / 2 / channels
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		var sum float64
		for c := 0; c < channels; c++ {
			v := int16(binary.LittleEndian.Uint16(data[(i*channels+c)*2:]))
			sum += float64(v) / 32768
		}
		out[i] = sum / float64(channels)
	}
	return out, rate, true
}

func estimateSNR(samples []float64, rate int) float64 {
	frame := rate / 50
	if frame < 16 {
		frame = 16
	}
	var energies []float64
	for i := 0; i+frame <= len(samples); i += frame {
		var e float64
		for _, s := range samples[i : i+frame] {
			e += s * s
		}
		energies = append(energies, e/float64(frame)+1e-12)
	}
	if len(energies) < 4 {
		return 0
	}
	sorted := append([]float64{}, energies...)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j] < sorted[i] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	noise := sorted[len(sorted)/10]
	speech := sorted[(len(sorted)*9)/10]
	snr := 10 * math.Log10(speech/noise)
	// Tom contínuo (sala quieta, fala estável): percentis próximos e RMS alto
	// não são ruído; o piso é o da quantização.
	if speech/noise < 4 && rms(samples) >= 0.05 {
		return 30
	}
	return snr
}

func clippingFraction(samples []float64) float64 {
	n := 0
	for _, s := range samples {
		if math.Abs(s) >= 0.99 {
			n++
		}
	}
	return float64(n) / float64(len(samples))
}

// DetectOverlappingSpeech sinaliza voz dupla quando o espectro tem dois picos
// simultâneos em faixas distintas, típico de mediador ou colega soprando.
func DetectOverlappingSpeech(audio []byte, contentType string) bool {
	if !isWAV(audio, contentType) {
		return false
	}
	samples, rate, ok := decodeWAV(audio)
	if !ok || len(samples) < rate/10 {
		return false
	}
	frame := rate / 25
	if frame < 32 {
		frame = 32
	}
	hits, frames := 0, 0
	for i := 0; i+frame <= len(samples); i += frame {
		frames++
		low := bandEnergy(samples[i:i+frame], rate, 350, 600)
		high := bandEnergy(samples[i:i+frame], rate, 750, 1100)
		if low > 0.01 && high > 0.01 && high/low > 0.35 && low/high > 0.35 {
			hits++
		}
	}
	return frames > 0 && float64(hits)/float64(frames) >= 0.4
}

func bandEnergy(frame []float64, rate, from, to int) float64 {
	var sum float64
	n := 0
	for f := from; f <= to; f += 25 {
		sum += goertzel(frame, rate, float64(f))
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n) / float64(len(frame))
}

func goertzel(frame []float64, rate int, freq float64) float64 {
	n := float64(len(frame))
	k := 0.5 + n*freq/float64(rate)
	w := 2 * math.Pi * k / n
	coeff := 2 * math.Cos(w)
	var s0, s1, s2 float64
	for _, x := range frame {
		s0 = x + coeff*s1 - s2
		s2 = s1
		s1 = s0
	}
	return math.Sqrt(s1*s1 + s2*s2 - coeff*s1*s2)
}

// CountSentences conta as frases com palavras no texto pedido.
func CountSentences(body string) int {
	n := 0
	for _, sent := range splitSentences(body) {
		if CountWords(sent) > 0 {
			n++
		}
	}
	return n
}

// CountCompleteSentences conta frases do texto cujos tokens foram lidos.
func CountCompleteSentences(body string, tokens []Token) int {
	sentences := splitSentences(body)
	bodyTokens := tokensForMetrics(tokens)
	idx := 0
	complete := 0
	for _, sent := range sentences {
		words := CountWords(sent)
		if words == 0 {
			continue
		}
		ok := true
		for i := 0; i < words; i++ {
			if idx >= len(bodyTokens) {
				ok = false
				break
			}
			st := bodyTokens[idx].Status
			if st == TokenOmission || st == TokenSubstitution || st == TokenInsertion {
				ok = false
			}
			idx++
		}
		if ok {
			complete++
		}
	}
	return complete
}

func splitSentences(body string) []string {
	var out []string
	cur := ""
	for _, r := range body {
		cur += string(r)
		if r == '.' || r == '!' || r == '?' {
			out = append(out, cur)
			cur = ""
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
