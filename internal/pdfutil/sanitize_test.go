package pdfutil

import (
	"testing"
)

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

func TestCleanFilename(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"doc.pdf", "doc.pdf"},
		{"my file.pdf", "my_file.pdf"},
		{"Resume (1).pdf", "Resume.pdf"},
		{"Resume (2).pdf", "Resume.pdf"},
		{"FINAL copy.pdf", "FINAL.pdf"},
		{"Stevie_Bellis_Platform_SRE_Resume_ATS_FINAL copy.pdf", "Stevie_Bellis_Platform_SRE_Resume_ATS_FINAL.pdf"},
		{"Stevie_Bellis_Resume (1).pdf", "Stevie_Bellis_Resume.pdf"},
		{"Stevie_Bellis_Resume.docx (1).pdf", "Stevie_Bellis_Resume.docx.pdf"},
		{"Stevie Bellis - Recommendation Letter (1).pdf", "Stevie_Bellis_Recommendation_Letter.pdf"},
		{"Stevie Bellis - Recommendation Letter.pdf", "Stevie_Bellis_Recommendation_Letter.pdf"},
		{"  spaces  everywhere  .pdf", "spaces_everywhere.pdf"},
		{"already_clean.pdf", "already_clean.pdf"},
		{".pdf", "output.pdf"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := CleanFilename(tt.input)
			if got != tt.want {
				t.Errorf("CleanFilename(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSanitizeOutputPathClean(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		srcDir  string
		dstDir  string
		want    string
		wantErr bool
	}{
		{"cleans spaces", "/src/my file.pdf", "/src", "/dst", "/dst/my_file.txt", false},
		{"cleans copy suffix", "/src/doc copy.pdf", "/src", "/dst", "/dst/doc.txt", false},
		{"cleans parens", "/src/doc (1).pdf", "/src", "/dst", "/dst/doc.txt", false},
		{"traversal still blocked", "/src/../etc/passwd.pdf", "/src", "/dst", "", true},
		{"empty args", "", "/src", "/dst", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SanitizeOutputPathClean(tt.input, tt.srcDir, tt.dstDir)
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
