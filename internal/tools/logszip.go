package tools

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
)

// maxLogFileBytes caps how much of one log file is returned to the caller.
const maxLogFileBytes = 1 << 20

// readLogsZip lists the files in PMM's logs.zip, or returns the content of
// the one whose base name (or full name) matches file.
func readLogsZip(data []byte, file string) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("PMM returned an invalid logs.zip: %w", err)
	}
	if file == "" {
		names := make([]string, 0, len(zr.File))
		for _, f := range zr.File {
			if !f.FileInfo().IsDir() {
				names = append(names, fmt.Sprintf("%s (%d bytes)", f.Name, f.UncompressedSize64))
			}
		}
		sort.Strings(names)
		return "Log files in the PMM archive:\n" + strings.Join(names, "\n"), nil
	}
	for _, f := range zr.File {
		if f.Name != file && path.Base(f.Name) != file {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", fmt.Errorf("open %s: %w", f.Name, err)
		}
		defer func() { _ = rc.Close() }()
		b, err := io.ReadAll(io.LimitReader(rc, maxLogFileBytes))
		if err != nil {
			return "", fmt.Errorf("read %s: %w", f.Name, err)
		}
		return string(b), nil
	}
	return "", fmt.Errorf("log file %q not found in the PMM archive; call get_server_logs without 'file' to list them", file)
}
