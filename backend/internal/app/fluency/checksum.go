package fluency

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
)

// SHA256Hex é o checksum do áudio enviado.
func SHA256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// TestNoisyWAV gera um WAV com SNR baixo para testes de invalid_audio.
func TestNoisyWAV() []byte {
	const rate, n = 16000, 16000
	samples := make([]int16, n)
	for i := range samples {
		samples[i] = int16((i%17)-8) * 40
	}
	return pcmWAV(rate, samples)
}

func pcmWAV(rate int, samples []int16) []byte {
	n := len(samples)
	dataLen := n * 2
	buf := make([]byte, 44+dataLen)
	copy(buf[0:], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+dataLen))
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
	binary.LittleEndian.PutUint32(buf[40:], uint32(dataLen))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(s))
	}
	return buf
}

// TestWAV gera um WAV PCM 16 kHz mono para testes.
func TestWAV(amp float64) []byte {
	const rate, n = 16000, 16000
	samples := make([]int16, n)
	for i := range samples {
		samples[i] = int16(amp * 20000 * math.Sin(2*math.Pi*440*float64(i)/float64(rate)))
	}
	return pcmWAV(rate, samples)
}
