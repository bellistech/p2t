package dockerfuzz

import (
	"bytes"
	"compress/flate"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
)

// minimalPDF returns a valid minimal PDF with one blank page.
func minimalPDF() []byte {
	return []byte(`%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/MediaBox[0 0 612 792]/Parent 2 0 R>>endobj
xref
0 4
0000000000 65535 f
0000000009 00000 n
0000000058 00000 n
0000000115 00000 n
trailer<</Size 4/Root 1 0 R>>
startxref
190
%%EOF
`)
}

// GenerateCorpus creates a set of malformed PDFs in dir for fuzz testing.
func GenerateCorpus(dir string) error {
	generators := []struct {
		name string
		fn   func() []byte
	}{
		{"truncated_short.pdf", genTruncatedShort},
		{"truncated_mid.pdf", genTruncatedMid},
		{"garbage_1k.pdf", func() []byte { return genGarbage(1024) }},
		{"garbage_100k.pdf", func() []byte { return genGarbage(100 * 1024) }},
		{"null_bytes.pdf", func() []byte { return make([]byte, 4096) }},
		{"empty_file.pdf", func() []byte { return []byte{} }},
		{"just_header.pdf", func() []byte { return []byte("%PDF-1.4\n") }},
		{"huge_page_count.pdf", genHugePageCount},
		{"deep_nesting.pdf", genDeepNesting},
		{"circular_xref.pdf", genCircularXref},
		{"oversize_stream.pdf", genOversizeStream},
		{"embedded_js.pdf", genEmbeddedJS},
		{"password_protected.pdf", genPasswordProtected},
		{"malformed_xref.pdf", genMalformedXref},
		{"empty_pdf_valid.pdf", genEmptyPDFValid},
		{"zip_bomb_small.pdf", genZipBombSmall},
		{"not_pdf_but_named.pdf", func() []byte { return []byte("This is plain text, not a PDF.") }},
		{"binary_noise_pdf_header.pdf", genBinaryNoisePDFHeader},
	}

	for _, g := range generators {
		path := filepath.Join(dir, g.name)
		data := g.fn()
		if err := os.WriteFile(path, data, 0644); err != nil {
			return fmt.Errorf("write %s: %w", g.name, err)
		}
	}

	return nil
}

func genTruncatedShort() []byte {
	pdf := minimalPDF()
	return pdf[:min(20, len(pdf))]
}

func genTruncatedMid() []byte {
	pdf := minimalPDF()
	return pdf[:len(pdf)/2]
}

func genGarbage(size int) []byte {
	data := make([]byte, size)
	rand.Read(data)
	return data
}

func genHugePageCount() []byte {
	// Valid PDF header but claims 999999 pages with no actual page objects
	return []byte(`%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[]/Count 999999>>endobj
xref
0 3
0000000000 65535 f
0000000009 00000 n
0000000058 00000 n
trailer<</Size 3/Root 1 0 R>>
startxref
110
%%EOF
`)
}

func genDeepNesting() []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R/Deep ")
	// 500 levels of nested dictionaries
	for i := 0; i < 500; i++ {
		buf.WriteString("<</N ")
	}
	buf.WriteString("true")
	for i := 0; i < 500; i++ {
		buf.WriteString(">>")
	}
	buf.WriteString(">>endobj\n")
	buf.WriteString("2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n")
	buf.WriteString("3 0 obj<</Type/Page/MediaBox[0 0 612 792]/Parent 2 0 R>>endobj\n")
	buf.WriteString("xref\n0 4\n")
	buf.WriteString("0000000000 65535 f \n")
	buf.WriteString("0000000009 00000 n \n")
	buf.WriteString("0000001100 00000 n \n")
	buf.WriteString("0000001160 00000 n \n")
	buf.WriteString("trailer<</Size 4/Root 1 0 R>>\nstartxref\n1240\n%%EOF\n")
	return buf.Bytes()
}

func genCircularXref() []byte {
	// xref entries point back to themselves
	return []byte(`%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[1 0 R]/Count 1>>endobj
xref
0 3
0000000000 65535 f
0000000009 00000 n
0000000058 00000 n
trailer<</Size 3/Root 1 0 R>>
startxref
105
%%EOF
`)
}

func genOversizeStream() []byte {
	return []byte(`%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/MediaBox[0 0 612 792]/Parent 2 0 R/Contents 4 0 R>>endobj
4 0 obj<</Length 999999999>>
stream
BT /F1 12 Tf 100 700 Td (Hello) Tj ET
endstream
endobj
xref
0 5
0000000000 65535 f
0000000009 00000 n
0000000058 00000 n
0000000115 00000 n
0000000200 00000 n
trailer<</Size 5/Root 1 0 R>>
startxref
320
%%EOF
`)
}

func genEmbeddedJS() []byte {
	return []byte(`%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R/OpenAction 4 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/MediaBox[0 0 612 792]/Parent 2 0 R>>endobj
4 0 obj<</Type/Action/S/JavaScript/JS(app.alert('pwned'))>>endobj
xref
0 5
0000000000 65535 f
0000000009 00000 n
0000000070 00000 n
0000000119 00000 n
0000000190 00000 n
trailer<</Size 5/Root 1 0 R>>
startxref
265
%%EOF
`)
}

func genPasswordProtected() []byte {
	// Minimal encrypted PDF marker — poppler/pdftotext will refuse it
	return []byte(`%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/MediaBox[0 0 612 792]/Parent 2 0 R>>endobj
xref
0 4
0000000000 65535 f
0000000009 00000 n
0000000058 00000 n
0000000115 00000 n
trailer<</Size 4/Root 1 0 R/Encrypt<</Filter/Standard/V 1/R 2/O(12345678901234567890123456789012)/U(12345678901234567890123456789012)/P -4>>>>
startxref
190
%%EOF
`)
}

func genMalformedXref() []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	buf.WriteString("1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n")
	buf.WriteString("2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n")
	buf.WriteString("3 0 obj<</Type/Page/MediaBox[0 0 612 792]/Parent 2 0 R>>endobj\n")
	buf.WriteString("xref\n")
	buf.WriteString("GARBAGE GARBAGE GARBAGE\n")
	buf.WriteString("THIS IS NOT A VALID XREF TABLE\n")
	garbage := make([]byte, 200)
	rand.Read(garbage)
	buf.Write(garbage)
	buf.WriteString("\ntrailer<</Size 4/Root 1 0 R>>\nstartxref\n190\n%%EOF\n")
	return buf.Bytes()
}

func genEmptyPDFValid() []byte {
	return []byte(`%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[]/Count 0>>endobj
xref
0 3
0000000000 65535 f
0000000009 00000 n
0000000058 00000 n
trailer<</Size 3/Root 1 0 R>>
startxref
105
%%EOF
`)
}

func genZipBombSmall() []byte {
	// A PDF with a FlateDecode stream that decompresses to ~50MB from small input
	var compressed bytes.Buffer
	w, _ := flate.NewWriter(&compressed, flate.BestCompression)
	// Write 50MB of zeros — compresses to a few KB
	zeros := make([]byte, 1024*1024)
	for i := 0; i < 50; i++ {
		w.Write(zeros)
	}
	w.Close()

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	buf.WriteString("1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n")
	buf.WriteString("2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n")
	buf.WriteString("3 0 obj<</Type/Page/MediaBox[0 0 612 792]/Parent 2 0 R/Contents 4 0 R>>endobj\n")
	buf.WriteString(fmt.Sprintf("4 0 obj<</Length %d/Filter/FlateDecode>>\nstream\n", compressed.Len()))
	buf.Write(compressed.Bytes())
	buf.WriteString("\nendstream\nendobj\n")
	buf.WriteString("xref\n0 5\n")
	buf.WriteString("0000000000 65535 f \n")
	buf.WriteString("0000000009 00000 n \n")
	buf.WriteString("0000000058 00000 n \n")
	buf.WriteString("0000000115 00000 n \n")
	buf.WriteString("0000000200 00000 n \n")
	buf.WriteString(fmt.Sprintf("trailer<</Size 5/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n", 200+compressed.Len()+50))
	return buf.Bytes()
}

func genBinaryNoisePDFHeader() []byte {
	// Valid PDF magic bytes followed by binary garbage
	data := make([]byte, 8192)
	rand.Read(data)
	copy(data[:5], []byte("%PDF-"))
	return data
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
