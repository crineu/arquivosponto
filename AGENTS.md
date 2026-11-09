# AGENTS.md

## Overview

Personal dotfiles repository managed with **GNU Stow**. Each top-level directory (e.g. `zsh/`, `mise/`, `gitconfig/`) is a Stow package. Run `stow <package>` to symlink configs from the package to `~/$HOME`.

Includes:
- Lightweight Zsh (no Prezto) + Starship prompt, zoxide, fzf, mise
- Configs for Wezterm, Zellij, Neovim, VSCode, Git, Ruby, scripts (docker helpers)
- **Go TUI** in `_tui/` for interactive Stow management with live status (✅/⚠️/❌ + colors)

Repo in Portuguese (PT-BR). See `README.md` and `ATALHOS.md` for user setup. Recent updates: TUI refactor (status-aware, static builds, tests), expanded mise tools (incl. fzf+zoxide), fasd fully removed in favor of zoxide (`z` + `zi`), scripts/bin docker helpers.

## Directory Structure

```
arquivosponto/
├── zsh/, mise/, wezterm/, zellij/, gitconfig/, vscode/, neovim/, ruby/, scripts/  # Stow packages
├── _tui/               # Go TUI source (main.go, stow.go, status.go, styles.go, folders.go, home_finder.go, *_test.go, build.sh, demo.tape)
├── prezto/             # Vendored Zsh Prezto modules (used by zsh/)
├── tui                 # Static binary produced by _tui/build.sh
├── README.md           # User setup guide (PT)
├── AGENTS.md           # This file - for AI agents
├── ATALHOS.md          # Quick install shortcuts (PT)
└── .stowrc             # Stow: --dir=., --target=${HOME}, --dotfiles, --verbose=2
```

## Essential Commands

### Stow (Symlink Management)

```bash
stow zsh                          # Install symlinks to $HOME
stow -D zsh                       # Uninstall (delete symlinks)
stow -n -v=2 zsh                  # Dry-run + verbose
```

**TUI for Stow** (strongly recommended):
```bash
cd _tui
./build.sh                        # Builds static, portable binary to ../tui
cd ..
./tui                             # Launch TUI
```
- Lists all packages with status emoji + color (green=installed, orange=outdated, gray=not installed).
- Auto-refreshes status after actions using symlink inspection.
- **Keys**: ↑↓ select, `/` filter, `i`/`Enter`/`p` preview, `a` apply, `d` preview rm, `x` remove, `r` restow, `R` preview restow, `ctrl+u`/`ctrl+d` scroll output, `esc` close, `q` quit.
- Status panel shows stow command output in a scrollable viewport sized to the terminal.

### Mise (Tool Versions)

Config: `mise/.config/mise/config.toml`

```bash
stow mise
mise use --global lazygit@latest neovim@latest zellij@latest eza@latest fd@latest bat@latest ripgrep@latest lazydocker@latest claude-code@latest crush@latest fzf@latest zoxide@latest
mise ls                              # List installed
mise current                         # Active versions
```

### Development (Go _tui/)

```bash
cd _tui
go mod tidy                  # Fix deps/LSP
./build.sh                   # Preferred: static Linux binary (CGO=0, trimmed)
go run main.go               # Dev run
go test ./...                # Unit tests (status, stow simulation, folders)
golangci-lint run            # Lint (via mise)
```

### Zsh (lightweight + Starship)

```bash
stow zsh
chsh -s /usr/bin/zsh
mise use --global starship@latest
```

- No Prezto (removed to fix noglob and other issues)
- Starship prompt (fast, configurable in `~/starship.toml`)
- zoxide (`z`/`zi`), fzf, mise, docker, zellij, neovim extras in `.zsh_extras/`
- Minimal `.zshrc`, `.zprofile`, `.zshenv`

## Code Patterns

- **Go (_tui/)**: Bubble Tea TUI (Charmbracelet). 
  - `main.go`: Model with list, key handling (a/x/i/d/r), itemDelegate for status-colored rendering with emojis.
  - `status.go`: Status type (NotInstalled=❌, Outdated=⚠️, Installed=✅), methods.
  - `stow.go`: `runStow(flag, pkg)` (run as tea.Cmd from the `actions` key table in main.go); errors stay in the panel (no os.Exit). CalculateStatus walks package files and checks each `$HOME` target resolves (EvalSymlinks) to the repo file, covering folded dirs.
  - `styles.go`: Lipgloss with Charm colors (primary green #22C36B, warning orange, muted).
  - `folders.go/home_finder.go`: Discover stow packages.
  - Tests: comprehensive with temp dirs for stow simulation.
  - Keys: i/a/d/x/r/R; stow runs as tea.Cmd; status computed at startup.

- **Configs**:
  | Format | Examples |
  |--------|----------|
  | TOML   | mise/.config/mise/config.toml |
  | Lua    | wezterm/dot-wezterm.lua |
  | KDL    | zellij/.config/zellij/config.kdl + layouts/default.kdl |
  | JSON   | vscode/.config/Code/User/{settings,keybindings}.json |
  | INI    | gitconfig/dot-gitconfig + commit-template |

- **Zsh**: Minimal config (no Prezto). Uses Starship prompt, zoxide (`z`/`zi`), fzf, mise activation, docker/zellij/neovim aliases in `.zsh_extras/`. `.zpreztorc` kept only for reference.

## Testing & Linting

- **Go**: `go test ./...` (now has tests for status/stow/folders). 
- `golangci-lint run`.
- LSP: run `go mod tidy` first to resolve deps.
- No other test suites or CI.

## Gotchas

- **Stow Target**: Always `$HOME` (`.stowrc` with `--dotfiles`). `dot-xxx` becomes `.xxx`; supports nested `.config/`.
- **Status Calc**: Heuristic based on actual symlinks present vs package files; handles scripts/bin by checking ~/bin, ~/.local/bin.
- **Go Imports**: `go mod tidy` required.
- **Prezto Vendored**: Full in `prezto/`; customize only via `zsh/`.
- **Scripts**: Not empty - `scripts/bin/` has docker_mysql8.sh, docker_host_pg*.sh, speed_shell.
- **Mise Ruby**: idiomatic_version_file_enable_tools = ["ruby"].
- **Changes**: Always preview with TUI (`i`/`d`) or `stow -n` before real ops. Use git aliases (from gitconfig: gba, gst, glg etc.).

## Memory for Agents

- Build: `cd _tui && ./build.sh` (static tui binary)
- Run: `./tui` (or `go run _tui/main.go`)
- Test: `cd _tui && go test ./...`
- Lint: `golangci-lint run`
- Stow: prefer TUI; `stow <pkg>`; dry-run with `-n -v=2`
- Mise: `mise use --global ...@latest`; config.toml has full list incl. AI tools (claude-code, crush)

**Only document observed facts. Updated from codebase scan (post TUI refactor, 2026).**

## Recommended Improvements (Linux-only)

1. Prezto removido (causava noglob e lentidão). Agora Zsh minimal + Starship.
2. Add via mise: `starship`, `direnv` (zoxide + fzf already included).
3. Add GitHub Actions CI: test stow dry-runs across packages, Go tests/lint, mise verify.
4. Expand TUI: add bulk stow, filter by status, integrate with mise.
5. Document all stow packages in README (neovim, ruby, scripts).

