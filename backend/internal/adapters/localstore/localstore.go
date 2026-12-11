// Package localstore grava arquivos cifrados em disco (desenvolvimento e
// instalações sem storage de objetos).
package localstore

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/pkg/blobcrypt"
	"github.com/tonnarruda/didax/backend/internal/pkg/blobkey"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// LocalStorage grava blobs cifrados em disco (0600): áudio de leitura, fotos
// de manuscritos e scans de prova.
type LocalStorage struct {
	Root string
	key  []byte
}

// NewLocalStorage cria o storage sob root (criado se necessário).
func NewLocalStorage(root string) (*LocalStorage, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	key, err := loadOrCreateBlobKey(filepath.Join(root, ".key"))
	if err != nil {
		return nil, err
	}
	return &LocalStorage{Root: root, key: key}, nil
}

func loadOrCreateBlobKey(path string) ([]byte, error) {
	fileKey, fileOK, err := readBlobKeyFile(path)
	if err != nil {
		return nil, err
	}
	if hexKey := strings.TrimSpace(os.Getenv("BLOB_ENCRYPTION_KEY")); hexKey != "" {
		envKey, err := decodeBlobKeyHex(hexKey)
		if err != nil {
			return nil, err
		}
		if fileOK && !bytes.Equal(fileKey, envKey) {
			return nil, fmt.Errorf("BLOB_ENCRYPTION_KEY diverge do arquivo .key")
		}
		if err := os.WriteFile(path, []byte(hex.EncodeToString(envKey)+"\n"), 0o600); err != nil {
			return nil, err
		}
		return envKey, nil
	}
	if fileOK {
		return fileKey, nil
	}
	if _, err := os.Stat(path); err == nil {
		return nil, fmt.Errorf("arquivo .key inválido")
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(hex.EncodeToString(key)+"\n"), 0o600); err != nil {
		return nil, err
	}
	return key, nil
}

func readBlobKeyFile(path string) ([]byte, bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	decoded, err := decodeBlobKeyHex(string(bytes.TrimSpace(b)))
	if err != nil {
		return nil, false, nil
	}
	return decoded, true, nil
}

func decodeBlobKeyHex(hexKey string) ([]byte, error) { return blobcrypt.ParseKeyHex(hexKey) }

func (s *LocalStorage) resolve(key string) (string, error) {
	rel, err := blobkey.Safe(key)
	if err != nil {
		return "", err
	}
	full := filepath.Join(s.Root, filepath.FromSlash(rel))
	root := filepath.Clean(s.Root)
	if full != root && !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		return "", fmt.Errorf("chave fora do root")
	}
	return full, nil
}

// Put grava o blob cifrado.
func (s *LocalStorage) Put(_ context.Context, key string, data []byte, _ string) error {
	path, err := s.resolve(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	sealed, err := seal(s.key, data)
	if err != nil {
		return err
	}
	return os.WriteFile(path, sealed, 0o600)
}

// Get lê e decifra o blob.
func (s *LocalStorage) Get(_ context.Context, key string) ([]byte, string, error) {
	path, err := s.resolve(key)
	if err != nil {
		return nil, "", err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	data, err := open(s.key, raw)
	if err != nil {
		return nil, "", err
	}
	return data, sniffContentType(data), nil
}

// Delete remove o blob.
func (s *LocalStorage) Delete(_ context.Context, key string) error {
	path, err := s.resolve(key)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// PurgeOlderThan apaga arquivos cujo mtime é anterior a now-maxAge (não apaga .key).
func (s *LocalStorage) PurgeOlderThan(_ context.Context, maxAge time.Duration) ([]string, error) {
	if maxAge <= 0 {
		return nil, nil
	}
	cutoff := time.Now().Add(-maxAge)
	return s.purge(func(info fs.FileInfo) bool {
		return info.ModTime().Before(cutoff)
	})
}

// PurgeBefore apaga arquivos com mtime anterior a t (scans de anos letivos anteriores).
func (s *LocalStorage) PurgeBefore(_ context.Context, t time.Time) ([]string, error) {
	return s.purge(func(info fs.FileInfo) bool {
		return info.ModTime().Before(t)
	})
}

func (s *LocalStorage) purge(match func(fs.FileInfo) bool) ([]string, error) {
	var keys []string
	root := filepath.Clean(s.Root)
	err := filepath.WalkDir(s.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() == ".key" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !match(info) {
			return nil
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		keys = append(keys, filepath.ToSlash(rel))
		return nil
	})
	return keys, err
}

func seal(key, plain []byte) ([]byte, error) { return blobcrypt.Seal(key, plain) }

func open(key, raw []byte) ([]byte, error) { return blobcrypt.Open(key, raw) }

func sniffContentType(data []byte) string {
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
		return "audio/wav"
	}
	if len(data) >= 4 && string(data[0:4]) == "OggS" {
		return "audio/ogg"
	}
	if len(data) >= 4 && data[0] == 0x1a && data[1] == 0x45 && data[2] == 0xdf && data[3] == 0xa3 {
		return "audio/webm"
	}
	// Fotos e scans (manuscrito, folhas de resposta) passam pelo mesmo disco:
	// sem isso a leitura do manuscrito recebia "octet-stream" e recusava a página.
	return http.DetectContentType(data)
}

var _ ports.BlobStorage = (*LocalStorage)(nil)
