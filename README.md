Meus arquivos ponto – famosos _dotfiles_

# :rocket: Instalação

Pré-requisitos:
* [Git](https://git-scm.com/)
* [GNU Stow](https://www.gnu.org/software/stow/)

```bash
git clone https://github.com/crineu/arquivosponto.git ~/arquivosponto
cd ~/arquivosponto
```

**Recomendado: use o TUI para gerenciar os pacotes Stow**

```bash
cd _tui && ./build.sh && cd ..
./tui
```

Ou manualmente:

```bash
stow mise
stow zsh
chsh -s /usr/bin/zsh
stow wezterm
stow gitconfig
stow zellij
stow neovim
stow vscode
stow ruby
stow scripts
```

Veja `ATALHOS.md` para atalhos rápidos.

---

# Lista de ferramentas recomendadas

## :hammer: Mise-en-place https://mise.jdx.dev/

```bash
curl https://mise.run | sh
stow mise
mise use --global [plugin]@[version]
mise user --global [ruby zellij lazygit neovim ripgrep bat]@latest
```


## :hammer: WezTerm https://wezfurlong.org/wezterm/

```bash
stow wezterm
```

Config em `~/.wezterm.lua`.


## :hammer: ZSH

* Install [Z Shell](http://zsh.sourceforge.net/Doc/Release/Introduction.html)

```bash
stow zsh
chsh -s /usr/bin/zsh
```

* Prompt com git, aliases, zmv.
* `z <dir>` para navegação inteligente (zoxide substitui fasd; `zi` interativo com fzf agora instalado).
* Arquivos `*.zsh` em `~/.zsh_extras/` são auto-sourced (zoxide.zsh limpa cache do fasd, mise.zsh etc.).
* Arquivos `_*` viram completions (mise, zellij, ruby, docker etc.).
* Neovim e outros via extras.

**Ordem de inicialização**: .zshenv → .zprofile → .zshrc → .zlogin (ver detalhes no README antigo).

## :hammer: NeoVim

```bash
stow neovim
```

Define `EDITOR=nvim` e `VISUAL=nvim` via `neovim/.zsh_extras/neovim.zsh`.


### Ordem de inicialização dos arquivos:

* `.zshenv`: invocado sempre; deve ser conciso e meramente inicializar as variáveis necessárias;
* `.zlogin`: carregado em _login shells_ após `.zshrc`; compila _zcompdump_ em segundo plano pois é processo lento e feito 1x / login;
* `.zprofile` : similar a `.zlogin` mas carregado antes de `.zshrc` (`.zprofile` e  `.zshrc` são ignorados em _non-login non-interactive shells - so I learned a trick from Prezto that declares environment variables in _.zprofile_ and uses .zshenv_ to source _.zprofile_ (e.g. .zprofile and .zshenv). This way, non-login non-interactive shells will receive proper variable initialisations).
* `.zshrc`: carregado em _interactive shells_; contém a parte principal das configurações do ZSH.
## :hammer: Scripts (~/bin)

```bash
stow scripts
```

Scripts úteis em `scripts/bin/`:
- docker_mysql8.sh
- docker_host_pg17.sh / pg11.sh (Postgres com network host)
- speed_shell (testa performance de shell)

## :hammer: Zellij (substituto do tmux)

```bash
stow zellij
```

Config em `~/.config/zellij/config.kdl` + layouts.

## :hammer: Gitconfig

```bash
stow gitconfig
git config -l --show-origin
```

* `~/.gitconfig` configurações, definição de arquivos padrão e aliases:
  - `gba`, `gbb`: branchs e conexões remotas;
  - `gst`, `gsc`: git status, git commit
  - `glg`, `gld`, `glb`, `glc` - distintos tipos de log
* `~/.gitconfig.user` crie esse arquivo para configurações pessoais
* `~/.gitconfig.commit-template.txt` como o nome indica
* `~/.gitignore` para ignores file



## :hammer: VS Code

```bash
stow vscode
```

* `~/.config/Code - OSS/User/settings.json`
* `~/.config/Code - OSS/User/keybindings.json`

## :hammer: Ruby

```bash
stow ruby
```

* `~/.gemrc`
* Completions zsh para bundle/rails.

---

# :volcano: Remoção completa

Use o TUI (tecla `x`) ou:

```bash
cd ~/arquivosponto
for folder in */ ; do
  stow -D -n "$folder"  # primeiro dry-run
done
# Depois remova sem -n se OK
cd ..
rm -rf arquivosponto
```

---

# Ferramentas Legadas

## :hammer: ASDF → substituído por **Mise**

## :hammer: Tmux → substituído por **Zellij**

## :hammer: Vim → substituído por **NeoVim**

(Ver seções acima para configs atuais. Plugins legados como NERDTree não são mais usados.)

---

**Dica**: Sempre teste com dry-run no TUI (`i` ou `d`) ou `stow -n` antes de aplicar mudanças. Commit usando aliases do gitconfig.

Atualizado com informações do codebase (TUI refactor, mise tools expandidos, scripts docker, neovim).
