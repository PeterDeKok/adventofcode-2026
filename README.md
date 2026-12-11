# Advent of Code 2026

Archive of my puzzle solutions for  [Advent of Code 2026](https://adventofcode.com/2026), run with the [aoc runner](https://github.com/PeterDeKok/adventofcode-runner-2026).

**No puzzle text, inputs or answers in this repo.** The runner fetches and
keeps them outside it; `.gitignore` allows only whitelisted source and config.

## Layout

- `aoc.toml`: how the runner builds and runs a day (see the comments in it).
- `dDD/main.go`: day DD, called as `dDD PART INPUT_PATH`. It prints the
  answer as the last line on stdout.
- `lib/`: shared helpers, if any.

## My take on LLM tools
The whole reason for me to solve these puzzles is the thrill of finding
a solution, preferably one that runs fast. Using an LLM for that is
uncomfortably close to copying someone else's solution.
I have used LLMs for scaffolding and the runner and also for cleaning up
the library code and shared helpers I have already written last year(s).

Having said that, if someone else wants to participate using an LLM and
they are honest about it, I have no problem with it.

## Use

Set `repo = "~/path/to/adventofcode-2026"` in `~/.config/aoc/profile.toml`,
or run `aoc` from inside this repo:

```sh
aoc run 1        # build d01, run the samples, then your input
aoc submit 1     # submit the latest answer (asks first)
```

## Stars and times

<!-- aoc:stats: written by aoc (aoc readme); edits between these markers are replaced -->
| Day | Stars | Part 1 | Part 2 |
|----:|:-----:|-------:|-------:|
| [1](https://adventofcode.com/2026/day/1) | ★★ | 96 µs | 99 µs |
| [2](https://adventofcode.com/2026/day/2) | ★★ | 23 µs | 8.3 µs |
| [3](https://adventofcode.com/2026/day/3) | ★★ | 386 µs | 7.3 ms |
| [4](https://adventofcode.com/2026/day/4) | ★★ | 541 µs | 6.3 ms |
| [5](https://adventofcode.com/2026/day/5) | ★★ | 47 µs | 4.4 ms |
| [6](https://adventofcode.com/2026/day/6) | ★★ | 1.8 ms | 1.9 ms |
| [7](https://adventofcode.com/2026/day/7) | ★★ | 258 µs | 6.0 ms |
| **Total** | **14**/24 | **3.2 ms** | **26 ms** |

Times: the solve call alone, timed inside the process by aoc's timing harness (no process start-up); median of 10 measured runs of the main solution on my input (`aoc bench`), each in its own fresh VM after 2 warmup calls there.
<!-- /aoc:stats -->
