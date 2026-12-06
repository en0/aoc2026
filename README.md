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
internal/aoc/       shared helpers; parsers are methods on aoc.Input
internal/aoctest/   shared table-test helper
```

Each `dayNN/` directory is its own `package main`, so every day builds and runs on its own. Inputs are embedded with `//go:embed`, so commands work from the repo root.

## Starting a new day

```bash
make new-day DAY=day02
```

This copies `.skel/` to `day02/`. Then:

1. Save your puzzle input to `day02/puzzle.txt`.
2. Paste the example input from the puzzle text into `puzzle_test.txt`.
3. Set the expected example answers in `main_test.go`.

If part 2 uses a different example, add another embedded file and point that test case at it.

## Running

```bash
make run DAY=day01           # solve with puzzle.txt
make test DAY=day01          # check against the examples
make test                    # test every day
make watch-tests DAY=day01   # rerun tests on save (requires entr)
make watch-tests             # same, for every day
```

## Inputs

`puzzle.txt` is gitignored. A fresh clone will not build a day until you add its `puzzle.txt`, because `//go:embed` requires the file to exist at build time.

To get a fresh clone compiling, run:

```bash
make stub-inputs
```

This creates an empty `puzzle.txt` in every `dayNN/` directory that lacks one and leaves existing files alone. Replace the stubs with your real input before running a day.

## AI Usage Disclosure

Advent of Code is a personal programming challenge. The point is to solve each puzzle on my own. I don't search online for answers, and I don't ask AI for them either.

I use AI only for work that doesn't involve solving a puzzle:

- writing this README and the Makefile
- looking up Go idioms and language details, the way I would otherwise search the web
- write documentation comments

I don't use AI to:

- write or change any solution code, including library code
- suggest an approach, algorithm, or logic for a puzzle
