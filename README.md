# Advent of Code

My [Advent of Code](https://adventofcode.com/) solutions in Go.

Solutions are grouped by year and day. Each day is a self-contained Go module
(no shared packages), so every folder can be built, run, and copied on its own.

```
.
├── 2025
│   ├── Day 1
│   │   ├── go.mod        # standalone module (module Day-1)
│   │   ├── main.go       # solution
│   │   ├── sample.txt    # example input from the puzzle statement
│   │   └── tests.txt     # real puzzle input
│   ├── Day 2
│   └── ...
└── 2026
    └── Day 1
```

Each `main.go` solves the day and prints its answer(s). Output wording varies a
little from day to day (each solution was written independently), for example:

```
$ go run . samples.txt
Part1 answer: 186276
Part2 answer: 193050
```

## Requirements

- [Go](https://go.dev/dl/) (each day pins its own minimum version in `go.mod`)
- Exception: 2025 Day 10 also uses the
  [`golp`](https://github.com/draffensperger/golp) LP solver, which needs the
  native `lp_solve` C library (`lp_lib.h`) and `CGO_ENABLED=1`. On Debian/Ubuntu:
  `sudo apt install liblpsolve55-dev`. The other days are pure Go with no
  third-party dependencies.

## Running a solution

Every day is its own module, so run it from inside the day's folder.

```bash
cd "2025/Day 1"
go run .
```

The 2025 solutions read the real input (`tests.txt`) directly.

The 2026 solutions take the input file as an argument, so the sample and real
input can be used interchangeably:

```bash
cd "2026/Day 1"
go run . samples.txt   # example input
go run . tests.txt     # real input
```

The repo root is deliberately not a Go module, so `cd` into the day's folder
first — paths like `go run ./2026/"Day 1"` do not work from the root. To produce a
binary instead of running directly:

```bash
cd "2026/Day 1"
go build -o /tmp/day1 . && /tmp/day1 tests.txt
```

## Input files

- `sample.txt` / `samples.txt` — the example input given in the puzzle statement,
  handy for checking an answer before spending the real input.
- `tests.txt` — the real puzzle input (inputs are personal and differ per user).

## Progress

| Year | Days solved |
| ---- | ----------- |
| 2025 | 12 (Days 1–12) |
| 2026 | 1 (Day 1, in progress) |

## License

Released under the [MIT License](LICENSE).