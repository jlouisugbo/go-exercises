# Ticket Triage

## AI

There's no rule against asking Claude for help before you've tried this yourself, but consider it a friendly guideline. The point of this exercise is to build your own instincts — the growth comes from wrestling with the code yourself, not from reading someone else's refactor. Claude is genuinely useful here, it's just better used *after* your own attempt than instead of one.

So give it a real try with your own hands and judgment first. When you're done (see "Definition of done" below), or you're stuck and want a second opinion, bring it back — see "When you're ready for a review" below.

## Setup

This is a standalone Go module with its own go.mod, independent of every other exercise in this repo. `cd` into this directory before running anything.

## Restrictions

* Any modifications to a test should maintain the spirit of the original test.
* Keep the severity-to-priority mapping exactly as it is today: `critical`→P0, `high`→P1, `medium`→P2, `low`→P3. Keep the keyword lists exactly as they are: `billing`/`invoice`/`charge` route to the billing team; `outage`/`down`/`500 error` route to the infra team and floor the priority at P1. Keep the enterprise-tier rule (a P2 or P3 ticket becomes P1).
* Keep the `Ticket` and `Decision` struct fields and what they mean today. You can add new exported types and fields; you don't need to keep `TriageTicket`'s exact signature — change it however your refactor needs to (for instance, to accept a way of attaching one or more recorders).
* New severity, exactly as checked by `TestBreakingPoint`: `blocker` (same case-insensitive, whitespace-trimmed handling as the other severities) always resolves to priority P0 and team `infra`, regardless of the ticket body or customer tier.
* `Escalated` is true exactly when the ticket is a `blocker`, or when enterprise tier raised a P2/P3 ticket to P1 — never for the outage-keyword bump.
* `NeedsReview` is true exactly when `OpenTicketsForCustomer` is 5 or more (same threshold as today's trace line).

## Running Tests

`go test ./...`

## The Challenge

Ticket Triage is the first thing that runs when a new support ticket lands: it looks at the reported severity, the ticket body, and the customer's tier, and decides a priority and an owning team. It's not very long, and on a read-through the actual decision logic is reasonable — but it's never been alone in that function. It also already has a bit of a job watching itself: every ticket gets a log line when processing starts, package-level counters track how many tickets have been processed and how many got escalated for being an enterprise account, and a reminder gets printed for customers sitting on a pile of open tickets.

The trouble is where all of that watching lives: right in the middle of the decision logic, one `log.Printf` call and counter bump at a time, each one bolted on next to whatever branch it happens to be interesting for.

```go
if t.CustomerTier == "enterprise" {
    if priority == "P2" || priority == "P3" {
        priority = "P1"
    }
    escalatedCount++
    log.Printf("triage: escalated enterprise ticket %s to %s", t.ID, priority)
}
```

Today that's merely untidy. The moment anyone wants to do something real with this information — feed it into a metrics dashboard, keep an audit trail of every decision, page on-call when a P0 comes in — there's no single seam to hook into. Every new consumer means going back into `TriageTicket` itself and threading another log line or another counter bump into the middle of logic that has nothing to do with observability. And if a ticket arrives with a severity nobody anticipated, the function panics before any of this ever runs — there's no record that the ticket was even attempted.

### The Breaking Point

Ops wants a dashboard, and engineering wants an audit trail, and neither should mean reopening this function every time someone adds a new consumer. On top of that, a new ticket type just showed up that has to force its way to the front of the queue, and the current "crash on anything we don't recognize" behavior for bad input has to go.

* A new severity, `blocker`, behaves like the existing ones (case-insensitive, surrounding whitespace ignored) and always resolves to priority P0 and team `infra` — regardless of what's in the ticket body or who the customer is.
* Every decision — including one where the severity isn't recognized — must be handed to one or more attached recorders/observers, each getting its own copy of the same event. Attaching a second consumer must not require changing `TriageTicket` again.
* Each recorded event carries at least: the ticket ID, the normalized severity, the resulting priority and team, the customer tier, whether the ticket was escalated, and whether it needs review.
* `Escalated` is true exactly when the ticket is a `blocker`, or when enterprise tier raised a P2/P3 ticket to P1 — never for the outage-keyword bump.
* `NeedsReview` is true exactly when `OpenTicketsForCustomer` is 5 or more.
* An unrecognized severity must return an error that mentions the value — never panic — and it must still produce exactly one recorded event for the attempt, with that error attached to it.

All of this is written down as `TestBreakingPoint` at the bottom of the test file. It's skipped for now — see Definition of done.

## Definition of done

You're done when all of these are true:

* You've refactored the code, and `go test ./...` passes. You should only have needed to update the seam helper(s) at the top of the test file, plus any test whose comment says it's expected to change.
* You've deleted the `t.Skip` line at the top of `TestBreakingPoint` and made the change described in The Breaking Point.
* `go test ./...` passes with `TestBreakingPoint` included.

How that second step felt is your signal for how the refactor went. If the new requirement was a few lines in one place, your structure was ready for it. If you had to touch several places, or reopen what you just refactored, that's worth bringing to the review.

## Goals

* Make the code easier to extend and trust long-term — the point isn't just to make today's flaw disappear, it's to leave the next change (a new case, a new type, a new rule) easy to make without reopening what you just refactored
* Make it possible to add a brand-new observability consumer — a metrics counter, an audit log, anything else — without reopening `TriageTicket`'s decision logic to bolt it on
* Make the decision logic itself testable on its own terms, without capturing log output or reaching into package-level counters to see what happened

## Bonus Challenge

* Add a third recorder that only cares about P0 tickets and silently ignores everything else — without `TriageTicket` knowing that recorders can filter what they care about

## If you get stuck

* Look at exactly what's being passed to `log.Printf` and the counters at each call site — that's the shape of the data a recorder needs to receive.
* Something has to decide, for every single return path — including the one that doesn't happen today, the panic — what event gets produced. Where could that one decision point live?
* A recorder doesn't need a lot of methods. What's the smallest thing that can receive "here's what happened" and do something with it?

## When you're ready for a review

Don't look for a solution here — there isn't one checked in. Once you've hit the definition of done (or you're stuck and want a second opinion), bring your code to Claude and ask for a review of this exercise. Claude will read this README, the original code, and progress.jsonl, then walk through: your approach → bugs/issues → an idiomatic Go alternative → the backend concept behind it → one thing to remember. It'll also update progress.jsonl with what it saw.
