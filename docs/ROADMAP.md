# Roadmap — From RPC to Raft

The complete curriculum for `distributed-systems-lab`. This is a **mastery path**, not a
tutorial: the goal is to reach the point where you could implement Raft from memory,
reason about any consistency model from first principles, and debug a distributed failure
by naming the invariant that broke.

It assumes you already have production intuition for services, queues, retries, and
idempotency (you do). So we skip the hand-holding and go straight for the mechanisms.

---

## How to work through it

Every lab follows the same loop:

1. **Read the lab `README.md`.** It states the goal, the invariant(s) you must preserve,
   and the acceptance test that defines "done."
2. **Write the acceptance test first (RED).** Watch it fail *for the right reason*.
3. **Build the minimum mechanism to pass it (GREEN).** No gold-plating.
4. **Run it under chaos + the race detector.** `go test -race`. A pass on a healthy
   network is not a pass.
5. **Refactor, then write an ADR** for any non-obvious decision.
6. **Write a note** in `docs/notes/` explaining the concept in your own words — the best
   test of understanding.

**Cadence target:** one rung every 1–2 weeks of focused evenings. Labs 03–04 (Raft) are
the big ones — budget 2–3 weeks each and expect to rewrite.

---

## Phase 0 — Foundations (read, don't build)

Before Lab 01, internalize four things. These are the load-bearing mental models; every
later bug traces back to one of them.

- **The 8 fallacies of distributed computing.** Why "the network is reliable" and "latency
  is zero" quietly wreck naive designs. → [`docs/notes/00-fallacies-of-distributed-computing.md`](notes/00-fallacies-of-distributed-computing.md)
- **Time & ordering.** There is no global "now." Physical clocks drift; you order events
  with logical clocks (Lamport) and vector clocks. *Happens-before* is the only ordering
  you actually have.
- **Two impossibility results**, understood at the intuition level:
  - **FLP** — in an asynchronous network, no deterministic protocol can guarantee
    consensus if even one node can fail. (Why Raft uses randomized timeouts to sidestep it
    in practice.)
  - **CAP** — under a network *partition*, you choose availability **or** linearizable
    consistency; you cannot have both. Then the sharper lens: **PACELC** — *else*, when
    there's no partition, you still trade latency vs consistency.
- **Consistency models as a spectrum:** linearizable → sequential → causal → eventual.
  Know what each guarantees and what it costs.

**Deliverable:** a note in `docs/notes/` restating CAP *correctly* (it is not "pick 2 of 3")
and placing Raft on the consistency spectrum.

---

## Lab 01 — Networked KV + chaos harness

**Goal.** A key-value server reachable only across an RPC boundary, plus a client that
retries, plus a chaos layer that drops / duplicates / delays messages. Rediscover — by
being burned — *why* idempotency keys exist, from the implementer's side.

**Concepts:** RPC, request/response, timeouts, retries, at-least-once vs at-most-once vs
exactly-once, **idempotency / deduplication at the wire**, request IDs.

**Invariant:** under arbitrary duplication and reordering of client requests, each logical
`Put` is applied **at most once**, and the store's final state equals the state of the
serial history the client intended.

**Acceptance test — `TestDuplicatesUnderChaos`:** fire N `Put`s through the chaos proxy;
assert the final state is correct **and** no `Put` was applied twice. Fails before you add
dedup; passes after.

**Payments anchor:** this *is* the gateway idempotency-key problem you already ship — now
you own both sides of it.

**Done when:** acceptance test green under `-race`, at every chaos level, with a short note
on why a client-supplied stable request ID (not a fresh UUID per attempt) is the crux.

---

## Lab 02 — Naive primary/backup replication

**Goal.** Put one primary in front of two backups. Replicate writes. Then break it on
purpose and watch consistency tear.

**Concepts:** replication, primary/backup, synchronous vs asynchronous replication,
staleness, read-your-writes, why a backup can serve a value the primary already
overwrote, split-brain (two nodes both think they're primary).

**Invariant to *attempt* (and watch fail):** a read never returns a value older than a
write the same client already acknowledged.

**Acceptance test:** demonstrate a **stale read** and a **split-brain** scenario with
deterministic tests, then show which naive fixes (sync replication, a fencing token)
close which gap — and which they *don't*.

**The lesson:** replication without consensus cannot survive partitions. This failure is
the motivation for Raft. Don't fix it here — feel the pain, then climb.

---

## Lab 03 — Raft: leader election

**Goal.** Implement the first of Raft's three sub-problems: electing exactly one leader,
and re-electing when it dies.

**Concepts:** the three server states (leader / follower / candidate), **terms** as a
logical clock, `RequestVote` RPC, randomized election timeouts, heartbeats
(`AppendEntries` with no entries), split votes, **majority quorum** (why ⌊N/2⌋+1 is the
magic number and what it buys you).

**Invariant (Election Safety):** at most one leader can be elected in a given term.

**Acceptance tests:**
- elect a leader from a cold start;
- re-elect after the leader is partitioned away;
- no two leaders in the same term, ever, under randomized timing;
- old leader rejoining a higher term steps down.

**Done when:** the cluster elects and re-elects reliably under partitions and message loss,
`-race` clean, with a note explaining *why quorum overlap* guarantees a single leader.

---

## Lab 04 — Raft: log replication + safety

**Goal.** The heart of the whole repo. Replicate an ordered log across the cluster and
prove committed entries can never be lost or diverge.

**Concepts:** the replicated log, `AppendEntries` consistency check, the **Log Matching
Property**, commit index & `lastApplied`, the **Leader Completeness** and **State Machine
Safety** properties, why Raft only commits entries from the current term directly (the
Figure-8 subtlety).

**Invariant (State Machine Safety):** if any server has applied a log entry at a given
index, no other server ever applies a *different* entry at that index.

**Acceptance tests (mirror the 6.824 spirit):**
- agreement with all peers up;
- agreement despite follower disconnects/reconnects;
- no divergence when a leader with uncommitted entries is deposed;
- correct behavior across the Figure-8 scenario;
- recovery after every node has restarted.

**Done when:** you have a Raft that keeps a single consistent log through arbitrary
partitions, crashes, and restarts. This is the milestone that makes you dangerous.

---

## Lab 05 — Fault-tolerant KV on Raft

**Goal.** Build a linearizable key-value service *on top of* your Raft log. Clients see a
single, consistent, always-available store.

**Concepts:** replicated state machines, driving a state machine from the committed log,
**linearizability** as the guarantee, **exactly-once** client semantics on top of an
at-least-once log (dedup returns from Lab 01!), log compaction & **snapshots** to bound
disk, leader-only reads vs read leases.

**Invariant:** the externally observed history of the KV store is linearizable — there
exists a single total order of operations consistent with real-time and each client's
program order.

**Acceptance tests:** linearizability checker over concurrent clients under partitions;
correct dedup of retried client ops (no double-apply); snapshot + restore preserves state;
service stays available as long as a majority survives.

**Payments/healthcare anchor:** this is the shape of a system that must never double-charge
and never lose a record — now proven, not hoped.

---

## Lab 06 — Sharding + live reconfiguration *(stretch)*

**Goal.** Scale horizontally: partition the keyspace across multiple Raft groups, with a
controller that rebalances shards live, without downtime or lost writes.

**Concepts:** sharding / partitioning, a shard controller (itself Raft-replicated),
configuration changes, handing off shards between groups atomically, at-most-once shard
migration, cross-shard correctness.

**Invariant:** during any reconfiguration, no key is served by two groups at once, and no
write acknowledged before the move is lost after it.

**Done when:** the cluster resizes and rebalances under load while linearizability holds
per shard.

---

## After the ladder — case studies

With the mechanisms in your hands, read real systems and map them back:

- **etcd / Consul** — Raft in production; compare their log & snapshot handling to yours.
- **Kafka** — the log as a first-class primitive; ISR replication vs Raft.
- **Postgres streaming replication** — sync vs async, and what failover really costs.
- **Amazon Dynamo** (the paper) — the *other* branch: quorums, vector clocks, eventual
  consistency, hinted handoff. The AP counterpart to Raft's CP.
- **Google Spanner** — TrueTime and externally-consistent transactions at global scale.
- **Stripe's idempotency** — your Lab 01, at industrial scale.

**Deliverable:** one note per system in `docs/notes/`, each answering: *what invariant does
it protect, what does it trade away, and which lab does it most resemble?*

---

## Reference library

| Resource | Use it for |
|----------|------------|
| *Designing Data-Intensive Applications* — Kleppmann | The canonical map of the whole territory. Read alongside every lab. |
| *In Search of an Understandable Consensus Algorithm* — Ongaro & Ousterhout | The Raft paper. Labs 03–04 implement it. Read Figures 2 & 4 until they're boring. |
| MIT 6.5840 (formerly 6.824) lecture notes & labs | Structural inspiration; the acceptance-test spirit. |
| *Time, Clocks, and the Ordering of Events* — Lamport | Phase 0 ordering intuition. |
| Jepsen analyses (aphyr.com) | How real systems violate the guarantees they claim. Read after Lab 05. |

---

## Definition of mastery (the exit criteria)

You've mastered this material when you can, without notes:

1. Implement Raft leader election and log replication from scratch.
2. State the CAP/PACELC trade-off precisely and place any system on it.
3. Explain why a given consistency model requires a given coordination cost.
4. Design an exactly-once client protocol over an at-least-once transport.
5. Read a new distributed system's docs and immediately name the invariant it protects and
   the one it sacrifices.

That's the target. The ladder gets you there one broken invariant at a time.
