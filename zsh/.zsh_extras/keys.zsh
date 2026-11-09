# Line-editor keys (what Prezto's editor module used to provide)

WORDCHARS='*?_-.[]~&;!#$%^(){}<>'

autoload -Uz edit-command-line
zle -N edit-command-line
bindkey '^X^E' edit-command-line

# Ctrl+Left / Ctrl+Right — word (xterm/wezterm/tmux/rxvt)
bindkey '^[[1;5D' backward-word
bindkey '^[[1;5C' forward-word
bindkey '^[[5D'   backward-word
bindkey '^[[5C'   forward-word
bindkey '^[^[[D'  backward-word
bindkey '^[^[[C'  forward-word
bindkey '^[Od'    backward-word
bindkey '^[Oc'    forward-word

# Alt+Left / Alt+Right / Alt+b / Alt+f
bindkey '^[[1;3D' backward-word
bindkey '^[[1;3C' forward-word
bindkey '^[b'     backward-word
bindkey '^[f'     forward-word
bindkey '^[B'     backward-word
bindkey '^[F'     forward-word

# Home / End
bindkey '^[[H'    beginning-of-line
bindkey '^[[F'    end-of-line
bindkey '^[OH'    beginning-of-line
bindkey '^[OF'    end-of-line
bindkey '^[[1~'   beginning-of-line
bindkey '^[[4~'   end-of-line
bindkey '^[[7~'   beginning-of-line
bindkey '^[[8~'   end-of-line

# Delete / Backspace / Ctrl+Delete / Ctrl+Backspace
bindkey '^[[3~'   delete-char
bindkey '^?'      backward-delete-char
bindkey '^[[3;5~' kill-word
bindkey '^H'      backward-kill-word
bindkey '^W'      backward-kill-word

# Ctrl+Up / Ctrl+Down — history
bindkey '^[[1;5A' up-line-or-search
bindkey '^[[1;5B' down-line-or-search

# PageUp / PageDown
bindkey '^[[5~' beginning-of-buffer-or-history
bindkey '^[[6~' end-of-buffer-or-history
