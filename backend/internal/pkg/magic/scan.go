package magic

import (
	"bytes"
	"strings"
)

// ScanMIME identifica JPEG, PNG, WebP ou PDF pelos magic bytes. Recusa spoof de extensão.
func ScanMIME(data []byte, declared string) (string, bool) {
	got := sniffScan(data)
	if got == "" {
		return "", false
	}
	declared = canonicalizeDeclared(declared)
	if declared != "" && declared != got {
		return "", false
	}
	return got, true
}

func canonicalizeDeclared(declared string) string {
	declared = strings.ToLower(strings.TrimSpace(declared))
	if i := strings.IndexByte(declared, ';'); i >= 0 {
		declared = strings.TrimSpace(declared[:i])
	}
	switch declared {
	case "", "application/octet-stream", "binary/octet-stream":
		return ""
	case "image/jpg", "image/pjpeg":
		return "image/jpeg"
	case "image/x-png":
		return "image/png"
	case "application/x-pdf":
		return "application/pdf"
	default:
		return declared
	}
}

func sniffScan(data []byte) string {
	if len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		return "image/jpeg"
	}
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		return "image/png"
	}
	if len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")) {
		return "image/webp"
	}
	if bytes.HasPrefix(data, []byte("%PDF")) {
		return "application/pdf"
	}
	return ""
}
