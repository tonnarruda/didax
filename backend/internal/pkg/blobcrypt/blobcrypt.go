// Package blobcrypt cifra arquivos de aluno (scans, áudio) com AES-256-GCM
// antes de gravá-los, no disco ou no armazenamento de objetos.
package blobcrypt

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

// Magic marca um blob cifrado. Blob sem o prefixo é lido como está (arquivos
// gravados antes da cifra).
const Magic = "DXB1"

// ParseKeyHex decodifica a chave de 32 bytes em hex (BLOB_ENCRYPTION_KEY).
func ParseKeyHex(hexKey string) ([]byte, error) {
	b, err := hex.DecodeString(strings.TrimSpace(hexKey))
	if err != nil || len(b) != 32 {
		return nil, fmt.Errorf("BLOB_ENCRYPTION_KEY deve ser 32 bytes em hex")
	}
	return b, nil
}

// Seal cifra plain: Magic + nonce + texto cifrado.
func Seal(key, plain []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	out := append([]byte(Magic), nonce...)
	return gcm.Seal(out, nonce, plain, nil), nil
}

// Open decifra um blob de Seal; blob sem Magic volta como está.
func Open(key, raw []byte) ([]byte, error) {
	if !bytes.HasPrefix(raw, []byte(Magic)) {
		return raw, nil
	}
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	rest := raw[len(Magic):]
	ns := gcm.NonceSize()
	if len(rest) < ns {
		return nil, fmt.Errorf("blob corrompido")
	}
	return gcm.Open(nil, rest[:ns], rest[ns:], nil)
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
