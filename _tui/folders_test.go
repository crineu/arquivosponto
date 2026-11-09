package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestListArquivosPontoTools(t *testing.T) {
	tmpDir := t.TempDir()

	if err := os.Mkdir(filepath.Join(tmpDir, "zsh"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "zsh", "dot-zshrc"), []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(tmpDir, "mise", ".config"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmpDir, "scripts", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmpDir, "neovim", ".zsh_extras"), 0755); err != nil {
		t.Fatal(err)
	}

	for _, dir := range []string{"_tui", ".git", "prezto"} {
		if err := os.Mkdir(filepath.Join(tmpDir, dir), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tmpDir, dir, "file"), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(tmpDir, "empty"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "README.md"), []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("ARQUIVOSPONTO_FOLDER", tmpDir)

	tools := ListArquivosPontoTools()

	for _, name := range []string{"zsh", "mise", "scripts", "neovim"} {
		if !slices.Contains(tools, name) {
			t.Errorf("expected tool %s not found in result: %v", name, tools)
		}
	}
	for _, excluded := range []string{"_tui", ".git", "prezto", "empty"} {
		if slices.Contains(tools, excluded) {
			t.Errorf("excluded directory %s should not be in result: %v", excluded, tools)
		}
	}
}

func TestListArquivosPontoTools_EmptyDir(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("ARQUIVOSPONTO_FOLDER", tmpDir)

	tools := ListArquivosPontoTools()
	if len(tools) != 0 {
		t.Errorf("expected empty result for empty directory, got: %v", tools)
	}
}
