# Dispatcher Settings

## AI

There's no rule against asking Claude for help before you've tried this yourself, but consider it a friendly guideline. The point of this exercise is to build your own instincts — the growth comes from wrestling with the code yourself, not from reading someone else's refactor. Claude is genuinely useful here, it's just better used *after* your own attempt than instead of one.

So give it a real try with your own hands and judgment first. When you're done (see "Definition of done" below), or you're stuck and want a second opinion, bring it back — see "When you're ready for a review" below.

## Setup

This is a standalone Go module with its own go.mod, independent of every other exercise in this repo. `cd` into this directory before running anything.

## Restrictions

* Any modifications to a test should maintain the spirit of the original test.
* Keep `NewDispatcher` as the name of the function that builds a dispatcher. Its parameters and return values are yours to change.
* Keep the defaults exactly as they are today: 3 retries, a 2-second backoff, 10 messages per second, and a sender ID taken from `SMS_SENDER_ID`, or `ACME` if that's empty.

## Running Tests

`go test ./...`

## The Challenge

`NewDispatcher` builds the object the SMS gateway's workers use to send text messages. Callers describe what they want with a `Settings` struct: how many times to retry a failed send, how long to wait between retries, how many messages per second to send at most, and the sender name that shows up on the recipient's phone. Anything they don't care about, they leave out, and `NewDispatcher` fills in a default.

That's worked fine for the first team using it, because they were always happy with the defaults or wanted something bigger. Look at what a caller actually has to write to get a dispatcher, though, and at what `NewDispatcher` can tell about that caller from the `Settings` value it receives. Then look at where the sender ID default comes from: building one dispatcher quietly reads the process environment partway through.

It also accepts anything it's given. A negative retry count or a negative rate limit gets stored as-is, and nobody finds out until a worker tries to use it.

### The Breaking Point

The identity team is moving login passcodes onto the gateway. Passcodes expire in 60 seconds, and a passcode that arrives after the user already asked for a fresh one is worse than one that never arrives, so their dispatcher must never retry. They wrote `Settings{MaxRetries: 0, SenderID: "ACME-VERIFY"}`, shipped it, and their dispatcher retried three times anyway.

Once you're done, all of this is true:

* Setting retries to 0 on purpose means the dispatcher never retries.
* Setting the backoff to 0 on purpose means retries happen immediately.
* A setting that's left out still gets its default: 3 retries, 2 seconds of backoff, 10 messages per second, and a sender ID from `SMS_SENDER_ID`, or `ACME` if that's empty. That's true even when other settings are given, like in the passcode team's dispatcher.
* A sender ID that's given is used as-is, even when `SMS_SENDER_ID` is set.
* Building a dispatcher returns an error instead of a dispatcher when a given setting makes no sense, and the error message says which setting is wrong:
  * a rate limit of 0 or less (the message includes "rate limit")
  * negative retries (the message includes "retries")
  * a negative backoff (the message includes "backoff")
  * a sender ID that's given but empty (the message includes "sender")
* Every setting given with a valid value is kept exactly as given.

All of this is written down as `TestBreakingPoint` at the bottom of the test file. It's skipped for now — see Definition of done.

## Definition of done

You're done when all of these are true:

* You've refactored the code, and `go test ./...` passes. You should only have needed to update the seam helper at the top of the test file.
* You've deleted the `t.Skip` line at the top of `TestBreakingPoint` and made the change described in The Breaking Point.
* `go test ./...` passes with `TestBreakingPoint` included.

How that second step felt is your signal for how the refactor went. If supporting the passcode team and rejecting bad settings was a few lines in one place, your structure was ready for it. If you had to touch several places, or reopen what you just refactored, that's worth bringing to the review.

## Goals

* Make the code easier to extend and trust long-term — the point isn't just to make today's flaw disappear, it's to leave the next change (a new case, a new type, a new rule) easy to make without reopening what you just refactored
* Make it possible for a caller to ask for any valid value, including 0, and get exactly that
* Make adding a fifth setting next month (say, a per-message timeout) an obvious, small change for both `NewDispatcher` and the people calling it

## Bonus Challenge

* Make building a dispatcher never touch the process environment. The `SMS_SENDER_ID` fallback should still work for the gateway's real startup path, but a test or a second team should be able to build a dispatcher without anything global affecting the result.

## If you get stuck

* Write down two callers: one who doesn't care about retries, and one who wants zero retries. What does each of them pass to `NewDispatcher` today? Can `NewDispatcher` tell them apart?
* For each setting, ask who should decide its default, and when. Does that decision have to happen in the same place the caller's choices are applied?
* Once some settings can be rejected, where's the one moment a bad value should be caught, so no worker ever runs with it?

## When you're ready for a review

Don't look for a solution here — there isn't one checked in. Once you've hit the definition of done (or you're stuck and want a second opinion), bring your code to Claude and ask for a review of this exercise. Claude will read this README, the original code, and progress.jsonl, then walk through: your approach → bugs/issues → an idiomatic Go alternative → the backend concept behind it → one thing to remember. It'll also update progress.jsonl with what it saw.
