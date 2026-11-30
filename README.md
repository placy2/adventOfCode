# Advent of Code
## Solutions by Parker Lacy

My Go solutions for [Advent of Code](https://adventofcode.com).

## Layout
- `<year>/dayXX/`: one package per day, with `Part1`/`Part2` and a table test
  - `/scaffold` is a simple copyable stub for a given day
- `utils/`: shared helpers (input parsing, math, Set, Point, Grid, etc.)

## Running
Put your own puzzle input in `<year>/dayXX/testdata/input.txt` and the puzzle example in `example.txt`, then run:

```sh
go test -v ./<year>/dayXX
```

Inputs aren't committed, per AoC's request.