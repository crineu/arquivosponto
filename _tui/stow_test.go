package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCalculateStatus(t *testing.T) {
	tmpDir := t.TempDir()
	pkgDir := filepath.Join(tmpDir, "testpkg")
	if err := os.MkdirAll(pkgDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "dot-testrc"), []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("ARQUIVOSPONTO_FOLDER", tmpDir)

	if status := CalculateStatus("testpkg"); status != NotInstalled {
		t.Errorf("expected NotInstalled, got %v", status)
	}

	target := filepath.Join(homeDir, ".testrc")
	if err := os.Symlink(filepath.Join(pkgDir, "dot-testrc"), target); err != nil {
		t.Fatal(err)
	}

	if status := CalculateStatus("testpkg"); status != Installed {
		t.Errorf("expected Installed, got %v", status)
	}
}

func TestCalculateStatus_NoDotFiles(t *testing.T) {
	tmpDir := t.TempDir()
	pkgDir := filepath.Join(tmpDir, "scripts")
	if err := os.MkdirAll(pkgDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "script.sh"), []byte("#!/bin/sh"), 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", t.TempDir())
	t.Setenv("ARQUIVOSPONTO_FOLDER", tmpDir)

	status := CalculateStatus("scripts")
	if status != NotInstalled {
		t.Errorf("scripts without symlinks should be NotInstalled, got %v", status)
	}
}

func TestCalculateStatus_NestedConfig(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "mise", ".config", "mise")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "config.toml"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	homeDir := t.TempDir()
	dstDir := filepath.Join(homeDir, ".config", "mise")
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(src, "config.toml"), filepath.Join(dstDir, "config.toml")); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", homeDir)
	t.Setenv("ARQUIVOSPONTO_FOLDER", tmpDir)

	if status := CalculateStatus("mise"); status != Installed {
		t.Errorf("expected Installed for nested .config, got %v", status)
	}
}

func TestCalculateStatus_RelativeNestedLink(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "zellij", ".config", "zellij")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "config.kdl"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	homeDir := t.TempDir()
	dstDir := filepath.Join(homeDir, ".config", "zellij")
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		t.Fatal(err)
	}

	rel, err := filepath.Rel(dstDir, filepath.Join(src, "config.kdl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(rel, filepath.Join(dstDir, "config.kdl")); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", homeDir)
	t.Setenv("ARQUIVOSPONTO_FOLDER", tmpDir)

	if status := CalculateStatus("zellij"); status != Installed {
		t.Errorf("expected Installed for relative nested symlink, got %v", status)
	}
}

func TestCalculateStatus_Outdated(t *testing.T) {
	tmpDir := t.TempDir()
	pkgDir := filepath.Join(tmpDir, "zsh")
	if err := os.MkdirAll(pkgDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "dot-zshrc"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "dot-zshenv"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}

	homeDir := t.TempDir()
	if err := os.Symlink(filepath.Join(pkgDir, "dot-zshrc"), filepath.Join(homeDir, ".zshrc")); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", homeDir)
	t.Setenv("ARQUIVOSPONTO_FOLDER", tmpDir)

	if status := CalculateStatus("zsh"); status != Outdated {
		t.Errorf("expected Outdated, got %v", status)
	}
}

func TestStowTarget(t *testing.T) {
	got := stowTarget("/home/u", "dot-zshrc")
	if got != "/home/u/.zshrc" {
		t.Errorf("dot-zshrc -> %s", got)
	}
	got = stowTarget("/home/u", filepath.Join(".config", "mise", "config.toml"))
	want := filepath.Join("/home/u", ".config", "mise", "config.toml")
	if got != want {
		t.Errorf("nested config -> %s, want %s", got, want)
	}
}

func TestRunStowCommand_MissingStowStillReturns(t *testing.T) {
	if stowAvailable {
		t.Skip("stow is installed; skip missing-binary path")
	}
	out := runStow("-S", "zsh")
	if out == "" {
		t.Fatal("expected error output when stow is missing")
	}
}

func TestCalculateStatus_FoldedDir(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "zellij", "dot-config", "zellij")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "config.kdl"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	homeDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(homeDir, ".config"), 0755); err != nil {
		t.Fatal(err)
	}
	// stow "folds" whole directories into a single symlink when it can
	if err := os.Symlink(src, filepath.Join(homeDir, ".config", "zellij")); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", homeDir)
	t.Setenv("ARQUIVOSPONTO_FOLDER", tmpDir)

	if status := CalculateStatus("zellij"); status != Installed {
		t.Errorf("expected Installed for folded dir symlink, got %v", status)
	}
}
