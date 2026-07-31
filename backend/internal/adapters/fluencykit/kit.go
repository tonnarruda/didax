// Package fluencykit contém adapters locais/fake para fluência de leitura.
package fluencykit

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// LocalStorage grava áudios em disco.
type LocalStorage struct {
	Root string
}

// NewLocalStorage cria o storage sob root (criado se necessário).
func NewLocalStorage(root string) (*LocalStorage, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &LocalStorage{Root: root}, nil
}

// Put grava o blob.
func (s *LocalStorage) Put(_ context.Context, key string, data []byte, _ string) error {
	path := filepath.Join(s.Root, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Get lê o blob.
func (s *LocalStorage) Get(_ context.Context, key string) ([]byte, string, error) {
	path := filepath.Join(s.Root, filepath.FromSlash(key))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	return data, sniffAudioContentType(data), nil
}

func sniffAudioContentType(data []byte) string {
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
		return "audio/wav"
	}
	if len(data) >= 4 && string(data[0:4]) == "OggS" {
		return "audio/ogg"
	}
	if len(data) >= 4 && data[0] == 0x1a && data[1] == 0x45 && data[2] == 0xdf && data[3] == 0xa3 {
		return "audio/webm"
	}
	return "application/octet-stream"
}

// FakeSTT transcreve: se o áudio for texto UTF-8, usa o próprio conteúdo;
// caso contrário devolve um placeholder (a pontuação usa similaridade lexical).
type FakeSTT struct{}

// Transcribe implementa ports.SpeechTranscriber.
func (FakeSTT) Transcribe(_ context.Context, audio []byte, _ string) (string, error) {
	if len(audio) == 0 {
		return "", fmt.Errorf("áudio vazio")
	}
	if utf8.Valid(audio) && !bytes.Contains(audio, []byte{0}) {
		text := strings.TrimSpace(string(audio))
		if text != "" {
			return text, nil
		}
	}
	// Áudio binário (webm/ogg): simula leitura parcial.
	return "o aluno leu parcialmente a tarefa", nil
}

// FakeAI pontua por precisão lexical entre referência e transcrição.
type FakeAI struct{}

// ScoreFluency implementa ports.FluencyAI.
func (FakeAI) ScoreFluency(_ context.Context, in ports.FluencyScoreInput) (fluency.ScoreResult, error) {
	acc, missing := fluency.LexicalAccuracy(in.Reference, in.Transcript)
	// Áudio binário costuma gerar transcript placeholder → baixa precisão;
	// se o placeholder aparecer, estima pela “qualidade” com base no tamanho do transcript.
	if strings.Contains(in.Transcript, "parcialmente") && acc < 0.2 {
		acc = 0.55
		missing = nil
	}
	result := fluency.ScoreFromAccuracy(acc, in.Modality)
	result.Errors = missing
	if len(missing) > 8 {
		result.Errors = missing[:8]
	}
	if len(missing) > 0 {
		result.Feedback += " Palavras/trechos a revisar: " + strings.Join(result.Errors, ", ") + "."
	}
	return result, nil
}

var (
	_ ports.BlobStorage       = (*LocalStorage)(nil)
	_ ports.SpeechTranscriber = FakeSTT{}
	_ ports.FluencyAI         = FakeAI{}
)
