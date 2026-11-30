#!/bin/zsh
# watcher runner - only needs year below modified for future years
year=2026

# cd to the root dir of the repo
cd "$(dirname "$(go env GOMOD)")"

# Read single character from stdin
day_input=$1

# Validate if input is an integer 
if [[ "$day_input" =~ ^[0-9]+$ ]]; then
    # Run the corresponding day script, so if one digit, prefix with 0
    if [[ "$day_input" -lt 10 ]]; then
        day_input="0$day_input"
    fi
    script_path="./$year/day$day_input"
    if [[ -d "$script_path" ]]; then
        echo "Starting watch loop for day $day_input..."
        watchexec -c -r -e go,txt -w ./utils -w $script_path -- go test $script_path -count=1 -v -timeout 15s
    else
        echo "Directory for day $day_input at $script_path does not exist."
    fi
else
    echo "Invalid input: $day_input"
fi   