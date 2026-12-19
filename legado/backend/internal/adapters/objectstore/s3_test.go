package objectstore

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Vetor "GET Object" da documentação da AWS (Signature V4 para S3).
func TestSignMatchesAWSExample(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://examplebucket.s3.amazonaws.com/test.txt", nil)
	req.Header.Set("Range", "bytes=0-9")
	now := time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
	sign(req, nil, "AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", "us-east-1", now)
	got := req.Header.Get("Authorization")
	want := "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, " +
		"SignedHeaders=host;range;x-amz-content-sha256;x-amz-date, " +
		"Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if got != want {
		t.Fatalf("Authorization\n got %s\nwant %s", got, want)
	}
}

type fakeS3 struct {
	mu   sync.Mutex
	objs map[string][]byte
	mod  map[string]time.Time
	now  time.Time
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=ak/") {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	key := strings.TrimPrefix(r.URL.Path, "/bucket/")
	switch {
	case r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2":
		type obj struct {
			Key          string
			LastModified time.Time
		}
		var res struct {
			XMLName  xml.Name `xml:"ListBucketResult"`
			Contents []obj
		}
		for k, m := range f.mod {
			if strings.HasPrefix(k, r.URL.Query().Get("prefix")) {
				res.Contents = append(res.Contents, obj{k, m})
			}
		}
		_ = xml.NewEncoder(w).Encode(res)
	case r.Method == http.MethodPut:
		b, _ := io.ReadAll(r.Body)
		f.objs[key], f.mod[key] = b, f.now
	case r.Method == http.MethodGet:
		b, ok := f.objs[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(b)
	case r.Method == http.MethodDelete:
		delete(f.objs, key)
		delete(f.mod, key)
		w.WriteHeader(http.StatusNoContent)
	}
}

func TestStoreRoundTripEncryptsAndPurges(t *testing.T) {
	fake := &fakeS3{objs: map[string][]byte{}, mod: map[string]time.Time{}, now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	clock := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	st, err := New(Config{Endpoint: srv.URL, Bucket: "bucket", AccessKey: "ak", SecretKey: "sk",
		Prefix: "correction-scans", Key: bytes.Repeat([]byte{7}, 32), Now: func() time.Time { return clock }})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	plain := []byte("prova do aluno")
	if err := st.Put(ctx, "sch_a/asm_1/old.jpg", plain, "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	stored := fake.objs["correction-scans/sch_a/asm_1/old.jpg"]
	if len(stored) == 0 || bytes.Contains(stored, plain) {
		t.Fatalf("blob não foi gravado cifrado: %q", stored)
	}
	got, _, err := st.Get(ctx, "sch_a/asm_1/old.jpg")
	if err != nil || string(got) != string(plain) {
		t.Fatalf("Get = %q, %v", got, err)
	}
	fake.now = clock
	if err := st.Put(ctx, "sch_a/asm_1/new.jpg", plain, "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	keys, err := st.PurgeOlderThan(ctx, 30*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0] != "sch_a/asm_1/old.jpg" {
		t.Fatalf("purga = %v", keys)
	}
	if _, _, err := st.Get(ctx, "sch_a/asm_1/old.jpg"); err != ErrNotFound {
		t.Fatalf("antigo deveria ter saído: %v", err)
	}
	if err := st.Delete(ctx, "sch_a/asm_1/missing.jpg"); err != nil {
		t.Fatalf("apagar ausente não é erro: %v", err)
	}
	if err := st.Put(ctx, "../fora", plain, ""); err == nil {
		t.Fatal("chave com .. deveria ser recusada")
	}
}

func TestNewRequiresKey(t *testing.T) {
	if _, err := New(Config{Endpoint: "https://x.r2.cloudflarestorage.com", Bucket: "b", AccessKey: "a", SecretKey: "s"}); err == nil {
		t.Fatal("sem chave de cifra deveria recusar")
	}
}
