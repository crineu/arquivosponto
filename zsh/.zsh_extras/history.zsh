# History configuration + Ctrl+R with fzf (better than default reverse-search)

# Better history
HISTSIZE=10000
SAVEHIST=10000
HISTFILE=~/.zsh_history
setopt HIST_IGNORE_DUPS
setopt HIST_IGNORE_SPACE
setopt HIST_REDUCE_BLANKS
setopt SHARE_HISTORY

# Ctrl+R with fzf for fuzzy history search (requires fzf)
if (( $+commands[fzf] )); then
  fzf-history-widget() {
    local selected
    selected=$(fc -l -n 1 | fzf --tac --query="$LBUFFER")
    if [[ -n "$selected" ]]; then
      LBUFFER="$selected"
      zle redisplay
    fi
  }
  zle -N fzf-history-widget
  bindkey '^R' fzf-history-widget
fi
