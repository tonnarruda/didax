package fluency

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestEstimateProsodySilenceIsLevelOne(t *testing.T) {
	got := EstimateProsody(pcmToneWAV(16000, 16000, 0, 0), "audio/wav")
	if got.SuggestedLevel != 1 {
		t.Fatalf("silêncio deve sugerir prosódia 1, veio %+v", got)
	}
}

func TestEstimateProsodyContinuousToneIsAboveSilence(t *testing.T) {
	silent := EstimateProsody(pcmToneWAV(16000, 16000, 0, 0), "audio/wav")
	tone := EstimateProsody(pcmToneWAV(16000, 16000, 0.4, 180), "audio/wav")
	if tone.SuggestedLevel <= silent.SuggestedLevel {
		t.Fatalf("tom contínuo deve superar o silêncio: tom=%+v silêncio=%+v", tone, silent)
	}
	if tone.SuggestedLevel < 1 || tone.SuggestedLevel > 4 {
		t.Fatalf("nível fora de 1–4: %+v", tone)
	}
}

func TestEstimateProsodyLongPausesStayLow(t *testing.T) {
	got := EstimateProsody(pausedWAV(), "audio/wav")
	if got.SuggestedLevel > 2 {
		t.Fatalf("pausas longas não podem sugerir leitura fluente: %+v", got)
	}
}

func pcmToneWAV(rate, n int, amp, freq float64) []byte {
	samples := make([]int16, n)
	for i := range samples {
		if freq > 0 {
			samples[i] = int16(amp * 20000 * math.Sin(2*math.Pi*freq*float64(i)/float64(rate)))
		}
	}
	return wrapWAV(rate, samples)
}

func pausedWAV() []byte {
	const rate = 16000
	samples := make([]int16, rate*2)
	for i := 0; i < rate/5; i++ {
		samples[i] = int16(8000 * math.Sin(2*math.Pi*180*float64(i)/float64(rate)))
	}
	return wrapWAV(rate, samples)
}

func wrapWAV(rate int, samples []int16) []byte {
	n := len(samples)
	buf := make([]byte, 44+n*2)
	copy(buf[0:], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+n*2))
	copy(buf[8:], "WAVE")
	copy(buf[12:], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:], 16)
	binary.LittleEndian.PutUint16(buf[20:], 1)
	binary.LittleEndian.PutUint16(buf[22:], 1)
	binary.LittleEndian.PutUint32(buf[24:], uint32(rate))
	binary.LittleEndian.PutUint32(buf[28:], uint32(rate*2))
	binary.LittleEndian.PutUint16(buf[32:], 2)
	binary.LittleEndian.PutUint16(buf[34:], 16)
	copy(buf[36:], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(n*2))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(s))
	}
	return buf
}
