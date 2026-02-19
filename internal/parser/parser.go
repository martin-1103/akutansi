package parser

import "fmt"

// Parser is the interface for bank statement PDF parsers.
type Parser interface {
	Parse(pdfBytes []byte) (*ParseResult, error)
}

var registry = map[string]Parser{
	"BCA":  &bcaParser{},
	"Jago": &jagoParser{},
}

// GetParser returns the appropriate parser for the given bank name.
// Supported banks: "BCA", "Jago".
func GetParser(bankName string) (Parser, error) {
	p, ok := registry[bankName]
	if !ok {
		return nil, fmt.Errorf("unsupported bank: %s", bankName)
	}
	return p, nil
}
