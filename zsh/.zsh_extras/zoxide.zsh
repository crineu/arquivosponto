# zoxide - smarter, faster directory jumper (replaces fasd)
# https://github.com/ajeetdsouza/zoxide
#
# Default command is `z`. Learns from `cd` history automatically.
# `zi <query>` for interactive fzf selector (fzf now installed via mise).
# `za` to add dir manually.

if (( $+commands[zoxide] )); then
  eval "$(zoxide init zsh)"
fi
