#!/bin/bash

# Source .env file if it exists
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

case "$1" in
    "build")
        echo "Building musicgen MCP server..."
        go build -o bin/musicgen ./cmd
        ;;

    "test")
        go test ./pkg/...
        ;;

    "models")
        go run ./cmd -list
        ;;

    "generate")
        # ./run.sh generate "<prompt>" <output_folder> [model] [extra flags...]
        # extra flags: -instrumental, -duration 90, -lyrics "...", -images a.png,b.jpg, -name intro
        if [ -z "$3" ]; then
            echo "Usage: ./run.sh generate \"<prompt>\" <output_folder> [model] [-instrumental] [-duration N] [-lyrics \"...\"] [-images a.png,b.jpg] [-name file]"
            exit 1
        fi
        prompt="$2"; out="$3"; shift 3
        model=()
        if [ -n "$1" ] && [ "${1#-}" = "$1" ]; then model=(-model "$1"); shift; fi
        go run ./cmd -g "$prompt" -o "$out" "${model[@]}" "$@"
        ;;

    "run")
        echo "Running musicgen MCP server..."
        go run ./cmd
        ;;

    *)
        echo "Usage: $0 {build|test|models|generate|run}"
        exit 1
        ;;
esac
