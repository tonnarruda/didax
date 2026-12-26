package fluency

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestAssessWAVAcceptsClearSpeech(t *testing.T) {
	audio := sineWAV(16000, 16000, 0.4)
	q := AssessAudio(audio, "audio/wav")
	if !q.Valid || q.SNRDB < 15 {
		t.Fatalf("áudio limpo deve passar: %+v", q)
	}
}

func TestAssessWAVRejectsLowSNR(t *testing.T) {
	audio := noisyWAV(16000, 16000)
	q := AssessAudio(audio, "audio/wav")
	if q.Valid || q.SNRDB >= 15 {
		t.Fatalf("SNR baixo deve invalidar: %+v", q)
	}
}

func TestAssessWAVRejectsClipping(t *testing.T) {
	audio := clippedWAV(16000, 8000)
	q := AssessAudio(audio, "audio/wav")
	if q.Valid {
		t.Fatalf("clipping severo deve invalidar: %+v", q)
	}
}

func TestAssessRejectsCorruptBytes(t *testing.T) {
	q := AssessAudio([]byte("RIFFDATA"), "audio/wav")
	if q.Valid {
		t.Fatal("WAV corrompido deve ser inválido")
	}
}

func TestAudioDurationSReadsWAVLength(t *testing.T) {
	audio := sineWAV(16000, 16000, 0.4)
	if got := AudioDurationS(audio, "audio/wav"); got != 1 {
		t.Fatalf("duração = %v, quer 1s", got)
	}
	if AudioDurationS([]byte("RIFF"), "audio/wav") != 0 {
		t.Fatal("WAV inválido não tem duração")
	}
}

func TestCountCompleteSentences(t *testing.T) {
	tokens := []Token{
		{Expected: "O", Status: TokenCorrect},
		{Expected: "gato", Status: TokenCorrect},
		{Expected: "A", Status: TokenCorrect},
		{Expected: "ave", Status: TokenOmission},
	}
	if n := CountCompleteSentences("O gato. A ave.", tokens); n != 1 {
		t.Fatalf("frases completas = %d", n)
	}
}

func TestCountSentencesIgnoresEmptyParts(t *testing.T) {
	if n := CountSentences("O cachorro Totó gosta muito de brincar no jardim."); n != 1 {
		t.Fatalf("uma frase = %d", n)
	}
	if n := CountSentences("O gato. A ave."); n != 2 {
		t.Fatalf("duas frases = %d", n)
	}
	if n := CountSentences("   "); n != 0 {
		t.Fatalf("texto vazio = %d", n)
	}
}

func TestDetectOverlappingSpeechOnDualTone(t *testing.T) {
	single := sineWAV(16000, 16000, 0.4)
	if DetectOverlappingSpeech(single, "audio/wav") {
		t.Fatal("tom único não é voz dupla")
	}
	dual := dualToneWAV(16000, 16000)
	if !DetectOverlappingSpeech(dual, "audio/wav") {
		t.Fatal("dois tons simultâneos devem sinalizar overlapping_speech")
	}
}

func dualToneWAV(sampleRate, n int) []byte {
	samples := make([]int16, n)
	for i := range samples {
		a := 0.28 * math.Sin(2*math.Pi*440*float64(i)/float64(sampleRate))
		b := 0.28 * math.Sin(2*math.Pi*880*float64(i)/float64(sampleRate))
		samples[i] = int16((a + b) * 20000)
	}
	return pcmWAV(sampleRate, samples)
}

func sineWAV(sampleRate, n int, amp float64) []byte {
	samples := make([]int16, n)
	for i := range samples {
		samples[i] = int16(amp * 20000 * math.Sin(2*math.Pi*440*float64(i)/float64(sampleRate)))
	}
	return pcmWAV(sampleRate, samples)
}

func noisyWAV(sampleRate, n int) []byte {
	samples := make([]int16, n)
	for i := range samples {
		samples[i] = int16((i%17)-8) * 40
	}
	return pcmWAV(sampleRate, samples)
}

func clippedWAV(sampleRate, n int) []byte {
	samples := make([]int16, n)
	for i := range samples {
		samples[i] = 32767
	}
	return pcmWAV(sampleRate, samples)
}

func pcmWAV(sampleRate int, samples []int16) []byte {
	dataLen := len(samples) * 2
	buf := make([]byte, 44+dataLen)
	copy(buf[0:], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+dataLen))
	copy(buf[8:], "WAVE")
	copy(buf[12:], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:], 16)
	binary.LittleEndian.PutUint16(buf[20:], 1)
	binary.LittleEndian.PutUint16(buf[22:], 1)
	binary.LittleEndian.PutUint32(buf[24:], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:], uint32(sampleRate*2))
	binary.LittleEndian.PutUint16(buf[32:], 2)
	binary.LittleEndian.PutUint16(buf[34:], 16)
	copy(buf[36:], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(dataLen))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(s))
	}
	return buf
}
