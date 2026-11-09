package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var stowAvailable = func() bool {
	_, err := exec.LookPath("stow")
	return err == nil
}()

// runStow runs `stow <flag> <pkg>` from the repo root (so .stowrc applies)
// and returns combined stdout/stderr. Errors are reported in the output.
func runStow(flag, pkg string) string {
	cmd := exec.Command("stow", flag, pkg)
	cmd.Dir = ArquivosPontoFolder()
	out, err := cmd.CombinedOutput()

	text := strings.TrimRight(string(out), "\n")
	if err != nil {
		text += "\nerror: " + err.Error()
	}
	if strings.TrimSpace(text) == "" {
		return "(no output)"
	}
	return text
}

// CalculateStatus compares every file in the package with its stow target
// in $HOME: all linked = Installed, some = Outdated, none = NotInstalled.
func CalculateStatus(pkg string) Status {
	pkgDir := filepath.Join(ArquivosPontoFolder(), pkg)
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return NotInstalled
	}

	total, linked := 0, 0
	_ = filepath.WalkDir(pkgDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(pkgDir, path)
		if err != nil {
			return nil
		}
		total++
		if sameFile(stowTarget(homeDir, rel), path) {
			linked++
		}
		return nil
	})

	switch {
	case linked == 0:
		return NotInstalled
	case linked == total:
		return Installed
	default:
		return Outdated
	}
}

// stowTarget maps a package-relative path to its $HOME location,
// applying stow's --dotfiles rule (dot-foo -> .foo) to every component.
func stowTarget(home, rel string) string {
	parts := strings.Split(rel, string(os.PathSeparator))
	for i, p := range parts {
		if after, ok := strings.CutPrefix(p, "dot-"); ok {
			parts[i] = "." + after
		}
	}
	return filepath.Join(append([]string{home}, parts...)...)
}

// sameFile reports whether target resolves (through any symlinked file or
// folded directory) to source.
func sameFile(target, source string) bool {
	t, err := filepath.EvalSymlinks(target)
	if err != nil {
		return false
	}
	s, err := filepath.EvalSymlinks(source)
	return err == nil && t == s
}
