package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func makeValidJSON(subject string) string {
	return `{
  "schemaVersion": 1,
  "variant": "V30-stock-prices",
  "subject": "` + subject + `",
  "unit": "USD",
  "source": "generator",
  "observedAt": "2026-12-19T12:00:00Z",
  "seed": 42,
  "values": [145.5, 150.0, 148.2, 150.0, 155.8]
}`
}

func TestOfflineDoesNotCallGenerator(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(inPath, []byte(makeValidJSON("AAPL")), 0o600); err != nil {
		t.Fatal(err)
	}

	called := 0
	fakeGen := func(count int, seed *int64) []float64 {
		called++
		return []float64{10, 20, 30, 40, 50}
	}

	var out, errBuf bytes.Buffer
	code := runAnalyzeCLI([]string{"--mode", "offline", "--input", inPath}, fakeGen, &out, &errBuf)
	if code != 0 {
		t.Fatalf("очікувався код 0, отримано %d: %s", code, errBuf.String())
	}
	if called != 0 {
		t.Fatalf("генератор не повинен викликатися в режимі offline (викликано %d разів)", called)
	}
}

func TestInvalidJSONRejected(t *testing.T) {
	valid := makeValidJSON("AAPL")
	cases := map[string]string{
		"empty":         "",
		"broken":        "{",
		"second":        valid + " {}",
		"trailing":      valid + " text",
		"unknown field": strings.Replace(valid, `"unit": "USD"`, `"unit": "USD", "extra": 1`, 1),
		"bad variant":   strings.Replace(valid, `"V30-stock-prices"`, `"V99-other"`, 1),
		"bad date":      strings.Replace(valid, `"2026-12-19T12:00:00Z"`, `"учора"`, 1),
		"too few":       strings.Replace(valid, `[145.5, 150.0, 148.2, 150.0, 155.8]`, `[10, 20, 30, 40]`, 1),
		"too large":     strings.Repeat(" ", maxInputBytes+1),
	}

	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			d, err := loadDatasetFromReader(strings.NewReader(raw))
			if err == nil {
				_, _, err = validateDataset(d)
			}
			if err == nil {
				t.Fatalf("некоректний JSON (%s) було прийнято", name)
			}
		})
	}
}

func TestHTMLEscaping(t *testing.T) {
	payload := `<script>document.title='НЕБЕЗПЕЧНО'</script> & <b>Тест</b>`
	d, err := loadDatasetFromReader(strings.NewReader(makeValidJSON(`AAPL`)))
	if err != nil {
		t.Fatal(err)
	}
	d.Subject = payload
	series, observed, err := validateDataset(d)
	if err != nil {
		t.Fatal(err)
	}
	tmpl, err := os.ReadFile("report.tmpl.html")
	if err != nil {
		t.Fatal(err)
	}
	view := buildReportView(d, observed, "offline", time.Date(2026, 12, 19, 12, 5, 0, 0, time.UTC), series.Analyze())
	html, err := renderReportHTML(string(tmpl), view)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(html, []byte("<script>document.title=")) {
		t.Fatal("небезпечний тег <script> не було екрановано!")
	}
	if !bytes.Contains(html, []byte("&lt;script&gt;")) {
		t.Fatal("очікувався екранований текст &lt;script&gt;")
	}
}

func TestNoOverwriteAndBadTemplate(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "existing.html")
	if err := writeNewFile(outPath, []byte("original")); err != nil {
		t.Fatal(err)
	}
	if err := writeNewFile(outPath, []byte("new")); err == nil {
		t.Fatal("дозволено перезапис наявного файла")
	}
	raw, _ := os.ReadFile(outPath)
	if string(raw) != "original" {
		t.Fatalf("наявний файл пошкоджено: %q", string(raw))
	}

	view := ReportView{Title: "Тест"}
	if _, err := renderReportHTML("{{.UnknownField}}", view); err == nil {
		t.Fatal("невідоме поле шаблону не викликало помилку")
	}
}
