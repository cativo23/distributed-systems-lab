# Lab 04 — Raft: log replication + safety

> **Status:** planned · **Prereq:** Lab 03 · **Read:** Raft paper §5.3–5.4, Figures 2 & 8

## Goal
Replicate an ordered log across the cluster and prove committed entries can never be lost
or diverge. This is the heart of the repo.

## Concepts
Replicated log · `AppendEntries` consistency check · **Log Matching Property** · commit
index & `lastApplied` · **Leader Completeness** · **State Machine Safety** · the Figure-8
current-term commit subtlety.

## Invariant (State Machine Safety)
> If any server has applied an entry at a given index, no other server ever applies a
> different entry at that index.

## Acceptance tests
Agreement with all peers up; agreement despite follower disconnect/reconnect; no
divergence when a leader with uncommitted entries is deposed; correct Figure-8 behavior;
recovery after all nodes restart.

Full objectives: see [`docs/ROADMAP.md`](../../docs/ROADMAP.md#lab-04--raft-log-replication--safety).
