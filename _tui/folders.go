package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// skipPackages are repo dirs that look like packages but must not be stowed.
var skipPackages = map[string]bool{
	"prezto": true,
}

// ListArquivosPontoTools returns the stow packages found at the repo root.
func ListArquivosPontoTools() []string {
	repoPath := ArquivosPontoFolder()
	files, err := os.ReadDir(repoPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not read directory %s: %v\n", repoPath, err)
		return nil
	}

	var tools []string
	for _, file := range files {
		name := file.Name()
		if !file.IsDir() || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") || skipPackages[name] {
			continue
		}
		if isStowPackage(filepath.Join(repoPath, name)) {
			tools = append(tools, name)
		}
	}
	return tools
}

// isStowPackage reports whether dir has at least one entry stow would link
// into $HOME: a dotfile (dot-foo or .foo) or a bin/ folder.
func isStowPackage(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "dot-") || strings.HasPrefix(name, ".") || name == "bin" {
			return true
		}
	}
	return false
}
