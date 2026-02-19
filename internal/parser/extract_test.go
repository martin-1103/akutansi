package parser

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/ledongthuc/pdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func TestExtractBCABisnis(t *testing.T) {
	data, err := os.ReadFile("../../contoh/pdf/ESTATEMENT_00353520803_202505-1.pdf")
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	// Decrypt
	reader := bytes.NewReader(data)
	conf := model.NewDefaultConfiguration()
	var decrypted bytes.Buffer
	if err := api.Decrypt(reader, &decrypted, conf); err != nil {
		if strings.Contains(err.Error(), "not encrypted") {
			t.Log("Not encrypted, using original")
		} else {
			t.Fatalf("decrypt: %v", err)
		}
	}

	var pdfData []byte
	if decrypted.Len() > 0 {
		pdfData = decrypted.Bytes()
	} else {
		pdfData = data
	}

	// Extract text
	r, err := pdf.NewReader(bytes.NewReader(pdfData), int64(len(pdfData)))
	if err != nil {
		t.Fatalf("pdf reader: %v", err)
	}

	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		text, err := p.GetPlainText(nil)
		if err != nil {
			t.Fatalf("page %d: %v", i, err)
		}
		fmt.Printf("=== PAGE %d ===\n%s\n", i, text)
	}
}

func TestExtractBCAPersonal(t *testing.T) {
	data, err := os.ReadFile("../../contoh/pdf/0154363374_AUG_2025.pdf")
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	reader := bytes.NewReader(data)
	conf := model.NewDefaultConfiguration()
	var decrypted bytes.Buffer
	if err := api.Decrypt(reader, &decrypted, conf); err != nil {
		if strings.Contains(err.Error(), "not encrypted") {
			t.Log("Not encrypted, using original")
		} else {
			t.Fatalf("decrypt: %v", err)
		}
	}

	var pdfData []byte
	if decrypted.Len() > 0 {
		pdfData = decrypted.Bytes()
	} else {
		pdfData = data
	}

	r, err := pdf.NewReader(bytes.NewReader(pdfData), int64(len(pdfData)))
	if err != nil {
		t.Fatalf("pdf reader: %v", err)
	}

	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		text, err := p.GetPlainText(nil)
		if err != nil {
			t.Fatalf("page %d: %v", i, err)
		}
		fmt.Printf("=== PAGE %d ===\n%s\n", i, text)
	}
}

func TestExtractJago(t *testing.T) {
	data, err := os.ReadFile("../../contoh/pdf/Jago_gass2_History_18022026.pdf")
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("pdf reader: %v", err)
	}

	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		text, err := p.GetPlainText(nil)
		if err != nil {
			t.Fatalf("page %d: %v", i, err)
		}
		fmt.Printf("=== PAGE %d ===\n%s\n", i, text)
	}
}
