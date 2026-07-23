# Lab 01 — Networked KV + chaos harness

> **Status:** active · **Milestone:** Lab 01 · **Prereq:** Phase 0 notes

## Goal

Build a key-value store reachable only across an RPC boundary, a client that retries on
failure, and a **chaos layer** between them that drops, duplicates, and delays messages.
You will rediscover — by getting burned — *why idempotency keys exist*, this time from the
implementer's side of the wire.

## What you'll build

1. **Server** — exposes two operations over Go RPC (`net/rpc`, or gRPC if you prefer):
   - `Put(key, value, requestID) -> ()`
   - `Get(key) -> value`
2. **Clerk (client)** — wraps the RPCs and **retries on timeout**. It must supply a
   **stable `requestID`** that does *not* change across retries of the same logical op.
3. **Chaos transport** — a proxy sitting between Clerk and Server that, per configurable
   probabilities, **drops**, **duplicates**, **reorders**, and **delays** RPCs.

## The concepts this forces you to feel

- RPC request/response and what a timeout actually means (you don't know if the request,
  the response, or nothing was lost).
- **Delivery semantics:** at-least-once (retry) vs at-most-once (no retry) vs the
  exactly-once *illusion* you build on top.
- **Idempotency / deduplication at the wire** via a request ID + a server-side seen-set.
- Why a *fresh* UUID per retry attempt defeats dedup — the ID must be stable per logical
  operation.

## Invariant

> Under arbitrary duplication, reordering, and delay of client requests, each logical
> `Put` is applied **at most once**, and the store's final state equals the state produced
> by the serial history the client intended.

## Acceptance test (write this FIRST — red before green)

Create `kv_test.go` with:

- **`TestDuplicatesUnderChaos`** — fire N `Put`s (e.g. 100) through the chaos proxy with
  duplication and reordering enabled. Assert:
  1. the final store state matches the intended serial history, **and**
  2. no `Put` was applied more than once (track an apply counter per requestID on the
     server).

  It must **fail** before you implement server-side dedup, and **pass** after.

Then add, as you go:

- `TestPutGetNoChaos` — baseline correctness on a clean network.
- `TestRetriesOnDrop` — with drops enabled and dedup on, a retried `Put` still yields
  exactly one apply and a correct `Get`.
- `TestStableRequestIDRequired` — demonstrate that a client which generates a *new* ID per
  retry breaks the invariant (this test documents the failure mode).

All tests must pass under `go test -race ./labs/01-networked-kv/...`.

## Suggested package shape (yours to change)

```
labs/01-networked-kv/
├── README.md        # this file
├── doc.go           # package doc (provided)
├── server.go        # KV server + dedup table          (you)
├── clerk.go         # retrying client                  (you)
├── chaos.go         # drop/dupe/reorder/delay transport (you)
└── kv_test.go       # acceptance + supporting tests     (you, test-first)
```

## Definition of done

- [ ] `TestDuplicatesUnderChaos` fails for the right reason before dedup, passes after.
- [ ] All tests green under `-race`.
- [ ] A note in `docs/notes/` explaining, in your own words, why exactly-once needs a
      *stable* request ID **plus** atomic check-and-apply on the server.
- [ ] An ADR if you make a non-obvious transport/dedup design choice.

## Guardrails (how we work this lab)

Write the code yourself — I review, I don't implement. Start by committing **only**
`kv_test.go` with `TestDuplicatesUnderChaos` and empty stubs, run it, and confirm it fails
for the right reason. Then climb to green.
