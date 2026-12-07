package errors

import (
	"bytes"
	"strings"
	"testing"
)

func TestCleanLine(t *testing.T) {
	in := "\x1b[31mred\x1b[0m\ttext\r"
	if got := CleanLine(in); got != "red    text" {
		t.Errorf("got %q", got)
	}
}

func TestGeneratePDFWithHostileLog(t *testing.T) {
	lines := []string{
		"plain",
		"parens (like) this and back\\slash",
		"\x1b[32mcolour\x1b[0m and tab\there",
		"unicode: فارسی ✔ café",
		strings.Repeat("x", 500),
		"",
	}
	for i := 0; i < 200; i++ {
		lines = append(lines, "line")
	}
	pdf := GeneratePDF("Title (with) parens", []Section{{Heading: "H", Lines: lines}})
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !bytes.HasSuffix(pdf, []byte("%%EOF")) {
		t.Fatal("not a PDF")
	}
	if bytes.Contains(pdf, []byte{0x1b}) || bytes.Contains(pdf, []byte{'\r'}) {
		t.Error("control characters leaked into the PDF")
	}
	for _, b := range pdf {
		if b > 126 {
			t.Fatal("non-ASCII byte in PDF")
		}
	}
}

func TestWrapLineKeepsRunes(t *testing.T) {
	out := wrapLine(strings.Repeat("é", 10), 4)
	if len(out) != 3 || out[0] != "éééé" || out[2] != "éé" {
		t.Errorf("got %v", out)
	}
}

func TestErrorContext(t *testing.T) {
	log := "2025-01-01T00:00:00.0000000Z start\n2025-01-01T00:00:01.0000000Z compiling\n2025-01-01T00:00:02.0000000Z ##[error]Process completed with exit code 1.\n2025-01-01T00:00:03.0000000Z cleanup\n"
	ctx := ErrorContext(log, 5, 10)
	joined := strings.Join(ctx, "\n")
	if !strings.Contains(joined, "compiling") || !strings.Contains(joined, "##[error]Process completed") {
		t.Errorf("context = %q", joined)
	}
	if strings.Contains(joined, "2025-01-01T") {
		t.Error("timestamps should be stripped")
	}
}

func TestHints(t *testing.T) {
	h := Hints("Because app requires SDK version >=3.5.0, version solving failed.")
	if len(h) == 0 || !strings.Contains(h[0], "Flutter") {
		t.Errorf("hints = %v", h)
	}
	if len(Hints("everything fine")) != 0 {
		t.Error("no hints expected")
	}
}
