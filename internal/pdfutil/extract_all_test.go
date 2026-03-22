package pdfutil

import (
	"context"
	"testing"
	"time"
)

func TestExtractAllText_ValidPDF(t *testing.T) {
	pdf := findTestPDF(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	text, err := ExtractAllText(ctx, pdf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Logf("Extracted %d bytes", len(text))
}

func TestExtractAllText_NilContext(t *testing.T) {
	_, err := ExtractAllText(nil, "test.pdf")
	if err == nil {
		t.Fatal("expected error for nil context")
	}
}

func TestExtractAllText_EmptyPath(t *testing.T) {
	ctx := context.Background()
	_, err := ExtractAllText(ctx, "")
	if err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestExtractAllText_NonexistentFile(t *testing.T) {
	ctx := context.Background()
	_, err := ExtractAllText(ctx, "/nonexistent/file.pdf")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestIsEffectivelyEmpty(t *testing.T) {
	tests := []struct {
		name string
		text []byte
		want bool
	}{
		{"nil", nil, true},
		{"empty", []byte{}, true},
		{"spaces", []byte("   "), true},
		{"newlines", []byte("\n\n\n"), true},
		{"tabs", []byte("\t\t"), true},
		{"mixed whitespace", []byte(" \n\t\r\f "), true},
		{"has content", []byte("hello"), false},
		{"whitespace with content", []byte("  hello  "), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isEffectivelyEmpty(tt.text); got != tt.want {
				t.Errorf("isEffectivelyEmpty(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}
