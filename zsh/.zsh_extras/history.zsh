# History (Ctrl+R is bound in .zshrc after mise puts fzf on PATH)

HISTSIZE=10000
SAVEHIST=10000
HISTFILE=~/.zsh_history

setopt SHARE_HISTORY
setopt EXTENDED_HISTORY
setopt HIST_FCNTL_LOCK
setopt HIST_EXPIRE_DUPS_FIRST
setopt HIST_IGNORE_ALL_DUPS
setopt HIST_IGNORE_SPACE
setopt HIST_REDUCE_BLANKS
setopt HIST_FIND_NO_DUPS

# Override fzf --zsh defaults (--height 40% --min-height 20+)
export FZF_CTRL_R_OPTS='--height 5 --min-height 5 --layout reverse --info inline'
