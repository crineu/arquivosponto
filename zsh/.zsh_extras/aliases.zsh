# Common ls aliases using eza (modern replacement for ls)
# https://github.com/eza-community/eza

alias ls='eza --icons --group-directories-first'
alias ll='eza -l --icons --group-directories-first'
alias la='eza -la --icons --group-directories-first'
alias lh='eza -lh --icons --group-directories-first'
alias lt='eza --tree --icons --level=2'
alias l='eza -1 --icons'

# Other useful
alias ..='cd ..'
alias ...='cd ../..'
alias cat='bat'
alias ping='ping -c 4'
