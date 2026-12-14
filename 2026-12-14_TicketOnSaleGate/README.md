# Ticket On-Sale Gate

## AI

There's no rule against asking Claude for help before you've tried this yourself, but consider it a friendly guideline. The point of this exercise is to build your own instincts — the growth comes from wrestling with the code yourself, not from reading someone else's refactor. Claude is genuinely useful here, it's just better used *after* your own attempt than instead of one.

So give it a real try with your own hands and judgment first. When you're done (see "Definition of done" below), or you're stuck and want a second opinion, bring it back — see "When you're ready for a review" below.

## Setup

This is a standalone Go module with its own go.mod, independent of every other exercise in this repo. `cd` into this directory before running anything.

## Restrictions

* Any modifications to a test should maintain the spirit of the original test.
* Keep `GateKeeper`'s exported `Admit(customerID string) error` method signature exactly as it is — callers shouldn't need to change how they call it. You're free to change `NewGateKeeper`'s signature and anything unexported.
* The Breaking Point's numbers, exactly as checked by `TestBreakingPoint`: a 3-admission-per-customer limit, a 20-admission total limit across every customer combined, and both roll over on the same 10-second window the gate already uses.

## Running Tests

`go test ./...`

## The Challenge

`GateKeeper.Admit` is the front door for a concert on-sale: every purchase attempt calls it first, and it decides whether that attempt is allowed to proceed into the actual reservation and payment pipeline. It's doing its job as a simple throttle — hold the line at some number of admissions per window, so the pipeline behind it never gets more concurrent work than it can handle.

```go
if g.count >= g.limit {
    return errors.New("on-sale is at capacity, try again later")
}

g.count++
return nil
```

It works, and on a read-through there's nothing obviously broken — the window logic rolls over correctly, the counter increments correctly, concurrent calls are safe. The on-sale team shipped it, watched the first few sales go fine, and moved on.

Then a popular reunion tour went on sale and the support channel lit up: dozens of customers reporting that they loaded the page, clicked buy within the first few seconds, and got "on-sale is at capacity" immediately — on an on-sale that was nowhere near selling out. Looking at the access logs, one account (almost certainly a bot, hammering refresh far faster than a person could click) had fired off requests fast enough to use up the entire window's budget before most legitimate customers had even finished loading the page. Everyone else got turned away for a scarcity that, from the pipeline's point of view, didn't exist yet.

### The Breaking Point

Product's fix: no single customer — bot or otherwise — should be able to spend the whole on-sale's budget. Each customer needs their own slice of it, and the gate still needs to protect the pipeline as a whole. On top of that, support wants throttled clients to know they were throttled and roughly how long to wait, instead of getting the same flat message as any other failure and immediately hammering retry.

* Each customer may be admitted at most 3 times per 10-second window, tracked separately per customer — not shared with anyone else.
* Across every customer combined, the gate may still admit at most 20 times per 10-second window. Both limits use the same rolling window the gate already has: once 10 seconds pass since a window started, it resets.
* A customer id is case-insensitive and is trimmed of surrounding whitespace before it's used to find that customer's quota — `"Alice"`, `" alice "`, and `"ALICE"` all draw from the same quota.
* An empty, or whitespace-only, customer id is invalid input: `Admit` returns an error that mentions "customer id" — never a panic.
* When a request is rejected — whether because that customer hit their own 3-per-window limit, or because the shared 20-per-window total is used up — the returned error's text contains "retry after", so a caller can tell this was a throttle (and knows to back off) rather than some other kind of failure.
* If the total capacity is already used up, a customer is rejected even if they haven't touched their own 3-per-window limit yet — the total ceiling takes priority over how much room an individual customer has left.

All of this is written down as `TestBreakingPoint` at the bottom of the test file. It's skipped for now — see Definition of done.

## Definition of done

You're done when all of these are true:

* You've refactored the code, and `go test ./...` passes. You should only have needed to update the seam helper(s) at the top of the test file, plus any test whose comment says it's expected to change.
* You've deleted the `t.Skip` line at the top of `TestBreakingPoint` and made the change described in The Breaking Point.
* `go test ./...` passes with `TestBreakingPoint` included.

How that second step felt is your signal for how the refactor went. If the new requirement was a few lines in one place, your structure was ready for it. If you had to touch several places, or reopen what you just refactored, that's worth bringing to the review.

## Goals

* Make the code easier to extend and trust long-term — the point isn't just to make today's flaw disappear, it's to leave the next change (a new case, a new type, a new rule) easy to make without reopening what you just refactored
* Give each customer their own accounting instead of one number everyone shares, without losing the protection that number was there to provide in the first place
* Make the throttling error informative enough that a caller could build a sane retry policy around it

## Bonus Challenge

* Add a way to ask the gate, at any moment, how much of the total window capacity is currently used — something a dashboard could poll without needing to know about any particular customer

## If you get stuck

* Think about what "capacity" means the moment two different customers call `Admit` back to back — does anything about the request today actually distinguish who's asking?
* The number that gets compared against the limit lives in exactly one place right now. What would it take for that number to depend on who's asking, while a second, separate number still watches the total?
* `Admit` already returns a plain error. What's the smallest change that lets its message carry more information — like how long to wait — without inventing a new error type?

## When you're ready for a review

Don't look for a solution here — there isn't one checked in. Once you've hit the definition of done (or you're stuck and want a second opinion), bring your code to Claude and ask for a review of this exercise. Claude will read this README, the original code, and progress.jsonl, then walk through: your approach → bugs/issues → an idiomatic Go alternative → the backend concept behind it → one thing to remember. It'll also update progress.jsonl with what it saw.
