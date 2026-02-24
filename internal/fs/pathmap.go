package fs

import (
	"fmt"
	"path/filepath"
	"strings"
)

// MapOutputPath maps an input SVG file to a PNG path under outputRoot while preserving
// the relative path from inputRoot.
func MapOutputPath(inputRoot, inputFile, outputRoot string) (string, error) {
	rel, err := filepath.Rel(inputRoot, inputFile)
	if err != nil {
		return "", fmt.Errorf("failed to compute relative path: %w", err)
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("input file is outside input root: %s", inputFile)
	}

	ext := filepath.Ext(rel)
	base := strings.TrimSuffix(rel, ext)

	return filepath.Join(outputRoot, base+".png"), nil
}
