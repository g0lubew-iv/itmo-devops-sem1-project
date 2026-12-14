package archive

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestCreateZIP(t *testing.T) {
	csvData := []byte("id,name,category,price,create_date\n1,Milk,Dairy,99.90,2026-12-14\n")

	zipData, err := CreateZIP(csvData)
	if err != nil {
		t.Fatalf("CreateZIP returned error: %v", err)
	}

	reader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		t.Fatalf("failed to open ZIP: %v", err)
	}

	if len(reader.File) != 1 {
		t.Fatalf("expected 1 file in ZIP, got %d", len(reader.File))
	}

	if reader.File[0].Name != "data.csv" {
		t.Fatalf("expected data.csv, got %s", reader.File[0].Name)
	}

	file, err := reader.File[0].Open()
	if err != nil {
		t.Fatalf("failed to open CSV inside ZIP: %v", err)
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("failed to read CSV: %v", err)
	}

	if !bytes.Equal(content, csvData) {
		t.Fatalf("unexpected CSV content: %q", content)
	}
}
