// Package objectstore guarda blobs num armazenamento de objetos compatível com
// S3 (Cloudflare R2 em produção, SPEC-021 F0). Sem SDK: a assinatura SigV4 é
// feita aqui, com GET, PUT, DELETE e a listagem v2 que a purga usa.
//
// Os blobs são cifrados (blobcrypt) antes do envio: o provedor guarda só
// texto cifrado de scans e áudios de alunos.
package objectstore

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/pkg/blobcrypt"
	"github.com/tonnarruda/didax/backend/internal/pkg/blobkey"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// ErrNotFound é o objeto ausente.
var ErrNotFound = errors.New("objeto não encontrado")

// Config descreve o bucket.
type Config struct {
	// Endpoint é a URL base, sem o bucket (ex.: https://<conta>.r2.cloudflarestorage.com).
	Endpoint  string
	Region    string // R2: "auto"
	Bucket    string
	AccessKey string
	SecretKey string
	// Prefix separa os usos no mesmo bucket (correction-scans, literacy-handwriting).
	Prefix string
	// Key é a chave AES-256 dos blobs (BLOB_ENCRYPTION_KEY).
	Key    []byte
	Client *http.Client
	Now    func() time.Time
}

// Store implementa ports.BlobStorage sobre S3.
type Store struct {
	cfg  Config
	base *url.URL
}

// R2Endpoint é o endpoint S3 da conta Cloudflare.
func R2Endpoint(accountID string) string {
	return "https://" + strings.TrimSpace(accountID) + ".r2.cloudflarestorage.com"
}

// New valida a configuração.
func New(cfg Config) (*Store, error) {
	base, err := url.Parse(strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/"))
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("objectstore: endpoint inválido")
	}
	if cfg.Bucket == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, fmt.Errorf("objectstore: bucket e credenciais são obrigatórios")
	}
	if len(cfg.Key) != 32 {
		return nil, fmt.Errorf("objectstore: BLOB_ENCRYPTION_KEY é obrigatória com armazenamento de objetos")
	}
	if cfg.Region == "" {
		cfg.Region = "auto"
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: 60 * time.Second}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	cfg.Prefix = strings.Trim(cfg.Prefix, "/")
	return &Store{cfg: cfg, base: base}, nil
}

func (s *Store) objectKey(key string) (string, error) {
	rel, err := blobkey.Safe(key)
	if err != nil {
		return "", err
	}
	if s.cfg.Prefix == "" {
		return rel, nil
	}
	return s.cfg.Prefix + "/" + rel, nil
}

// Put cifra e grava o blob.
func (s *Store) Put(ctx context.Context, key string, data []byte, _ string) error {
	k, err := s.objectKey(key)
	if err != nil {
		return err
	}
	sealed, err := blobcrypt.Seal(s.cfg.Key, data)
	if err != nil {
		return err
	}
	resp, err := s.do(ctx, http.MethodPut, k, nil, sealed)
	if err != nil {
		return err
	}
	defer drain(resp)
	if resp.StatusCode/100 != 2 {
		return statusError("put", resp)
	}
	return nil
}

// Get lê e decifra o blob. O tipo devolvido é genérico: quem grava sabe o tipo
// e guarda no próprio registro.
func (s *Store) Get(ctx context.Context, key string) ([]byte, string, error) {
	k, err := s.objectKey(key)
	if err != nil {
		return nil, "", err
	}
	resp, err := s.do(ctx, http.MethodGet, k, nil, nil)
	if err != nil {
		return nil, "", err
	}
	defer drain(resp)
	if resp.StatusCode == http.StatusNotFound {
		return nil, "", ErrNotFound
	}
	if resp.StatusCode/100 != 2 {
		return nil, "", statusError("get", resp)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	data, err := blobcrypt.Open(s.cfg.Key, raw)
	if err != nil {
		return nil, "", err
	}
	return data, http.DetectContentType(data), nil
}

// Delete apaga o blob. Ausente não é erro.
func (s *Store) Delete(ctx context.Context, key string) error {
	k, err := s.objectKey(key)
	if err != nil {
		return err
	}
	resp, err := s.do(ctx, http.MethodDelete, k, nil, nil)
	if err != nil {
		return err
	}
	defer drain(resp)
	if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusNotFound {
		return statusError("delete", resp)
	}
	return nil
}

// PurgeOlderThan apaga os blobs gravados antes de now-maxAge e devolve as
// chaves (sem o prefixo), como o armazenamento em disco.
func (s *Store) PurgeOlderThan(ctx context.Context, maxAge time.Duration) ([]string, error) {
	if maxAge <= 0 {
		return nil, nil
	}
	return s.PurgeBefore(ctx, s.cfg.Now().Add(-maxAge))
}

// PurgeBefore apaga os blobs gravados antes de t.
func (s *Store) PurgeBefore(ctx context.Context, t time.Time) ([]string, error) {
	objs, err := s.list(ctx)
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, o := range objs {
		if !o.LastModified.Before(t) {
			continue
		}
		rel := strings.TrimPrefix(o.Key, s.cfg.Prefix+"/")
		if err := s.Delete(ctx, rel); err != nil {
			return keys, err
		}
		keys = append(keys, rel)
	}
	return keys, nil
}

type listedObject struct {
	Key          string    `xml:"Key"`
	LastModified time.Time `xml:"LastModified"`
}

type listResult struct {
	Contents              []listedObject `xml:"Contents"`
	IsTruncated           bool           `xml:"IsTruncated"`
	NextContinuationToken string         `xml:"NextContinuationToken"`
}

func (s *Store) list(ctx context.Context) ([]listedObject, error) {
	var out []listedObject
	token := ""
	for page := 0; page < 10000; page++ {
		q := url.Values{"list-type": {"2"}}
		if s.cfg.Prefix != "" {
			q.Set("prefix", s.cfg.Prefix+"/")
		}
		if token != "" {
			q.Set("continuation-token", token)
		}
		resp, err := s.do(ctx, http.MethodGet, "", q, nil)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(resp.Body)
		drain(resp)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode/100 != 2 {
			return nil, fmt.Errorf("objectstore: list: HTTP %d", resp.StatusCode)
		}
		var res listResult
		if err := xml.Unmarshal(body, &res); err != nil {
			return nil, fmt.Errorf("objectstore: list: %w", err)
		}
		out = append(out, res.Contents...)
		if !res.IsTruncated || res.NextContinuationToken == "" {
			return out, nil
		}
		token = res.NextContinuationToken
	}
	return out, nil
}

func (s *Store) do(ctx context.Context, method, key string, query url.Values, body []byte) (*http.Response, error) {
	u := *s.base
	u.Path = s.base.Path + "/" + s.cfg.Bucket
	if key != "" {
		u.Path += "/" + key
	}
	u.RawPath = ""
	u.RawQuery = canonicalQuery(query)
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.ContentLength = int64(len(body))
	if body == nil {
		req.Body = http.NoBody
	}
	sign(req, body, s.cfg.AccessKey, s.cfg.SecretKey, s.cfg.Region, s.cfg.Now().UTC())
	return s.cfg.Client.Do(req)
}

func drain(resp *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()
}

func statusError(op string, resp *http.Response) error {
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return fmt.Errorf("objectstore: %s: HTTP %d: %s", op, resp.StatusCode, strings.TrimSpace(string(msg)))
}

// sign aplica AWS Signature V4 (serviço s3) assinando host, x-amz-date,
// x-amz-content-sha256 e os demais cabeçalhos já presentes na requisição.
func sign(req *http.Request, body []byte, accessKey, secretKey, region string, now time.Time) {
	amzDate := now.Format("20060102T150405Z")
	day := now.Format("20060102")
	payloadHash := sha256Hex(body)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	headers := map[string]string{"host": req.URL.Host}
	for name, vals := range req.Header {
		headers[strings.ToLower(name)] = strings.TrimSpace(strings.Join(vals, ","))
	}
	names := make([]string, 0, len(headers))
	for n := range headers {
		names = append(names, n)
	}
	sort.Strings(names)
	var canonHeaders strings.Builder
	for _, n := range names {
		canonHeaders.WriteString(n + ":" + headers[n] + "\n")
	}
	signed := strings.Join(names, ";")

	canonical := strings.Join([]string{
		req.Method,
		canonicalURI(req.URL.Path),
		req.URL.RawQuery,
		canonHeaders.String(),
		signed,
		payloadHash,
	}, "\n")
	scope := day + "/" + region + "/s3/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + sha256Hex([]byte(canonical))
	k := hmacSHA256([]byte("AWS4"+secretKey), day)
	k = hmacSHA256(k, region)
	k = hmacSHA256(k, "s3")
	k = hmacSHA256(k, "aws4_request")
	sig := hex.EncodeToString(hmacSHA256(k, toSign))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+accessKey+"/"+scope+
		", SignedHeaders="+signed+", Signature="+sig)
}

// canonicalURI codifica cada segmento do caminho como o SigV4 exige (S3 não
// normaliza nem codifica duas vezes).
func canonicalURI(path string) string {
	if path == "" {
		return "/"
	}
	segs := strings.Split(path, "/")
	for i, s := range segs {
		segs[i] = uriEncode(s)
	}
	return strings.Join(segs, "/")
}

func canonicalQuery(q url.Values) string {
	if len(q) == 0 {
		return ""
	}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		vals := append([]string(nil), q[k]...)
		sort.Strings(vals)
		for _, v := range vals {
			parts = append(parts, uriEncode(k)+"="+uriEncode(v))
		}
	}
	return strings.Join(parts, "&")
}

func uriEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}

var _ ports.BlobStorage = (*Store)(nil)
