# AGENTS.md

## Overview

Personal dotfiles repository managed with **GNU Stow**. Each top-level directory (e.g. `zsh/`, `mise/`, `gitconfig/`) is a Stow package. Run `stow <package>` to symlink configs from the package to `~/$HOME`.

Includes:
- Zsh + vendored Prezto customizations with extras (fasd fully removed)
- Mise for tool version management (lazygit, neovim, zellij, eza, fd, bat, ripgrep, lazydocker, claude-code, crush, fzf, zoxide, go, node, ruby, rust, etc.)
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
- **Keys**: ↑↓ select, `i`/`Enter`/`p` = preview/dry-stow, `a` = apply stow, `d` = dry-remove, `x` = remove, `r` = restow, `esc` = clear status, `q` = quit.
- Status panel shows stow command output.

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

### Zsh/Prezto

```bash
stow zsh
chsh -s /usr/bin/zsh
```
- `*.zsh` in `~/.zsh_extras/` auto-sourced (zoxide.zsh, mise.zsh, docker.zsh etc.).
- `_*` files used as completions (mise, zellij, neovim, ruby, docker).
- Neovim: sets EDITOR/VISUAL=nvim via neovim/.zsh_extras/neovim.zsh
- Ruby: bundle/rails completions.
- **zoxide**: default command `z <query>` (replaces fasd; `zi` for fzf interactive). zoxide.zsh cleans old fasd cache, inits with `zoxide init zsh`. fzf added to mise. Fasd module removed from pmodule list in dot-zpreztorc (cache cleaned on shell start).

## Code Patterns

- **Go (_tui/)**: Bubble Tea TUI (Charmbracelet). 
  - `main.go`: Model with list, key handling (a/x/i/d/r), itemDelegate for status-colored rendering with emojis.
  - `status.go`: Status type (NotInstalled=❌, Outdated=⚠️, Installed=✅), methods.
  - `stow.go`: StowAdd/Dry/Rem/Restow funcs (exec stow -n or real), CalculateStatus() inspects symlinks for dot-*/.config/* and ~/bin/*, recursive walk for nested.
  - `styles.go`: Lipgloss with Charm colors (primary green #22C36B, warning orange, muted).
  - `folders.go/home_finder.go`: Discover stow packages.
  - Tests: comprehensive with temp dirs for stow simulation.
  - Keymap expanded beyond old s/d/r/c.

- **Configs**:
  | Format | Examples |
  |--------|----------|
  | TOML   | mise/.config/mise/config.toml |
  | Lua    | wezterm/dot-wezterm.lua |
  | KDL    | zellij/.config/zellij/config.kdl + layouts/default.kdl |
  | JSON   | vscode/.config/Code/User/{settings,keybindings}.json |
  | INI    | gitconfig/dot-gitconfig + commit-template |

- **Zsh**: Prezto modules (git, ruby, prompt, directory, utility, etc.) + overrides in `zsh/`, `.zsh_extras/` for zoxide (`z`/`zi`), docker, mise, zellij, neovim. Git aliases in gitconfig. Fasd module fully removed (no load + cache cleanup).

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
- Minor: stow.go has linter suggestion for CutPrefix (not fixed per task).

## Memory for Agents

- Build: `cd _tui && ./build.sh` (static tui binary)
- Run: `./tui` (or `go run _tui/main.go`)
- Test: `cd _tui && go test ./...`
- Lint: `golangci-lint run`
- Stow: prefer TUI; `stow <pkg>`; dry-run with `-n -v=2`
- Mise: `mise use --global ...@latest`; config.toml has full list incl. AI tools (claude-code, crush)

**Only document observed facts. Updated from codebase scan (post TUI refactor, 2026).**

## Recommended Improvements (Linux-only)

1. Migrate Prezto to lighter alternative (zinit/starship) for faster shell; port customs to zsh_extras.
2. Add via mise: `starship`, `direnv` (zoxide + fzf already included).
3. Add GitHub Actions CI: test stow dry-runs across packages, Go tests/lint, mise verify.
4. Expand TUI: add bulk stow, filter by status, integrate with mise.
5. Document all stow packages in README (neovim, ruby, scripts).

