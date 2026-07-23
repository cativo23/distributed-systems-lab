<div align="center">

# distributed-systems-lab

**Learning distributed systems the only way that sticks — by building them.**

A hands-on climb from a networked key-value store to a fault-tolerant, linearizable
**Raft** cluster. Every rung is a working artifact, built from primitives, tested
under injected failure (dropped, duplicated, reordered, and delayed messages).

[![CI](https://github.com/cativo23/distributed-systems-lab/actions/workflows/ci.yml/badge.svg)](https://github.com/cativo23/distributed-systems-lab/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/cativo23/distributed-systems-lab.svg)](https://pkg.go.dev/github.com/cativo23/distributed-systems-lab)
[![Go Report Card](https://goreportcard.com/badge/github.com/cativo23/distributed-systems-lab)](https://goreportcard.com/report/github.com/cativo23/distributed-systems-lab)
![Go Version](https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

</div>

---

## Why this repo exists

Most distributed-systems knowledge is theoretical until a partition eats your data at
2 a.m. This lab inverts that: you *cause* the partition, watch the invariant break, then
build the mechanism that survives it. The end state is a Raft implementation and a
fault-tolerant KV store you understand at the level of every RPC.

It's structured as a **ladder** — six labs, each depending on the last, each mapping a
core concept to a concept you can already reach for in production:

| Lab | You build | Concepts it forces you to *feel* | Real-world anchor |
|----:|-----------|----------------------------------|-------------------|
| **01** | [Networked KV + chaos harness](labs/01-networked-kv) | RPC, timeouts, retries, **idempotency at the wire** | Idempotency keys in a payment gateway |
| **02** | [Naive primary/backup replication](labs/02-replication) | Staleness, read-your-writes, why "just copy it" fails | Read replicas drifting behind a primary |
| **03** | [Raft — leader election](labs/03-raft-election) | Terms, randomized timeouts, **majority quorum** | Failover & split-brain prevention |
| **04** | [Raft — log replication + safety](labs/04-raft-log) | Log matching, commit rules, the safety proof | The heart of consensus |
| **05** | [Fault-tolerant KV on Raft](labs/05-fault-tolerant-kv) | Linearizability, exactly-once, snapshots | A consistent, HA datastore (etcd-class) |
| **06** | [Sharding + live reconfiguration](labs/06-sharding) *(stretch)* | Partitioning, config changes, migration | Horizontal scale without downtime |

The complete curriculum, learning objectives, and reading list live in
**[docs/ROADMAP.md](docs/ROADMAP.md)**.

---

## How the ladder works

Each lab is a self-contained Go package under [`labs/`](labs/) with:

- a **`README.md`** — the specification, the invariants to preserve, and the
  **acceptance test** that defines "done";
- a **`doc.go`** — the package-level design notes;
- room for the implementation and tests **you** write.

The rule of the lab: **write the failing test first** (red), make it pass with the
minimum mechanism (green), then refactor. You don't advance a rung until its acceptance
test is green *and* survives the chaos harness.

```bash
# run everything under the race detector
make test

# run a single lab
go test -race ./labs/01-networked-kv/...

# format, vet, and lint
make check
```

---

## Design principles

1. **Build from primitives.** No consensus libraries, no message-queue frameworks. The
   point is to understand the mechanism, not import it.
2. **Failure is the curriculum.** A test that only passes on a healthy network proves
   nothing. Every lab ships a chaos harness that drops, dupes, reorders, and delays.
3. **Invariants are explicit.** Each lab states the property it must never violate
   (e.g. *"no committed entry is ever lost"*). Tests assert the invariant, not the impl.
4. **Decisions are recorded.** Non-obvious choices become ADRs in
   [`docs/adr/`](docs/adr).

---

## Repository layout

```
distributed-systems-lab/
├── labs/                    # the ladder — one package per rung
│   ├── 01-networked-kv/     # RPC + idempotency under a chaos harness
│   ├── 02-replication/      # naive primary/backup
│   ├── 03-raft-election/    # Raft leader election
│   ├── 04-raft-log/         # Raft log replication + safety
│   ├── 05-fault-tolerant-kv/# linearizable KV on Raft
│   └── 06-sharding/         # sharded KV + reconfiguration (stretch)
├── internal/                # shared helpers (chaos RPC, test utilities)
├── docs/
│   ├── ROADMAP.md           # the full curriculum & objectives
│   ├── GLOSSARY.md          # distributed-systems vocabulary
│   ├── adr/                 # architecture decision records
│   └── notes/               # concept write-ups as they're learned
└── .github/                 # CI, issue/PR templates, labels
```

---

## Progress

Tracked as GitHub issues labeled `lab:NN` and milestones per rung. Current milestone:
**Lab 01 — Networked KV**.

- [ ] Lab 01 — Networked KV + chaos harness
- [ ] Lab 02 — Primary/backup replication
- [ ] Lab 03 — Raft: leader election
- [ ] Lab 04 — Raft: log replication + safety
- [ ] Lab 05 — Fault-tolerant KV on Raft
- [ ] Lab 06 — Sharding + reconfiguration *(stretch)*

---

## Credits & influences

- **MIT 6.5840 / 6.824** — *Distributed Systems* labs (the structural inspiration).
- **Diego Ongaro & John Ousterhout** — *In Search of an Understandable Consensus
  Algorithm* (the Raft paper).
- **Martin Kleppmann** — *Designing Data-Intensive Applications*.

Prior art is credited; **all implementation code in this repo is written from scratch**
as a learning exercise.

---

## License

[MIT](LICENSE) © Carlos Cativo ([@cativo23](https://github.com/cativo23))
