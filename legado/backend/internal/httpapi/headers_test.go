package httpapi

import "testing"

func TestAttachmentDisposition(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", `attachment; filename="download"`},
		{"scan.pdf", `attachment; filename="scan.pdf"`},
		{`../evil"name.pdf`, `attachment; filename="evilname.pdf"`},
		{"a\nb", `attachment; filename="ab"`},
	}
	for _, tc := range cases {
		got := attachmentDisposition(tc.in)
		if got != tc.want {
			t.Errorf("attachmentDisposition(%q) = %q, quer %q", tc.in, got, tc.want)
		}
	}
}
