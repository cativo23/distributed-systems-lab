# ADR 0001 — Language, repository structure, and learning method

- **Status:** Accepted
- **Date:** 2026-07-22
- **Deciders:** Carlos Cativo

## Context

This repository is a mastery path for distributed systems, structured as a ladder of six
labs from a networked KV store to a fault-tolerant Raft cluster. It doubles as a portfolio
piece for senior backend / platform roles. Three foundational decisions needed recording.

## Decision

### 1. Language: Go

Go is the lingua franca of distributed systems infrastructure (etcd, Consul, CockroachDB,
Kubernetes, the MIT 6.5840 labs). Its goroutines/channels/`select` model maps directly onto
the concurrency this domain demands, and the standard `net/rpc` and race detector remove
framework noise so the *protocol* stays in focus. It is a new language for the author, whose
production work is PHP/Laravel, TypeScript/NestJS, and Python/FastAPI — adopting it also adds
a high-signal infrastructure language to the portfolio.

**Alternatives considered:** TypeScript (max velocity in a daily language, weaker infra
signal) and Python (familiar, but asyncio is a clumsier fit for this work). Rejected in
favor of the domain-canonical choice.

### 2. Structure: a `labs/` ladder, one buildable package per rung

Each lab is a self-contained Go package with a `README.md` (spec + invariant + acceptance
test), a `doc.go` (design notes), and the implementation/tests the author writes. Decisions
are recorded as ADRs; concepts are written up as notes in `docs/notes/`. Rationale:
isolation per rung, a clear "definition of done" per lab, and a paper trail of understanding.

### 3. Method: test-first, chaos-verified, invariant-driven

Every lab is driven by an acceptance test written **before** the implementation (red →
green → refactor). A pass on a healthy network does not count — each lab ships a chaos
harness (drop/dupe/reorder/delay) and runs under `-race`. Each lab states the invariant it
must never violate; tests assert the invariant, not the implementation.

## Consequences

- **Positive:** domain-canonical tooling; portfolio value; enforced understanding via
  test-first + written notes; clean per-lab boundaries.
- **Negative:** a language ramp-up cost in Lab 01; Go's verbosity around error handling.
- **Neutral:** the module carries an `internal/version` package so `go build ./...` always
  succeeds while lab packages are still stubs.
