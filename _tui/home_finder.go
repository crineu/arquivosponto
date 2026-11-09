package main

import (
	"os"
	"path/filepath"
)

func ArquivosPontoFolder() string {
	if path, ok := os.LookupEnv("ARQUIVOSPONTO_FOLDER"); ok && path != "" {
		return path
	}

	var candidates []string
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, cwd, filepath.Dir(cwd))
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Dir(exe))
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, "arquivosponto"))
	}

	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, ".stowrc")); err == nil {
			return c
		}
	}

	home, _ := os.UserHomeDir()
	return filepath.Join(home, "arquivosponto")
}
