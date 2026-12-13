package archive

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"testing"
)

func TestExtractSampleZIP(t *testing.T) {
	data, err := os.ReadFile("../sample_data.zip")
	if err != nil {
		t.Fatal(err)
	}

	csvData, err := Extract(data, "zip")
	if err != nil {
		t.Fatal(err)
	}

	if len(csvData) == 0 {
		t.Fatal("extracted CSV is empty")
	}

	t.Logf("Successfully extracted %d bytes", len(csvData))
}

func TestExtractCSVNotFound(t *testing.T) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)

	file, err := writer.Create("other.txt")
	if err != nil {
		t.Fatal(err)
	}

	_, err = file.Write([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = Extract(buffer.Bytes(), "zip")
	if !errors.Is(err, ErrCSVNotFound) {
		t.Fatalf("expected ErrCSVNotFound, got %v", err)
	}
}

func TestExtractUnsupportedFormat(t *testing.T) {
	_, err := Extract([]byte("test"), "rar")

	if err == nil {
		t.Fatal("expected error for unsupported archive format")
	}
}
