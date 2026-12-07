# go-exercises

Solo, async Go practice. Three mornings a week (Mon/Wed/Fri, ~8am ET) a scheduled Claude session drops a new exercise here:

- **Monday and Wednesday: refactor sessions.** A flawed-but-realistic piece of backend-shaped Go code to refactor, plus a Breaking Point test that tells you when you're done.
- **Friday: puzzle sessions.** An Advent of Code–style problem with a story, an example, a generated input, and two parts, solved from scratch to build fluency with Go itself.

You work through it on your own. When you're ready, you bring your attempt to Claude for a review.

## How a refactor session works

1. A new dated folder shows up: `{yyyy-mm-dd}_{ExerciseName}/`.
2. Read its README. It describes the problem but never names the underlying pattern; finding that is up to you.
3. `cd` into the folder and run `go test ./...`. The tests pass against the flawed code. Refactor while keeping them green (update the seam helper at the top of the test file if your API changes).
4. Then delete the `t.Skip` line in `TestBreakingPoint` and make the new requirement pass. When everything is green, you're done. If that last step was small, your refactor did its job.

## How a puzzle session works

1. Read the README's story, example, and Part 1.
2. Implement `Part1`. `go test -run Part1 -v` checks the examples and your answer for `input.txt` (against a hash, so the answer isn't in the repo).
3. Once that passes, open `PART2.md` and do Part 2.

## Reviews

There's no solution checked in anywhere in this repo, on purpose. When you're done (or stuck), open a chat with Claude, paste or describe your solution, and ask for a review of that exercise. Claude reads the exercise, the original code, and `progress.jsonl`, walks through what it found, and updates `progress.jsonl` with the outcome.

## Files

- **EXERCISE_SPEC.md** is the full generation spec: both rotations, difficulty progression, and the file and README formats. Edit it any time you want to change how exercises get generated; the scheduled task reads it fresh every run.
- **progress.jsonl** has one line per exercise: kind, topic, difficulty, status, and what the review found. It's what makes topic and difficulty selection adaptive instead of a fixed schedule.
- **`{date}_{ExerciseName}/`** is one exercise, each a standalone Go module.

## Requirements

- [Go](https://go.dev/dl/) installed and on your `PATH`
