package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// DecodeDocument strictly decodes one statement document JSON value.
// Unknown fields and trailing data are rejected, then the document is
// validated against the contract.
func DecodeDocument(r io.Reader) (StatementDocument, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var doc StatementDocument
	if err := dec.Decode(&doc); err != nil {
		return StatementDocument{}, fmt.Errorf("decode statement document: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return StatementDocument{}, fmt.Errorf("decode statement document: trailing data after first JSON value")
	}
	if err := ValidateDocument(doc); err != nil {
		return StatementDocument{}, err
	}
	return doc, nil
}

// LoadDocument reads and strictly decodes one statement document from a file.
func LoadDocument(path string) (StatementDocument, error) {
	file, err := os.Open(path)
	if err != nil {
		return StatementDocument{}, fmt.Errorf("open input: %w", err)
	}
	defer file.Close()
	return DecodeDocument(file)
}
