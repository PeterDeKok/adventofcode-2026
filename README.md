# Advent of Code 2026

Archive of my puzzle solutions for  [Advent of Code 2026](https://adventofcode.com/2026), run with the [aoc runner](https://github.com/PeterDeKok/adventofcode-runner-2026).

**No puzzle text, inputs or answers in this repo.** The runner fetches and
keeps them outside it; `.gitignore` allows only whitelisted source and config.

## Layout

- `aoc.toml`: how the runner builds and runs a day (see the comments in it).
- `dDD/main.go`: day DD, called as `dDD PART INPUT_PATH`. It prints the
  answer as the last line on stdout.
- `lib/`: shared helpers, if any.

## Use

Set `repo = "~/path/to/adventofcode-2026"` in `~/.config/aoc/profile.toml`,
or run `aoc` from inside this repo:

```sh
aoc run 1        # build d01, run the samples, then your input
aoc submit 1     # submit the latest answer (asks first)
```
