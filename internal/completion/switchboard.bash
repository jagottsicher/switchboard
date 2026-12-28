# bash completion for switchboard and swb                                  -*- shell-script -*-
#
# It asks the program itself for the values (switchboard __complete WORDS...), so sessions, teams,
# guests and hosts are the ones of this moment. It needs no other package, not even
# bash-completion, and works from bash 3.2, the bash of macOS, on.
#
# Nothing on the command line is ever evaluated: a $(command) in it does not run on Tab.

# __switchboard_split takes the command line up to the cursor apart. It sets
#   __sb_words  the words of the last command, without their quotes; the last one is unfinished
#   __sb_head   the start of the last word that readline keeps: up to the last character it
#               breaks words at, or up to the open quote
#   __sb_quote  the quote that is still open, if any
__switchboard_split()
{
    local line=$1 n=${#1} i c word= started= quote= head=
    __sb_words=()
    for ((i = 0; i < n; i++)); do
        c=${line:i:1}
        if [[ $quote == "'" ]]; then
            if [[ $c == "'" ]]; then quote=; else word+=$c; fi
            continue
        fi
        if [[ $quote == '"' ]]; then
            if [[ $c == '"' ]]; then
                quote=
            elif [[ $c == \\ && ${line:i+1:1} == [\\\"\$\`] ]]; then
                i=$((i + 1))
                word+=${line:i:1}
            else
                word+=$c
            fi
            continue
        fi
        case $c in
        \\)
            i=$((i + 1))
            word+=${line:i:1}
            started=1
            ;;
        \' | \")
            quote=$c head=$word started=1
            ;;
        ' ' | $'\t')
            [[ -n $started ]] && __sb_words+=("$word")
            word= head= started=
            ;;
        ';' | '|' | '&' | '(' | $'\n')
            # Another command starts here.
            __sb_words=() word= head= started=
            ;;
        *)
            # Of the characters words break at, readline replaces @ and $ along with the word.
            [[ $c == [@\$] && $COMP_WORDBREAKS == *"$c"* ]] && head=$word
            word+=$c started=1
            [[ $c != [@\$] && $COMP_WORDBREAKS == *"$c"* ]] && head=$word
            ;;
        esac
    done
    __sb_words+=("$word")
    __sb_head=$head __sb_quote=$quote
}

# __switchboard_escape sets __sb_escaped to $1 as it has to stand on the command line.
__switchboard_escape()
{
    local v=$1 bs='\' q="'"
    if [[ $__sb_quote == '"' ]]; then
        v=${v//"$bs"/$bs$bs}
        v=${v//\"/$bs\"}
        v=${v//\$/$bs\$}
        v=${v//\`/$bs\`}
    elif [[ $__sb_quote == "'" ]]; then
        v=${v//$q/$q$bs$q$q}
    elif [[ -n $v ]]; then
        printf -v v %q "$v"
    fi
    __sb_escaped=$v
}

# __switchboard_common sets __sb_common to what all arguments start with.
__switchboard_common()
{
    local v
    __sb_common=$1
    for v; do
        while [[ ${v:0:${#__sb_common}} != "$__sb_common" ]]; do
            __sb_common=${__sb_common%?}
        done
    done
}

# __switchboard_opt sets options of the running completion, where bash can (from version 4 on).
__switchboard_opt()
{
    type compopt >/dev/null 2>&1 && compopt "$@" 2>/dev/null
}

# __switchboard_files offers files; bash 3.2 cannot switch its own completion of files on and
# off, so there it is done by hand. $1 is an option of compgen, $2 what to keep.
__switchboard_files()
{
    local f typed=$1 kind=$2 ext=$3 dir
    __switchboard_opt -o filenames
    while IFS= read -r f; do
        [[ -n $ext && ! -d $f && $f != *."$ext" ]] && continue
        if ! type compopt >/dev/null 2>&1; then
            [[ -d $f ]] && f+=/
            __switchboard_escape "$f"
            f=$__sb_escaped
        fi
        COMPREPLY+=("$f")
    done < <(compgen "$kind" -- "$typed")
}

__switchboard_complete()
{
    COMPREPLY=()
    local __sb_words __sb_head __sb_quote __sb_escaped __sb_common
    __switchboard_split "${COMP_LINE:0:COMP_POINT}"

    # Leave out what stands in front of the command, such as VARIABLE=value or sudo.
    while ((${#__sb_words[@]} > 1)) && [[ ${__sb_words[0]} != "$1" && ${__sb_words[0]##*/} != "${1##*/}" ]]; do
        __sb_words=("${__sb_words[@]:1}")
    done
    ((${#__sb_words[@]} > 1)) || return 0
    local last=$((${#__sb_words[@]} - 1)) i
    local cur=${__sb_words[last]}

    # What follows "new NAME --" is a command line of its own.
    if [[ ${__sb_words[1]} == new ]]; then
        for ((i = 2; i < last; i++)); do
            [[ ${__sb_words[i]} == -- ]] || continue
            for ((i = 0; i < ${#COMP_WORDS[@]}; i++)); do
                [[ ${COMP_WORDS[i]} == -- ]] && break
            done
            if ((i + 1 < COMP_CWORD)) && declare -F _comp_command_offset >/dev/null; then
                _comp_command_offset $((i + 1))
            elif ((i + 1 < COMP_CWORD)) && declare -F _command_offset >/dev/null; then
                _command_offset $((i + 1))
            elif ((i + 1 >= COMP_CWORD)) && [[ $cur != */* ]]; then
                COMPREPLY=($(compgen -c -- "$cur" | sort -u))
            else
                __switchboard_files "${cur#"$__sb_head"}" -f
            fi
            return 0
        done
    fi

    # An alias or a function cannot be asked, the program can.
    local program=${__sb_words[0]}
    [[ $program == '~/'* ]] && program=$HOME/${program#'~/'}
    type -P "$program" >/dev/null 2>&1 || program=switchboard

    # With --flag=value, the program answers with values only.
    local flag=
    [[ $cur == -*=* ]] && flag=${cur%%=*}=

    local line directive=0 longest=0
    local values=() texts=() hints=()
    while IFS= read -r line; do
        case $line in
        :[0-9]*) directive=${line#:} ;;
        '_activeHelp_ '*) hints+=("${line#_activeHelp_ }") ;;
        ?*)
            local value=$flag${line%%$'\t'*} text=
            [[ $line == *$'\t'* ]] && text=${line#*$'\t'}
            # Readline replaces only what follows the head, so the value must start with it.
            [[ ${value:0:${#__sb_head}} == "$__sb_head" ]] || continue
            value=${value:${#__sb_head}}
            values+=("$value")
            texts+=("$text")
            ((${#value} > longest)) && longest=${#value}
            ;;
        esac
    done < <("$program" __complete "${__sb_words[@]:1}" 2>/dev/null)

    local typed=${cur:${#__sb_head}} count=${#values[@]}
    if ((directive & 8)); then
        # The value is the extension of the files to offer.
        __switchboard_files "$typed" -f "${values[0]}"
        return 0
    elif ((directive & 16)); then
        __switchboard_files "$typed" -d
        return 0
    elif ((count == 0 && !(directive & 4))); then
        # With an open quote or without compopt, too, readline completes files on its own if the
        # function offers nothing.
        __switchboard_opt -o default || __switchboard_files "$typed" -f
        return 0
    fi

    if ((count == 1)); then
        __switchboard_escape "${values[0]}"
        COMPREPLY=("$__sb_escaped")
        # A host or a variable goes on after its last character.
        if [[ ${values[0]} == *[:=/] ]] || ((directive & 2)); then
            __switchboard_opt -o nospace
        fi
        return 0
    fi

    # COMP_TYPE tells what for: 9 is Tab, 63 the list after a second Tab, 33 and 64 a list at
    # once, 37 and 42 one value after the other into the line. bash 3.2 does not tell.
    if ((count == 0)); then
        # Hints are only shown. The blank next to them keeps readline from inserting any.
        [[ $COMP_TYPE == 37 || $COMP_TYPE == 42 || ${#hints[@]} == 0 ]] && return 0
        COMPREPLY=("${hints[@]}" ' ')
        return 0
    fi
    __switchboard_opt -o nosort
    local escaped=() plain=1
    for ((i = 0; i < count; i++)); do
        __switchboard_escape "${values[i]}"
        escaped+=("$__sb_escaped")
        [[ $__sb_escaped == "${values[i]}" ]] || plain=
    done
    __switchboard_common "${escaped[@]}"
    __switchboard_escape "$typed"
    local described=
    case ${COMP_TYPE:-33} in
    63) described=1 ;;
    33 | 64) [[ -n $plain && $__sb_common == "$__sb_escaped" ]] && described=1 ;;
    esac
    if [[ -z $described ]]; then
        COMPREPLY=("${escaped[@]}")
        # Values may match in the middle of the word. If what they have in common lost what was
        # typed, a blank keeps readline from putting it into the line.
        if [[ $COMP_TYPE != 37 && $COMP_TYPE != 42 && $__sb_common != *"$__sb_escaped"* ]]; then
            COMPREPLY+=(' ')
        fi
        return 0
    fi
    local room=$((${COLUMNS:-80} - longest - 5)) pad
    for ((i = 0; i < count; i++)); do
        line=${values[i]}
        if [[ -n ${texts[i]} ]] && ((room > 8)); then
            printf -v pad '%*s' $((longest - ${#line})) ''
            line+="$pad  (${texts[i]:0:room})"
        fi
        COMPREPLY+=("$line")
    done
}

complete -F __switchboard_complete switchboard swb
