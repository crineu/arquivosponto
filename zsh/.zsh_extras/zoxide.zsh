# zoxide - smarter, faster directory jumper (replaces fasd)
# https://github.com/ajeetdsouza/zoxide
#
# Default command is `z`. Learns from `cd` history automatically.
# `zi <query>` for interactive fzf selector (fzf now installed via mise).
# `za` to add dir manually.

# Clean old fasd cache if present (to fully remove fasd module effects)
rm -f "${TMPDIR:-/tmp}/prezto-fasd-cache.$UID.zsh" 2>/dev/null || true

if (( $+commands[zoxide] )); then
  eval "$(zoxide init zsh)"
fi
