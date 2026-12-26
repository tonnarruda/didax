package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"
)

func TestWrite(t *testing.T) {
	brt := time.FixedZone("BRT", -3*60*60)
	var out bytes.Buffer
	if err := Write(&out, []Sheet{{Name: "Leituras & turmas", Rows: [][]any{{"Aluno", "Dia"}, {"=1+1 <b>\x01", Date(time.Date(2026, 12, 25, 23, 0, 0, 0, brt)), Percent(0.94), 12.5, 3, nil, "fim"}}}, {Name: "Vazia"}}); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range z.File {
		r, _ := f.Open()
		data, _ := io.ReadAll(r)
		files[f.Name] = string(data)
		for d := xml.NewDecoder(bytes.NewReader(data)); ; {
			if _, err := d.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%s não é XML válido: %v", f.Name, err)
			}
		}
	}
	s := files["xl/worksheets/sheet1.xml"]
	for _, want := range []string{`t="inlineStr"><is><t xml:space="preserve">=1+1 &lt;b&gt;`, `<c r="B2" s="2"><v>46381</v>`, `<c r="C2" s="3"><v>0.94</v>`, `<c r="D2" s="4"><v>12.5</v>`, `<c r="E2" s="0"><v>3</v>`, `<c r="G2"`} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %s em %s", want, s)
		}
	}
	if strings.Contains(s, "<f>") || strings.Contains(s, `r="F2"`) || files["xl/worksheets/sheet2.xml"] == "" {
		t.Errorf("fórmula, célula vazia ou aba a menos: %s", s)
	}
	if column(0) != "A" || column(25) != "Z" || column(26) != "AA" || column(701) != "ZZ" || column(702) != "AAA" {
		t.Error("letras das colunas")
	}
}
