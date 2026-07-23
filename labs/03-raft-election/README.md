# Lab 03 — Raft: leader election

> **Status:** planned · **Prereq:** Lab 02 · **Read:** Raft paper §5.1–5.2, Figure 2

## Goal
Implement Raft's first sub-problem: elect exactly one leader and re-elect when it dies.

## Concepts
Leader/follower/candidate states · terms as a logical clock · `RequestVote` · randomized
election timeouts · heartbeats · split votes · **majority quorum**.

## Invariant (Election Safety)
> At most one leader can be elected in a given term.

## Acceptance tests
- elect a leader from cold start;
- re-elect after the leader is partitioned away;
- never two leaders in the same term, under randomized timing;
- an old leader rejoining at a higher term steps down.

Full objectives: see [`docs/ROADMAP.md`](../../docs/ROADMAP.md#lab-03--raft-leader-election).
