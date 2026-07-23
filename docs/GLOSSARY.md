# Glossary

Working vocabulary for the lab. Kept terse on purpose — a term earns a longer treatment in
`docs/notes/` when a lab forces me to actually understand it.

| Term | One-line meaning |
|------|------------------|
| **Consensus** | Getting a set of nodes to agree on a single value / ordered log despite failures. |
| **Replicated state machine** | If every node applies the same commands in the same order, they reach the same state. Reduces "stay consistent" to "agree on the log." |
| **Quorum** | A majority (⌊N/2⌋+1). Any two quorums overlap in ≥1 node — the property that makes consensus safe. |
| **Term** | Raft's logical clock; a monotonically increasing epoch with at most one leader. Used to detect and reject stale leaders. |
| **Leader / Follower / Candidate** | Raft's three server roles. Exactly one leader per term handles all writes. |
| **Log Matching Property** | If two logs contain an entry with the same index and term, the logs are identical up to that index. |
| **Commit index** | The highest log index known to be replicated on a quorum; entries ≤ it are safe to apply. |
| **Linearizability** | The strongest single-object consistency: operations appear to take effect atomically at a point between call and return, consistent with real time. |
| **Sequential consistency** | A single total order consistent with each process's program order, but not necessarily real time. |
| **Causal consistency** | Operations related by *happens-before* are seen in that order; concurrent ops may differ across nodes. |
| **Eventual consistency** | Given no new writes, replicas eventually converge. No ordering guarantee in the meantime. |
| **CAP** | Under a network **partition**, you get availability **or** linearizable consistency, not both. |
| **PACELC** | If **P**artition → **A** or **C**; **E**lse (normal operation) → **L**atency or **C**onsistency. |
| **FLP impossibility** | In a fully asynchronous network, no deterministic protocol guarantees consensus if one node may fail. Raft dodges it with randomized timeouts. |
| **Happens-before** | Lamport's partial order: the only ordering you actually have across nodes without a global clock. |
| **Lamport / vector clock** | Logical clocks that capture happens-before (vector clocks also capture concurrency). |
| **Idempotency** | Applying the same operation twice has the same effect as once. The wire-level survival kit for retries. |
| **At-least / at-most / exactly-once** | Delivery semantics. Exactly-once is an *illusion* built from at-least-once transport + dedup. |
| **Split-brain** | Two nodes both believe they're the primary/leader — the failure mode quorum + terms exist to prevent. |
| **Fencing token** | A monotonically increasing token that lets a resource reject a superseded leader's writes. |
| **Snapshot / log compaction** | Persisting state so the log can be truncated, bounding disk and recovery time. |
| **Saga** | A sequence of local transactions with compensating actions, used instead of a distributed atomic commit. |
| **Two-phase commit (2PC)** | Atomic distributed commit via prepare/commit; blocks if the coordinator fails mid-protocol. |
