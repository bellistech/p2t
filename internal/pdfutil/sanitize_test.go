package pdfutil

import "testing"

func TestSanitizeOutputPath(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		srcDir  string
		dstDir  string
		want    string
		wantErr bool
	}{
		{"simple", "/src/doc.pdf", "/src", "/dst", "/dst/doc.txt", false},
		{"nested", "/src/sub/doc.pdf", "/src", "/dst", "/dst/sub/doc.txt", false},
		{"traversal", "/src/../etc/passwd.pdf", "/src", "/dst", "", true},
		{"empty input", "", "/src", "/dst", "", true},
		{"empty src", "/src/doc.pdf", "", "/dst", "", true},
		{"empty dst", "/src/doc.pdf", "/src", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SanitizeOutputPath(tt.input, tt.srcDir, tt.dstDir)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
