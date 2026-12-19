package magic_test

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/pkg/magic"
)

func TestScanMIMEAcceptsMatchingMagic(t *testing.T) {
	jpeg := []byte{0xff, 0xd8, 0xff, 0xd9}
	got, ok := magic.ScanMIME(jpeg, "image/jpeg")
	if !ok || got != "image/jpeg" {
		t.Fatalf("jpeg = %q %v", got, ok)
	}
	png := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	got, ok = magic.ScanMIME(png, "image/png")
	if !ok || got != "image/png" {
		t.Fatalf("png = %q %v", got, ok)
	}
}

func TestScanMIMERejectsSpoofedExtension(t *testing.T) {
	jpeg := []byte{0xff, 0xd8, 0xff, 0xd9}
	if _, ok := magic.ScanMIME(jpeg, "image/png"); ok {
		t.Fatal("jpeg declarado como png deveria falhar")
	}
	if _, ok := magic.ScanMIME([]byte("not-an-image.jpg"), "image/jpeg"); ok {
		t.Fatal("texto com MIME jpeg deveria falhar")
	}
	if _, ok := magic.ScanMIME(jpeg, ""); !ok {
		t.Fatal("sem Content-Type, magic jpeg deveria passar")
	}
	if _, ok := magic.ScanMIME(jpeg, "application/octet-stream"); !ok {
		t.Fatal("octet-stream com magic jpeg deveria passar")
	}
}

func TestScanMIMEAcceptsAliases(t *testing.T) {
	jpeg := []byte{0xff, 0xd8, 0xff, 0xd9}
	pdf := []byte("%PDF-1.4")
	cases := []struct {
		data     []byte
		declared string
		want     string
	}{
		{jpeg, "image/jpg", "image/jpeg"},
		{jpeg, "image/pjpeg", "image/jpeg"},
		{jpeg, "image/jpeg; charset=binary", "image/jpeg"},
		{pdf, "application/x-pdf", "application/pdf"},
		{pdf, "application/pdf", "application/pdf"},
	}
	for _, tc := range cases {
		got, ok := magic.ScanMIME(tc.data, tc.declared)
		if !ok || got != tc.want {
			t.Errorf("ScanMIME(_, %q) = %q %v, quer %q true", tc.declared, got, ok, tc.want)
		}
	}
}
