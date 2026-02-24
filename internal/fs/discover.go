package fs

import (
	iofs "io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// IsSVGFile reports whether the file has an .svg extension (case-insensitive).
func IsSVGFile(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".svg")
}

// DiscoverSVGFiles collects SVG files from the given root directory.
// If recursive is true, subdirectories are traversed recursively.
func DiscoverSVGFiles(root string, recursive bool) ([]string, error) {
	if recursive {
		return discoverRecursive(root)
	}
	return discoverShallow(root)
}

func discoverShallow(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	files := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		path := filepath.Join(root, entry.Name())
		if IsSVGFile(path) {
			files = append(files, path)
		}
	}

	sort.Strings(files)
	return files, nil
}

func discoverRecursive(root string) ([]string, error) {
	files := make([]string, 0)
	err := filepath.WalkDir(root, func(path string, d iofs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if IsSVGFile(path) {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(files)
	return files, nil
}
