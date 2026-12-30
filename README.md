# aoc26: Advent of Code 2026 speedrun (Go)

```sh
./aoc day        # next day: scaffold dayNN/, fetch input + example, open puzzle,
                 # and open a Rex tab: nvim | live watcher / submit shell
./aoc s1         # submit part 1 (runs the solution and submits its output)
./aoc s2         # submit part 2
```

Other commands: `./aoc` prints them all (`get`, `run [-e] [-p P]`, `ex`, `watch`, `open`).
The day number is optional and defaults to the latest `dayNN/`.

## Setup
Put your adventofcode.com `session` cookie in `.session` (gitignored), or export `AOC_SESSION`.

## Writing a day
`dayNN/main.go` is self-contained: fill in `part1` / `part2`. A part that returns `nil` is skipped.
Print debug output to stderr, so it never ends up in a submitted answer.

## Notes
- If part 2 has its own example, it is saved as `example2.txt`, and `ex`/`watch` use it for part 2.
- Each answer you submit is logged in `dayNN/.submissions`, so the same wrong answer is never sent twice.
- `get` starts a per-day timer; `watch` and correct answers show the elapsed time.
- Inputs and examples are gitignored, as AoC asks.
