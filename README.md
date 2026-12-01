# Advent of Code 2026

Solutions to [Advent of Code 2026](https://adventofcode.com/2026) in Go.

## Layout

```
.skel/              template for a new day
dayNN/
  main.go           part1, part2, and main
  main_test.go      tests against the puzzle examples
  puzzle.txt        personal puzzle input (not committed)
  puzzle_test.txt   example input from the puzzle text
internal/aoctest/   shared table-test helper
```

Each `dayNN/` directory is its own `package main`, so every day builds and runs on its own. Inputs are embedded with `//go:embed`, so commands work from the repo root.

## Starting a new day

```bash
cp -r .skel day02
```

Then:

1. Save your puzzle input to `day02/puzzle.txt`.
2. Paste the example input from the puzzle text into `puzzle_test.txt`.
3. Set the expected example answers in `main_test.go`.

If part 2 uses a different example, add another embedded file and point that test case at it.

## Running

```bash
go run ./day01          # solve with puzzle.txt
go test ./day01         # check against the examples
go test ./day...        # test every day
```

Rerun tests on save (requires `entr`):

```bash
while true; do
  find . -name '*.go' -o -name '*.txt' | entr -cd go test ./day...
done
```

## Inputs

`puzzle.txt` is gitignored. A fresh clone will not build a day until you add its `puzzle.txt`, because `//go:embed` requires the file to exist at build time.
