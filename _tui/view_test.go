package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Long stow output must stay inside the terminal (no overflow/wrapping mess).
func TestView_LongOutputFitsScreen(t *testing.T) {
	const w, h = 100, 20
	items := []list.Item{item{name: "zsh"}, item{name: "mise"}}
	var m tea.Model = newModel(items)

	m, _ = m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	m, _ = m.(model).startStow(actions["i"])

	long := strings.Repeat("LINK: .config/some/really/long/path/that/goes/on/and/on => ../arquivosponto/zsh/dot-config/some/really/long/path\n", 200)
	m, _ = m.Update(stowFinishedMsg{name: "zsh", output: long})

	view := m.View()
	lines := strings.Split(view, "\n")
	if len(lines) > h {
		t.Errorf("view has %d lines, terminal has %d", len(lines), h)
	}
	for i, l := range lines {
		if lw := lipgloss.Width(l); lw > w {
			t.Errorf("line %d is %d wide, terminal is %d", i, lw, w)
		}
	}
	if testing.Verbose() {
		t.Log("\n" + view)
	}
}
