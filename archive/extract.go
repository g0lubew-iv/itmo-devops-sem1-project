package archive

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
)

const maxCSVSize = 100 * 1024 * 1024 // 100 MB

var (
	ErrCSVNotFound = errors.New("data.csv not found in archive")
	ErrCSVTooLarge = errors.New("data.csv exceeds maximum allowed size")
)

func Extract(data []byte, archiveType string) ([]byte, error) {
	switch strings.ToLower(archiveType) {
	case "zip":
		return extractZIP(data)
	case "tar":
		return extractTAR(data)
	default:
		return nil, fmt.Errorf("unsupported archive type: %s", archiveType)
	}
}

func extractZIP(data []byte) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open ZIP archive: %w", err)
	}

	for _, file := range reader.File {
		if file.FileInfo().IsDir() || !strings.EqualFold(path.Ext(file.Name), ".csv") {
			continue
		}

		rc, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("open data.csv: %w", err)
		}

		content, readErr := readLimited(rc)
		closeErr := rc.Close()

		if readErr != nil {
			return nil, readErr
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close data.csv: %w", closeErr)
		}

		return content, nil
	}

	return nil, ErrCSVNotFound
}

func extractTAR(data []byte) ([]byte, error) {
	reader := tar.NewReader(bytes.NewReader(data))

	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read TAR archive: %w", err)
		}

		if header.Typeflag != tar.TypeReg ||
			!strings.EqualFold(path.Ext(header.Name), ".csv") {
			continue
		}

		return readLimited(reader)
	}

	return nil, ErrCSVNotFound
}

func readLimited(reader io.Reader) ([]byte, error) {
	content, err := io.ReadAll(io.LimitReader(reader, maxCSVSize+1))
	if err != nil {
		return nil, fmt.Errorf("read data.csv: %w", err)
	}

	if len(content) > maxCSVSize {
		return nil, ErrCSVTooLarge
	}

	return content, nil
}
