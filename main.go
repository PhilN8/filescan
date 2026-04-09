// Step 1: Define the Data
// FileInfo holds everything we need about a single file. ExtStats tracks totals per extension.
package main

import (
	"os"
	"path/filepath"
)

type FileInfo struct {
	Path string
	Size int64
	Ext  string
	Hash string
}

type ExtStats struct {
	Count int
	Size  int64
}

// Step 2: Walk the Directory
// filepath.Walk recursively visits every file. We skip errors silently because a scanner shouldn't crash on one unreadable file.
func collectFiles(root string) ([]string, error) {
	var paths []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip files we can't read
		}
		if !info.IsDir() {
			paths = append(paths, path)
		}
		return nil
	})
	return paths, err
}
