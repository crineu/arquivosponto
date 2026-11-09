# starship.zsh - prompt (config: ~/.config/starship.toml via stow starship)

if (( $+commands[starship] )); then
  eval "$(starship init zsh)"
fi
