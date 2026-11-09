package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArquivosPontoFolder_EnvOverride(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("ARQUIVOSPONTO_FOLDER", tmp)
	if got := ArquivosPontoFolder(); got != tmp {
		t.Errorf("got %s, want %s", got, tmp)
	}
}

func TestArquivosPontoFolder_FindsStowrc(t *testing.T) {
	t.Setenv("ARQUIVOSPONTO_FOLDER", "")
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, ".stowrc"), []byte("--dotfiles\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tmp)
	if got := ArquivosPontoFolder(); got != tmp {
		t.Errorf("got %s, want %s", got, tmp)
	}
}
