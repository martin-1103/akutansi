package parser

import (
	"bytes"
	"fmt"
	"strings"

	gopdf "github.com/ledongthuc/pdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// DecryptPDF decrypts an AES-256 encrypted PDF (e.g. BCA e-statements).
// If the PDF is not encrypted, it returns the original bytes unchanged.
func DecryptPDF(pdfBytes []byte) ([]byte, error) {
	reader := bytes.NewReader(pdfBytes)
	conf := model.NewDefaultConfiguration()

	var decrypted bytes.Buffer
	if err := api.Decrypt(reader, &decrypted, conf); err != nil {
		if strings.Contains(err.Error(), "not encrypted") {
			return pdfBytes, nil
		}
		return nil, fmt.Errorf("decrypt PDF: %w", err)
	}
	return decrypted.Bytes(), nil
}

// ExtractText extracts plain text from all pages of a PDF using ledongthuc/pdf.
func ExtractText(pdfBytes []byte) (string, error) {
	reader := bytes.NewReader(pdfBytes)
	r, err := gopdf.NewReader(reader, int64(len(pdfBytes)))
	if err != nil {
		return "", fmt.Errorf("open PDF: %w", err)
	}

	var buf strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		text, err := p.GetPlainText(nil)
		if err != nil {
			return "", fmt.Errorf("extract text page %d: %w", i, err)
		}
		buf.WriteString(text)
		buf.WriteString("\n")
	}
	return buf.String(), nil
}

// DecryptAndExtractText decrypts (if needed) then extracts plain text from a PDF.
func DecryptAndExtractText(pdfBytes []byte) (string, error) {
	decrypted, err := DecryptPDF(pdfBytes)
	if err != nil {
		return "", err
	}
	return ExtractText(decrypted)
}
