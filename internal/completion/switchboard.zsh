#compdef switchboard swb
# zsh completion for switchboard and swb
#
# It asks the program itself for the values (switchboard __complete WORDS...), so sessions, teams,
# guests and hosts are the ones of this moment. Nothing on the command line is ever evaluated: a
# $(command) in it does not run on Tab.

_switchboard() {
    emulate -L zsh
    setopt extended_glob
    local program word line value text cur=$PREFIX
    local -i i directive=0
    local -a args values shown open open_shown hints

    # What follows "new NAME --" is a command line of its own.
    if [[ ${words[2]} == new ]]; then
        i=${words[(ie)--]}
        if (( i > 2 && i < CURRENT )); then
            shift i words
            (( CURRENT -= i ))
            _normal
            return
        fi
    fi

    for word in "${(@)words[2,CURRENT-1]}"; do
        args+=("${(Q)word}")
    done
    # Inside an open quote, zsh hands over the word without it.
    [[ -z ${compstate[quote]} ]] && cur=${(Q)cur}
    args+=("$cur")

    # An alias or a function cannot be asked, the program can.
    program=${(Q)words[1]}
    program=${program/#\~\//$HOME/}
    whence -p -- "$program" >/dev/null || program=switchboard

    for line in "${(@f)$("$program" __complete "${(@)args}" 2>/dev/null)}"; do
        case $line in
        :[0-9]##) directive=${line#:} ;;
        '_activeHelp_ '*) hints+=("${line#_activeHelp_ }") ;;
        ?*)
            value=${line%%$'\t'*} text=
            [[ $line == *$'\t'* ]] && text=${line#*$'\t'}
            # A host or a variable goes on after its last character, without a space.
            if [[ $value == *[:=/] ]] || (( directive & 2 )); then
                open+=("$value")
                open_shown+=("$value${text:+  -- $text}")
            else
                values+=("$value")
                shown+=("$value"$'\t'"$text")
            fi
            ;;
        esac
    done

    # With --flag=value, the program answers with values only.
    [[ $PREFIX == -*=* ]] && compset -P 1 '*='

    if (( directive & 8 )); then
        _files -g "*.${values[1]}"
        return
    elif (( directive & 16 )); then
        _files -/
        return
    fi

    # Line the descriptions up.
    local -i longest=0 room
    for value in "${(@)values}"; do
        (( ${#value} > longest )) && longest=${#value}
    done
    (( room = COLUMNS - longest - 6 ))
    for (( i = 1; i <= $#shown; i++ )); do
        text=${shown[i]#*$'\t'}
        if [[ -n $text ]] && (( room > 8 )); then
            shown[i]="${(r:longest:)values[i]}  -- ${text[1,room]}"
        else
            shown[i]=${values[i]}
        fi
    done

    local -i ret=1
    (( $#values )) && compadd -l -V switchboard -d shown -a values && ret=0
    (( $#open )) && compadd -l -V switchboard-open -S '' -d open_shown -a open && ret=0
    if (( ret && $#values + $#open )); then
        # Values that match in the middle of the word replace it if there is one, and are listed
        # if there are several.
        (( $#values )) && compadd -U -l -V switchboard -d shown -a values && ret=0
        (( $#open )) && compadd -U -l -V switchboard-open -S '' -d open_shown -a open && ret=0
        if (( $#values + $#open > 1 )); then
            compstate[insert]=
            compstate[list]='list force'
        fi
    fi
    if (( ret && ! (directive & 4) )); then
        _files && ret=0
    fi
    if (( ret && $#hints )); then
        for text in "${(@)hints}"; do
            _message -r "$text"
        done
    fi
    return ret
}

if [[ ${funcstack[1]} == _switchboard ]]; then
    # Loaded from $fpath on the first Tab.
    _switchboard "$@"
else
    # Read by .zshrc.
    (( $+functions[compdef] )) || { autoload -Uz compinit && compinit -i }
    compdef _switchboard switchboard swb
fi
