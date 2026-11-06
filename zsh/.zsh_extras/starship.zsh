# starship.zsh - fast prompt (replaces Prezto prompt)
# https://starship.rs

if (( $+commands[starship] )); then
  eval "$(starship init zsh)"
fi
