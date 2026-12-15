package config

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// WithDotEnv devolve um getenv que consulta primeiro o ambiente e, só para
// variáveis ausentes ou vazias nele, o arquivo em path (formato KEY=VALUE, linhas
// com # são comentário, aspas simples ou duplas em volta do valor são removidas).
// Arquivo inexistente não é erro: o getenv devolvido é o próprio ambiente.
// Nada é gravado no ambiente do processo nem impresso.
func WithDotEnv(path string, getenv func(string) string) (func(string) string, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return getenv, nil
	}
	if err != nil {
		return nil, fmt.Errorf("config: abrir %s: %w", path, err)
	}
	defer f.Close()

	file := map[string]string{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" || strings.ContainsAny(key, " \t") {
			// Só o número da linha: o conteúdo pode ter segredo.
			return nil, fmt.Errorf("config: %s linha %d: esperado KEY=VALUE", path, n)
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		file[key] = value
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("config: ler %s: %w", path, err)
	}
	return func(key string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return file[key]
	}, nil
}
