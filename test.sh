#!/usr/bin/env bash

# Log the arguments received from your shell
printf 'argc=%d command=%q partial=%q previous=%q\n' \
    "$#" "$1" "$2" "$3" >> completion.log

# Validate the argument count and command
[[ $# == 3 && $1 == test ]] || exit 0

# Return candidates based on the completion context
case "$3:$2" in
    remote:set)
        echo "set-url"
        ;;
    remote:)
        echo "add"
        ;;
    :st)
        echo "status"
        ;;
    :)
        echo "remote"
        ;;
esac