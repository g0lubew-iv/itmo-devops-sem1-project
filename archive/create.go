package archive

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
)

func CreateZIP(csvData []byte) ([]byte, error) {
	var buffer bytes.Buffer

	writer := zip.NewWriter(&buffer)

	file, err := writer.Create("data.csv")
	if err != nil {
		return nil, fmt.Errorf("create ZIP file: %w", err)
	}

	if _, err := io.Copy(file, bytes.NewReader(csvData)); err != nil {
		return nil, fmt.Errorf("write CSV to ZIP: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close ZIP archive: %w", err)
	}

	return buffer.Bytes(), nil
}
