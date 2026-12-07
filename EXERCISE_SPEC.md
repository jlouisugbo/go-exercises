# Go Sessions — Generation Spec

This is the spec a scheduled Claude session follows to generate each exercise in this repo. If you (Joel) ever want to change how sessions are generated, edit this file — the scheduled task reads it fresh every run, so no other setup needs to change. Where this file and the scheduled task's own prompt disagree (for example, about which files an exercise contains), this file wins.

## Context

Three mornings a week a new exercise shows up in this repo. There are two kinds:

- **Monday and Wednesday: refactor sessions.** A solo, async version of a "Refactor Party": normally a live group session where everyone refactors the same flawed code for 40 minutes, then discusses approaches. You get working-but-flawed, backend-shaped Go code, refactor it, then prove the refactor by making a pre-written Breaking Point test pass.
- **Friday: puzzle sessions.** Advent of Code–style problem solving. You get a story, a worked example, and a generated input, and you write the solution from scratch. Part 1 has a right answer; Part 2 twists Part 1. The point is fluency with Go the language — parsing, data structures, the standard library, closures, iterators, generics — not backend design.

Either way, you work through it on your own time; when you're ready, you bring your attempt back to Claude (any Claude session — chat, Cowork, whatever's handy) for the second half: a code review.

The underlying goal is **learn Go by wrestling with real code**. You already know Go syntax. The refactor sessions build backend judgment (ownership, dependencies, API boundaries, failure modes, concurrency, maintainability). The puzzle sessions build language fluency: reaching for the right data structure, the right standard library function, and the clearest shape of code without having to think about it.

## Which kind to generate

- Determine the weekday of today's date (the date in the folder name). **Friday → puzzle session. Any other day → refactor session.**
- If a folder for today's date already exists at the repo root, don't generate anything — today's session is already there.
- Refactor and puzzle sessions have separate rotations and separate progression (see below). When reading progress.jsonl, a line with no `kind` field is a refactor session.

---

# Refactor sessions (Mon/Wed)

Note on GoF patterns specifically: topic 13 below ("when GoF/OOP patterns translate well to Go, and when Go has a simpler idiom") is where those get their deliberate, skeptical due. Don't smuggle a named Gang-of-Four pattern into every exercise as an implicit goal — most exercises are about a backend concept, not a pattern label, and forcing one in everywhere would drift this back toward "memorize patterns," which is explicitly not the point.

## Topic rotation

Rotate through these, roughly in order, but adapt to progress.jsonl (see below) rather than following it rigidly:

1. Idiomatic Go structure & error handling
2. Interfaces & dependency injection — without overengineering
3. HTTP handlers, services, and repositories
4. Validation and domain modeling
5. Database boundaries and transaction thinking
6. Context and cancellation
7. Concurrency: goroutines, channels, worker pools
8. Middleware
9. Caching
10. Queues / pub-sub concepts
11. Idempotency and retries
12. Testing backend code effectively
13. When GoF/OOP patterns translate well to Go, and when Go has a simpler idiom
14. Configuration & dependency wiring (functional options, env-driven config)
15. Observability as a boundary concern (structured logging, metrics without leaking into domain logic)
16. Rate limiting and backpressure
17. Graceful shutdown and resource lifecycle
18. API versioning and backward compatibility
19. Generics: when they help vs. when they add noise
20. Package design: avoiding import cycles and god-packages

After topic 20, loop back to 1 — by then difficulty and combinations should keep it fresh, and you can add topics here yourself as ideas come up.

Vary the **domain** each time independently of topic (e-commerce, gaming, logistics, finance, HR/payroll, healthcare admin, IoT, travel, media, education, etc.) so exercises feel like different real systems, not one growing app.

## Progression logic (read progress.jsonl first, every time)

Only refactor lines count here (lines with `"kind": "refactor"` or no `kind` at all).

- Default: advance one step in the topic rotation from the last refactor entry.
- If the last refactor entry's `status` is `"struggled"` or `"needs_revision"`: stay on the same topic (or a closely related one) for the next session instead of advancing, and lower or hold difficulty rather than raising it. Don't advance again until a topic lands as `"completed"`.
- Difficulty is 1–5, roughly:
  - **1–2**: the flaw is visible on a read-through; one dominant, obvious problem.
  - **3**: several related things need to change together; requires understanding *why*, not just spotting *what*.
  - **4–5**: real design tension — ownership, boundaries, failure modes, or concurrency correctness are genuinely ambiguous until reasoned through.
  - Raise difficulty gradually across completed sessions on a topic; don't jump straight to 4–5 the first time a topic appears.
- Once the rotation has looped back past topic 20 and a topic comes around again, judge difficulty against *every* past appearance of that topic in progress.jsonl, not just the single most recent line — scan the whole file for that topic, find the highest difficulty it's reached `"completed"` at, and raise gradually from there rather than resetting to square one.
- This runs unattended — there's no one to ask clarifying questions of. Don't propose an idea and wait for approval (unlike a live group session); just pick the topic, domain, and difficulty per the rules above and write the files directly.

## What every refactor exercise must be

- Solvable in about 30–40 minutes, including making the Breaking Point test pass.
- Scoped to one primary function or method. That's where the flaw lives and where nearly all of the code worth reading sits. Supporting types are the minimum needed to make the scenario concrete — a plain data struct or two is normal; a layered store/service/repository stack with a handful of CRUD methods standing in as a fake database is not. Even a topic named after a layer ("HTTP handlers, services, and repositories", "Database boundaries and transaction thinking") is about the concept at that boundary, not a mandate to build every layer out in full — model the boundary with the smallest shape that makes the lesson real (often a single collaborator with one or two methods) and let the primary function carry the weight. If you catch yourself writing a constructor for a second type, or giving a "repository" or "store" more than a couple of methods, that's a sign to cut rather than add.
  - **Exception for relationship-shaped topics:** a few topics are fundamentally about how multiple pieces relate to each other, not about one function's internal logic — the smell doesn't exist until there's more than one piece to relate. Middleware (chaining) and package design (import cycles, god-packages) are the clearest cases: an import cycle cannot exist inside a single file, and the richest version of a middleware bug (ordering, double-execution, a swallowed error) only shows up once two or three middleware wrap the same handler. For an exercise on one of these, use as many small, real pieces as the lesson structurally requires — e.g. two or three middleware functions around a handler, or two packages that import each other — rather than forcing it into one function. The same discipline still applies within each piece: no single piece balloons into its own mini-service with a handful of methods; cut inside each piece, not across the whole exercise. If a future topic you add here turns out to be about a relationship between pieces rather than one piece's internals, treat it the same way.
- Real-world shaped: code that looks like something written under deadline pressure, not a textbook example.
- One **primary** flaw tied to the session's topic, optionally 1–2 smaller independent flaws (magic strings/numbers, poor naming, etc.) for realism — never so many they compete for attention. The flaw should be obvious once you're looking for it, not cartoonish or telegraphed by over-the-top naming.
- A Breaking Point that the flaw makes painful and a good refactor makes easy, written down in full as `TestBreakingPoint` (see "The Breaking Point test" below). This is how you know you're done.
- Silent about its own pattern. The README describes what the code does and why it's painful. It never names the smell, the GoF pattern, or the idiom being taught. That's for the reviewer (Claude, afterward) to name, and for you to discover.
- Never shipped with a solution. The point is the attempt.

## Refactor file layout

Each exercise is a dated directory at the repo root: `{yyyy-mm-dd}_{ExerciseName}/` (PascalCase exercise name), containing:

- **go.mod** — `module github.com/jlouisugbo/go-exercises/{yyyy-mm-dd}_{ExerciseName}` and a `go 1.27` directive (bump this yourself when a newer Go version becomes current — the generation session won't do that on its own). No external deps unless the exercise genuinely needs one. Write only code that's idiomatic and correct under 1.27 — nothing here should lean on a toolchain-specific or preview feature that wouldn't also work on the next couple of point releases.
- **{lowercase_package}.go** — the flawed implementation, centered on the one primary function or method described above (or the small set of related pieces, for a relationship-shaped topic — see the exception above). `package {lowercase_package}` at the top. Idiomatic Go otherwise (gofmt'd, sensible naming) except where the flaw itself requires the anti-pattern.
- **{lowercase_package}_test.go** — see rules below.
- **README.md** — see template below.

### Test file rules

- Before writing this file, skim the most recently added refactor exercise's `_test.go` in this repo (if one exists) for in-repo conventions — naming, helper shape, comment style — so tests read consistently across exercises rather than each reinventing the format.
- `package {lowercase_package}` at the top; standard library `testing` only, no third-party frameworks.
- One assertion per subtest; nested `t.Run` — outer group by method/scenario, inner per assertion.
- Cover every conditional branch (`if`/`else if`/`else`/`switch` case) with at least one subtest.
- Tests must pass against the original, unrefactored code as written (if the code currently panics on bad input, the test seam should currently assert that panic, and the comment should say that test is expected to change once that becomes a returned error, pointing at `TestBreakingPoint` when that test describes the replacement behavior).
- **Extract a seam**: one or more small helper funcs near the top of the file, before any `Test*` func, wrapping construction and the operation under test. Label them:
  `// This helper is expected to change as you refactor — update it to match your new API.`
  (or the plural form for multiple helpers), followed by:
  `// End of helper — the tests below should not need to change as you refactor. But you are welcome to change them if you find you need to!`
- Keep the seam as small as the return shape actually needs: when the function under test just returns a value and/or an error, the helper call itself is the seam — don't manufacture extra named helpers around it. Only pull out additional small helpers (e.g. one per field) when the return value is a compound type (a struct, map, or multiple values) that several tests destructure or index into repeatedly, or when the Breaking Point test needs to observe something the plain call can't (e.g. a helper that recovers a panic and reports it, built on top of the main seam helper so it never needs its own update).
- Every test in the file must go through these helpers — never construct the type or call the function under test directly inline elsewhere in the file.

### The Breaking Point test

Every refactor exercise ships with one `func TestBreakingPoint(t *testing.T)` at the bottom of the `_test.go` file. It is the README's Breaking Point written down as an executable spec, and it's how Joel knows he's done: refactor first, then delete the `t.Skip` line and make the new requirement pass. If the refactor was good, that last step is a small change in one place.

Rules:

- The first line of the function is exactly:
  `t.Skip("Remove this line once your refactor is done, then make the change described in the README's Breaking Point.")`
  with a short doc comment above the function saying the same thing in a sentence.
- It must be **comprehensive** — the complete, unambiguous definition of the new requirement, so there's nothing left to guess about whether it's done. Cover all of these that apply:
  - **Every new case the requirement names** (each new type, rule, field, or status), happy path, one assertion per subtest.
  - **Edge cases of the new rule**: boundaries (exactly at a limit, one past it), empty/zero values, and — whenever the input comes from a person or another system — the realistic messiness of that input (capitalization, surrounding whitespace, duplicates, ordering).
  - **Every new failure path**: invalid or unsupported input returns an error, never a panic. Assert "does not panic" as its own subtest (via a recovering seam helper) and "returns an error" as another; if the error should carry information (what was wrong, which value), assert that too.
  - **Regression**: every existing behavior the new requirement could plausibly disturb still holds — re-assert the existing cases inside `TestBreakingPoint`, not just in the original tests.
  - **Interaction**: wherever the new rule meets an old one (precedence, ordering, a value that matches both), pin which one wins.
- It must **compile against the original code**, because skipped tests are still compiled. Call only the seam helpers and identifiers that exist today. Never reference a sentinel error, type, or function the refactor is expected to introduce — assert on observable behavior instead (e.g. `strings.Contains(err.Error(), "tracter")`, not `errors.Is(err, ErrUnknownType)`). If the requirement genuinely needs an API that doesn't exist yet, add a seam helper for it whose body is `panic("update this helper once your refactor exposes <thing>")`, labeled like the other seam helpers.
- It must **fail against the original code** once the skip is removed — at least every subtest that covers new behavior (regression subtests should pass). If a Go toolchain is available in the generation environment, verify both directions: run `go vet` and `go test` as shipped (passes, skip in place), then temporarily remove the skip, confirm the new-behavior subtests fail, and restore the skip before pushing. A local toolchain older than the go.mod directive is fine for this; lower the directive only in your scratch copy, never in what you push.
- The README's Breaking Point section and the test must agree exactly: every number, name, and rule the test checks is stated in the prose, and the prose states nothing the test doesn't check. New numbers also go in Restrictions so they can't drift.
- When an original test pins current flawed behavior that the Breaking Point replaces (like a panic seam), make sure the two don't collide on the same input (e.g. if `"drone"` becomes valid, the original panic test must use a different unknown value), and say in that test's comment that it's expected to change.
- The Bonus Challenge stays untested — it's optional stretch, not part of done.

### Refactor README template

```
# {Exercise Name}

## AI

There's no rule against asking Claude for help before you've tried this yourself, but consider it a friendly guideline. The point of this exercise is to build your own instincts — the growth comes from wrestling with the code yourself, not from reading someone else's refactor. Claude is genuinely useful here, it's just better used *after* your own attempt than instead of one.

So give it a real try with your own hands and judgment first. When you're done (see "Definition of done" below), or you're stuck and want a second opinion, bring it back — see "When you're ready for a review" below.

## Setup

This is a standalone Go module with its own go.mod, independent of every other exercise in this repo. `cd` into this directory before running anything.

## Restrictions

* Any modifications to a test should maintain the spirit of the original test.
* [exercise-specific restrictions, if any — a good one pins exactly what must survive the refactor, e.g. "keep this function's exported name and the order of its checks intact," so the attempt has a bounded target instead of being a free rewrite. Include any numbers the Breaking Point introduces.]

## Running Tests

`go test ./...`

## The Challenge

[2-3 paragraphs: what the code does, why it's painful to extend or trust. Concrete, maybe a snippet. Never names the smell or pattern.]

### The Breaking Point

[A concrete new requirement that exposes the flaw and motivates refactoring — the kind of change that's trivial after a good refactor and painful before it. One short paragraph of story, then a bulleted list stating every rule exactly as `TestBreakingPoint` checks it. End with: "All of this is written down as `TestBreakingPoint` at the bottom of the test file. It's skipped for now — see Definition of done."]

## Definition of done

You're done when all of these are true:

* You've refactored the code, and `go test ./...` passes. You should only have needed to update the seam helper(s) at the top of the test file, plus any test whose comment says it's expected to change.
* You've deleted the `t.Skip` line at the top of `TestBreakingPoint` and made the change described in The Breaking Point.
* `go test ./...` passes with `TestBreakingPoint` included.

How that second step felt is your signal for how the refactor went. If the new requirement was a few lines in one place, your structure was ready for it. If you had to touch several places, or reopen what you just refactored, that's worth bringing to the review.

## Goals

* Make the code easier to extend and trust long-term — the point isn't just to make today's flaw disappear, it's to leave the next change (a new case, a new type, a new rule) easy to make without reopening what you just refactored
* [exercise-specific goal]
* [exercise-specific goal]

## Bonus Challenge

* [optional stretch goal — not covered by any test]

## If you get stuck

* [hint that guides thinking without naming the pattern]
* [hint]
* [hint]

## When you're ready for a review

Don't look for a solution here — there isn't one checked in. Once you've hit the definition of done (or you're stuck and want a second opinion), bring your code to Claude and ask for a review of this exercise. Claude will read this README, the original code, and progress.jsonl, then walk through: your approach → bugs/issues → an idiomatic Go alternative → the backend concept behind it → one thing to remember. It'll also update progress.jsonl with what it saw.
```

---

# Puzzle sessions (Fri)

Advent of Code–style: a story, precise rules, a worked example, a generated `input.txt`, and two parts. Part 1 has one right answer. Part 2 reuses the same input with a twist that rewards Part 1 code that can bend — and punishes code that was hard-wired to Part 1.

A note on "functional Go": Go isn't a functional language — there's no `Map`/`Filter` in the standard library, and a plain `for` loop is often the idiomatic answer. Puzzles should create natural openings for first-class functions, closures, iterators (`iter.Seq`, range-over-func), generics, and pure functions, but never demand them. Part of the lesson (and the review) is learning where they make code clearer and where a loop does.

## Puzzle focus rotation

Each puzzle is designed so one Go language area is the natural tool, without the README ever saying so:

1. Parsing text input (`strings`, `strconv`, `bufio.Scanner`, `strings.Fields`/`Cut`)
2. Maps and sets (`map[T]struct{}`, counting, grouping)
3. Slices and the `slices`/`maps` packages (`slices.SortFunc`, `slices.Index`, `maps.Keys`)
4. Structs, value vs. pointer semantics, and small methods on small types
5. Closures and higher-order functions (functions as values, function tables)
6. Iterators: range-over-func and `iter.Seq`/`iter.Seq2` pipelines
7. 2D grids and coordinates (comparable struct keys, neighbors, bounds)
8. Recursion and memoization
9. Generics (a small reusable `Set[T]`, `Grid[T]`, or constraint-based helper)
10. Graph search: BFS/DFS, and shortest paths with `container/heap`
11. Simulation and state machines (Part 2 asks for a step count too large to simulate — cycle detection)
12. Error handling at the parsing boundary (malformed lines become errors, not panics)
13. Integer math and bits (overflow, `math/bits`, modular arithmetic, `math/big` when it's warranted)
14. Concurrency where it actually helps (independent work fanned out, deterministic result)

After 14, loop back to 1. You can add areas here yourself.

Vary the **story setting** each time (a lighthouse keeper's log, a bakery's order tickets, a train yard, a greenhouse, a ski lift, a library's return slot, etc.). Keep it light, the way Advent of Code is — but the rules must be precise enough that there's exactly one right answer.

## Puzzle progression

Only puzzle lines (`"kind": "puzzle"`) count here.

- Default: advance one step in the puzzle focus rotation from the last puzzle entry.
- If the last puzzle entry's `status` is `"struggled"` or `"needs_revision"`: stay on the same focus (or a closely related one) and hold or lower difficulty.
- Difficulty is 1–5, roughly:
  - **1–2**: Part 1 is direct once the input is parsed; Part 2 is a modest twist on the same approach.
  - **3**: Part 2 needs a different data structure or a meaningful restructure of Part 1.
  - **4–5**: Part 2 makes the naive approach infeasible (huge step counts, exponential search) — it needs memoization, cycle detection, interval math, or a smarter algorithm.
  - Start new focus areas at 1–2 and raise gradually, the same way as refactor topics.

## What every puzzle must be

- Solvable in about 30–40 minutes for both parts at the chosen difficulty.
- Precise: rules stated so that exactly one answer is correct. Define every term, input format detail, and tie-breaker.
- Silent about technique. The README describes the world and the question; it never says "use a map", "this is BFS", or names the focus area. That's for the review.
- Generated input, never copied from Advent of Code or anywhere else. Every story, example, and input is original.
- Never shipped with a solution — not in code, comments, commit messages, or progress.jsonl. Answers are checked by hash.

## Puzzle file layout

`{yyyy-mm-dd}_{PuzzleName}/` (PascalCase), containing:

- **go.mod** — same rules as refactor exercises.
- **{lowercase_package}.go** — `package {lowercase_package}`, a one-line package doc comment, and only:
  ```go
  // Part1 solves Part 1 of the puzzle for the given input.
  func Part1(input string) int { panic("not implemented") }
  ```
  (Answers are `int` by default; use `string` when the puzzle's answer is naturally text.) Part 2's stub lives in the Part 2 file, not here, so the function signature doesn't spoil it.
- **{lowercase_package}_part2.go** — the `Part2` stub with the same shape and a comment telling the reader not to open this file until Part 1's input test passes.
- **{lowercase_package}_test.go** — Part 1 tests (rules below).
- **{lowercase_package}_part2_test.go** — Part 2 tests, same rules, opening with a comment not to read it until Part 1 is done.
- **input.txt** — the generated puzzle input (see below).
- **README.md** — the story, the example, and Part 1 (template below).
- **PART2.md** — Part 2's twist, opening with a line saying not to read it until Part 1's input test passes.

### Puzzle test rules

- Standard library only. Tests call `Part1`/`Part2` directly — there's no seam, because the solver writes these functions from scratch.
- **Example tests**: the README's worked example as a raw string constant (no trailing newline), asserting the example answer. Add 2–4 small extra cases that pin down the rules most likely to be misread (a tie-breaker, an edge of the grid, an empty group). One assertion per subtest; nested `t.Run`.
- **Input test**: `TestInputPart1` (and `TestInputPart2` in the Part 2 test file) reads `input.txt` with `os.ReadFile`, calls the part, logs the answer with `t.Logf`, and compares the SHA-256 hex digest of the answer's decimal (or string) form to a hard-coded digest. The failure message says the answer is wrong without revealing it. Never commit the answer itself.
- These tests are expected to fail until the puzzle is solved (the stubs panic). The refactor rule "tests must pass against the original code" does not apply to puzzles.
- The input file ends with exactly one trailing newline; the README tells the solver input may end with a newline.

### Generating input and answers

- Write a reference solver in the scratchpad (any language), never committed anywhere. Use it to confirm the README's example answers and every extra test case, and to compute the input answers you hash.
- Generate `input.txt` deterministically with a seeded generator, sized for the difficulty: big enough that Part 2's naive approach is noticeably slow or infeasible at difficulty 4–5, small enough to stay under ~100 KB.
- If a Go toolchain is available, run `go vet ./...` and confirm the test files compile (`go test -run '^$' ./...`). Then temporarily paste the reference solution into a scratch copy of the package and confirm every test, including both hash checks, passes. Never push that copy.

### Puzzle README template

```
# {Puzzle Name}

## AI

Same deal as the refactor sessions: try it yourself first. Puzzles have a right answer, so the temptation to ask for it is bigger — but the point is getting faster at reaching for the right part of Go on your own. Bring your solution back for a review once both parts pass (or you're stuck).

## Setup

This is a standalone Go module with its own go.mod, independent of every other exercise in this repo. `cd` into this directory before running anything.

## Running

* `go test -run Part1 -v` — the example tests, plus your answer for `input.txt`. The input test checks your answer against a hash, so the right answer isn't written anywhere in this folder.
* Your input may end with a trailing newline.

## The Puzzle

[2-4 paragraphs of story that state every rule precisely.]

### Example

[A small example input in a code block, walked through step by step to its answer.]

### Part 1

[The exact question.]

## Part 2

Part 2 is in `PART2.md`. Don't open it, `{package}_part2.go`, or `{package}_part2_test.go` until `TestInputPart1` passes. Like Advent of Code, Part 2 twists Part 1, and part of the exercise is seeing how well your Part 1 code bends.

## Definition of done

* `go test ./...` passes — both parts, examples and input.

## If you get stuck

* [hint about modeling the problem, without naming a data structure or algorithm]
* [hint]

## When you're ready for a review

There's no solution checked in. Once both parts pass (or you're stuck), bring your code to Claude and ask for a review of this puzzle. Claude will read this README, PART2.md, and progress.jsonl, then walk through: your approach → anything fragile or slow → a more idiomatic Go version of the trickiest part → the language feature behind it → one thing to remember. It'll also update progress.jsonl with what it saw.
```

PART2.md opens with `# {Puzzle Name} — Part 2`, a one-line "Don't read this until TestInputPart1 passes.", then the twist, a worked example on the same example input, and the exact question.

---

## progress.jsonl

One JSON object per line, one line per exercise (both kinds, one shared sequence). Schema:

```
{
  "schema_version": 2,
  "kind": "refactor" | "puzzle",
  "date": "yyyy-mm-dd",
  "exercise": <sequential int, shared across both kinds>,
  "folder": "{yyyy-mm-dd}_{ExerciseName}",
  "title": "...",
  "topic": "<refactor topic or puzzle focus area, exactly as named in its rotation>",
  "topic_index": <index in that kind's rotation>,
  "domain": "<domain for refactors, story setting for puzzles>",
  "difficulty": <1-5>,
  "status": "assigned" | "completed" | "needs_revision" | "struggled",
  "key_learnings": [...],
  "mistakes": [...],
  "review_changes": [...],
  "next_focus": [...]
}
```

- Lines with `schema_version: 1` have no `kind`; treat them as refactor sessions. Don't rewrite old lines just to add the field.
- When generating a new exercise: append a line with `status: "assigned"` and empty arrays for the review-only fields.
- When reviewing a submitted attempt (this part is manual/on-demand, not part of the scheduled generation — see the repo README): update that exercise's line in place to `"completed"` (or `"needs_revision"`/`"struggled"` if it genuinely didn't land) and fill in the fields from the review.
- Always read the last few lines of the relevant kind before picking the next topic/difficulty — this file **is** the adaptive-difficulty state.
