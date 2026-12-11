# Tide Pool Survey

## AI

Same deal as the refactor sessions: try it yourself first. Puzzles have a right answer, so the temptation to ask for it is bigger — but the point is getting faster at reaching for the right part of Go on your own. Bring your solution back for a review once both parts pass (or you're stuck).

## Setup

This is a standalone Go module with its own go.mod, independent of every other exercise in this repo. `cd` into this directory before running anything.

## Running

* `go test -run Part1 -v` — the example tests, plus your answer for `input.txt`. The input test checks your answer against a hash, so the right answer isn't written anywhere in this folder.
* Your input may end with a trailing newline.

## The Puzzle

You're a volunteer helping a marine biology intern log a tide pool survey. Every low tide, the intern walks the rocks with a clipboard and scribbles down what's living in each numbered pool before the water comes back in. The notebook pages get handed off for typing up later — which today is you.

Each line of the notebook describes one pool, in the form `pool-<number>: <sightings>`, where `<number>` is the pool's number (no two lines share a number) and `<sightings>` is a comma-separated list of counts: `<count> <species>`. A count is always a whole number, `0` or more — a `0` means the intern looked for that species in that pool and found none, which is still worth recording. A species name is always one or more lowercase words (like `crabs` or `hermit crabs`).

The intern's handwriting (and the clipboard's weather-beaten state) means the spacing is never quite consistent — extra spaces can show up around the colon, around a comma, or between a count and its species — and some lines end with a trailing comma where she started a new sighting and thought better of it. Blank lines (or lines that are just whitespace, where a page got smudged) separate pages and don't mean anything. None of that changes what was actually counted.

Sometimes the intern recounts a species partway down the same pool's line (a wave startled her, or she wanted to double check) — when the same species shows up more than once on one pool's line, its counts add together as a single sighting for that pool.

### Example

```
pool-1: 3 anemones, 12 barnacles

pool-2: 5 anemones, 2 anemones, 7 barnacles, 1 crabs

pool-3: 0 crabs, 9 barnacles
```

Pool 1 has 3 anemones and 12 barnacles. Pool 2's two anemone sightings combine into one count of 7, plus 7 barnacles and 1 crab. Pool 3 has 0 crabs (still a sighting) and 9 barnacles.

Adding up every count, across every pool and every species: 3 + 12 + 5 + 2 + 7 + 1 + 0 + 9 = **39**.

### Part 1

What is the total number of individual creatures counted across the whole survey — the sum of every count, across every pool and every species?

## Part 2

Part 2 is in `PART2.md`. Don't open it, `tidepoolsurvey_part2.go`, or `tidepoolsurvey_part2_test.go` until `TestInputPart1` passes. Like Advent of Code, Part 2 twists Part 1, and part of the exercise is seeing how well your Part 1 code bends.

## Definition of done

* `go test ./...` passes — both parts, examples and input.

## If you get stuck

* Think about what you need to know per pool and per species before you can answer anything, and pick the shape that holds both without fighting you.
* The messiness is all in splitting the line apart cleanly — once a pool's sightings are three clean, trimmed pieces (pool number, count, species), the arithmetic takes care of itself.

## When you're ready for a review

There's no solution checked in. Once both parts pass (or you're stuck), bring your code to Claude and ask for a review of this puzzle. Claude will read this README, PART2.md, and progress.jsonl, then walk through: your approach → anything fragile or slow → a more idiomatic Go version of the trickiest part → the language feature behind it → one thing to remember. It'll also update progress.jsonl with what it saw.
