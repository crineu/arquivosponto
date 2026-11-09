# AGENTS.md

## Overview

Personal dotfiles repository managed with **GNU Stow**. Each top-level directory (e.g. `zsh/`, `mise/`, `starship/`) is a Stow package. Run `stow <package>` to symlink configs to `$HOME`.

Includes:
- Lightweight Zsh (no Prezto) + Starship, zoxide, fzf, eza, mise
- Configs for Wezterm, Zellij, Neovim, VSCode, Git, Ruby, scripts
- **Go TUI** in `_tui/` for interactive Stow management

Repo in Portuguese (PT-BR). See `README.md` and `ATALHOS.md`.

## Directory Structure

```
arquivosponto/
├── zsh/, mise/, starship/, wezterm/, zellij/, gitconfig/, vscode/, neovim/, ruby/, scripts/
├── _tui/               # Go TUI (main.go, stow.go, status.go, styles.go, folders.go, home_finder.go, *_test.go, build.sh)
├── prezto/             # Vendored; not stowed (skipPackages)
├── tui                 # Static binary from _tui/build.sh
├── README.md, AGENTS.md, ATALHOS.md
└── .stowrc             # --dir=., --target=${HOME}, --dotfiles, --verbose=2
```

## Essential Commands

### Stow

```bash
stow zsh
stow -D zsh
stow -n starship
```

**TUI:**
```bash
cd _tui && ./build.sh && cd .. && ./tui
```
- Status: green=installed, orange=outdated, gray=not installed
- **Keys**: ↑↓ select, `/` filter, `i`/`Enter`/`p` preview, `a` stow, `d` preview rm, `x` remove, `r` restow, `R` preview restow, `ctrl+u`/`ctrl+d` scroll, `esc` close, `q` quit
- `prezto/` is excluded from the package list

### Mise

Config: `mise/.config/mise/config.toml`

```bash
stow mise
mise install
mise ls
```

Tools include starship, zoxide, fzf, eza, neovim, zellij, lazygit, go, node, ruby, rust, java, claude-code, crush. `idiomatic_version_file_enable_tools = ["ruby"]`.

### Development (Go _tui/)

```bash
cd _tui
go mod tidy
./build.sh
go test ./...
golangci-lint run
```

### Zsh + Starship

```bash
stow zsh
stow starship
chsh -s /usr/bin/zsh
```

- No Prezto. Minimal `.zshrc` / `.zprofile` / `.zshenv`
- Starship: package `starship/.config/starship.toml` → `~/.config/starship.toml` (Catppuccin Powerline, palette `catppuccin_macchiato`; `$ruby` in format). Init only in `zsh/.zsh_extras/starship.zsh` — do not hardcode `STARSHIP_CONFIG`
- Extras: aliases (eza), zoxide (`z`/`zi`), history+fzf Ctrl+R, mise, docker, zellij, neovim

## Code Patterns

- **Go (_tui/)**: Bubble Tea. Status at startup; stow as `tea.Cmd`; errors stay in the panel. `CalculateStatus` walks package files vs `$HOME` symlinks. `folders.go` skips `prezto` and requires `dot-*` / `.config` / `.zsh_extras` / `bin`.
- **Configs**: TOML (mise, starship), Lua (wezterm), KDL (zellij), JSON (vscode), INI (gitconfig).

## Testing & Linting

- `cd _tui && go test ./...`
- `golangci-lint run`
- No CI.

## Gotchas

- Stow target is `$HOME` (`--dotfiles`). `dot-xxx` → `.xxx`; nested `.config/` is used as-is.
- Starship config lives in the `starship/` package, not repo root.
- Scripts: `scripts/bin/` (docker mysql/pg, speed_shell).
- Preview with TUI or `stow -n` before applying.

## Memory for Agents

- Build: `cd _tui && ./build.sh`
- Run: `./tui`
- Test: `cd _tui && go test ./...`
- Stow: prefer TUI; `stow <pkg>`
- Starship: `stow starship` → `~/.config/starship.toml`

**Only document observed facts.**

## Recommended Improvements

1. GitHub Actions: stow dry-run, Go tests/lint
2. Nerd Font install is still manual (mise has no nerd-fonts plugin)
3. TUI: bulk stow, filter by status
