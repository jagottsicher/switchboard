# fish completion for switchboard and swb
#
# It asks the program itself for the values (switchboard __complete WORDS...), so sessions, teams,
# guests and hosts are the ones of this moment.

function __switchboard_complete
    set -l tokens (commandline -opc | string unescape)
    set -l raw (commandline -ct)
    set -l cur (string unescape -- $raw 2>/dev/null)
    # A quote that is still open cannot be unescaped.
    or set cur (string replace -r '^["\']' '' -- $raw)
    set -q cur[1]
    or set cur ''

    # What follows "new NAME --" is a command line of its own.
    if test "$tokens[2]" = new
        if set -l at (contains -i -- -- $tokens)
            set -e tokens[1..$at]
            complete -C (string join ' ' -- (string escape -- $tokens) $raw)
            return
        end
    end

    set -l program $tokens[1]
    command -q -- $program
    or set program switchboard
    set -e tokens[1]

    # With --flag=value, the program answers with values only.
    set -l flag (string match -r '^-[^=]*=' -- $cur)
    or set flag ''

    set -l lines ($program __complete $tokens $cur 2>/dev/null)
    set -l directive (string replace ':' '' -- $lines[-1])
    string match -qr '^[0-9]+$' -- "$directive"
    or return
    set -e lines[-1]
    # fish cannot show hints.
    set lines (string match -v '_activeHelp_ *' -- $lines)

    set -l file (string replace -- "$flag" '' $cur)
    if test (math "bitand($directive, 8)") -ne 0
        for f in (complete -C "'' $file")
            set -l path (string split -m 1 \t -- $f)[1]
            string match -qr "(/|\.$lines[1])\$" -- $path
            and echo $flag$path
        end
    else if test (math "bitand($directive, 16)") -ne 0
        for f in (__fish_complete_directories $file '')
            echo $flag$f
        end
    else if set -q lines[1]
        for line in $lines
            echo $flag$line
        end
    else if test (math "bitand($directive, 4)") -eq 0
        for f in (complete -C "'' $file")
            echo $flag$f
        end
    end
end

complete -c switchboard -e
complete -c switchboard -f -k -a '(__switchboard_complete)'
complete -c swb -e
complete -c swb -w switchboard
