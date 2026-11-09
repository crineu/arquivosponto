Meus arquivos ponto – famosos _dotfiles_

# :rocket: Instalação

Pré-requisitos:
* [Git](https://git-scm.com/)
* [GNU Stow](https://www.gnu.org/software/stow/)
* [Nerd Font](https://www.nerdfonts.com/) (ícones do Starship/eza)

```bash
git clone https://github.com/crineu/arquivosponto.git ~/arquivosponto
cd ~/arquivosponto
```

**Recomendado: TUI para gerenciar pacotes Stow**

```bash
cd _tui && ./build.sh && cd ..
./tui
```

Ou:

```bash
stow mise
stow zsh
stow starship
chsh -s /usr/bin/zsh
stow wezterm
stow gitconfig
stow zellij
stow neovim
stow vscode
stow ruby
stow scripts
```

Veja `ATALHOS.md`.

---

# Ferramentas

## :hammer: Mise https://mise.jdx.dev/

```bash
stow mise
mise install
mise ls
```

Config: `mise/.config/mise/config.toml` (starship, zoxide, fzf, eza, neovim, zellij, lazygit, go, node, ruby, rust, java, claude-code, crush, etc.). Ruby usa `.ruby-version`.

## :hammer: ZSH (sem Prezto)

```bash
stow zsh
stow starship
chsh -s /usr/bin/zsh
```

* Prompt **Starship** (preset Catppuccin Powerline, paleta `catppuccin_macchiato`)
* `z` / `zi` (zoxide + fzf)
* `ll` `la` `lh` `ls` via **eza**
* `Ctrl+R` fuzzy history (fzf)
* Extras em `~/.zsh_extras/` (aliases, starship, zoxide, history, mise, docker, zellij, neovim)

## :hammer: Starship

```bash
stow starship
```

Config: `starship/.config/starship.toml` → `~/.config/starship.toml`. Init em `zsh/.zsh_extras/starship.zsh` (sem path hardcoded).

## :hammer: WezTerm https://wezfurlong.org/wezterm/

```bash
stow wezterm
```

`~/.wezterm.lua`

## :hammer: NeoVim

```bash
stow neovim
```

`EDITOR`/`VISUAL=nvim` via `neovim/.zsh_extras/neovim.zsh`.

## :hammer: Scripts (~/bin)

```bash
stow scripts
```

- `docker_mysql8.sh`
- `docker_host_pg17.sh` / `docker_host_pg11.sh`
- `speed_shell`

## :hammer: Zellij

```bash
stow zellij
```

`~/.config/zellij/config.kdl` + layouts.

## :hammer: Gitconfig

```bash
stow gitconfig
git config -l --show-origin
```

Aliases (`gba`, `gst`, `glg`, …). Pessoal em `~/.gitconfig.user`.

## :hammer: VS Code

```bash
stow vscode
```

`~/.config/Code/User/{settings,keybindings}.json`

## :hammer: Ruby

```bash
stow ruby
```

`~/.gemrc` + completions bundle/rails.

---

# :volcano: Remoção

TUI tecla `x`, ou:

```bash
cd ~/arquivosponto
for folder in */ ; do
  stow -D -n "$folder"
done
```

---

# Legado

* ASDF → Mise
* Tmux → Zellij
* Vim → NeoVim
* fasd/`j` → zoxide (`z` / `zi`)
* Prezto → Zsh minimal + Starship

Preview sempre: TUI (`i`/`d`) ou `stow -n`.
