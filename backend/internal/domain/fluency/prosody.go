package fluency

import "math"

// EstimateProsody extrai um nível acústico 1–4 a partir do WAV da leitura.
// Silêncio e pausas longas ficam em 1–2; fala contínua sobe o nível.
func EstimateProsody(audio []byte, contentType string) Prosody {
	if !isWAV(audio, contentType) {
		return Prosody{SuggestedLevel: 2, Confidence: 0.3}
	}
	samples, rate, ok := decodeWAV(audio)
	if !ok || len(samples) == 0 || rate <= 0 {
		return Prosody{SuggestedLevel: 2, Confidence: 0.3}
	}
	if rms(samples) < 0.01 {
		return Prosody{SuggestedLevel: 1, Confidence: 0.8}
	}
	pause := pauseRatio(samples, rate)
	cv := pitchCV(samples, rate)
	level := 3
	switch {
	case pause >= 0.70:
		level = 1
	case pause >= 0.45:
		level = 2
	case pause < 0.20 && cv >= 0.05:
		level = 4
	}
	return Prosody{SuggestedLevel: level, Confidence: 0.7}
}

func pauseRatio(samples []float64, rate int) float64 {
	frame := rate / 50
	if frame < 16 {
		frame = 16
	}
	var silent, total int
	for i := 0; i+frame <= len(samples); i += frame {
		total++
		if rms(samples[i:i+frame]) < 0.02 {
			silent++
		}
	}
	if total == 0 {
		return 1
	}
	return float64(silent) / float64(total)
}

func pitchCV(samples []float64, rate int) float64 {
	frame := rate / 20
	if frame < 64 {
		frame = 64
	}
	var pitches []float64
	minLag, maxLag := rate/400, rate/80
	if minLag < 2 {
		minLag = 2
	}
	for i := 0; i+frame <= len(samples); i += frame {
		chunk := samples[i : i+frame]
		if rms(chunk) < 0.02 {
			continue
		}
		bestLag, best := 0, 0.0
		for lag := minLag; lag <= maxLag && lag < len(chunk); lag++ {
			var corr float64
			for j := 0; j+lag < len(chunk); j++ {
				corr += chunk[j] * chunk[j+lag]
			}
			if corr > best {
				best, bestLag = corr, lag
			}
		}
		if bestLag > 0 {
			pitches = append(pitches, float64(rate)/float64(bestLag))
		}
	}
	if len(pitches) < 2 {
		return 0
	}
	var sum float64
	for _, p := range pitches {
		sum += p
	}
	mean := sum / float64(len(pitches))
	if mean == 0 {
		return 0
	}
	var variance float64
	for _, p := range pitches {
		d := p - mean
		variance += d * d
	}
	return math.Sqrt(variance/float64(len(pitches))) / mean
}
