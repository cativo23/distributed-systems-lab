# Lab 06 — Sharding + live reconfiguration (stretch)

> **Status:** planned (stretch) · **Prereq:** Lab 05

## Goal
Scale horizontally: partition the keyspace across multiple Raft groups, with a
Raft-replicated controller that rebalances shards live — no downtime, no lost writes.

## Concepts
Sharding/partitioning · a Raft-replicated shard controller · configuration changes ·
atomic shard handoff between groups · at-most-once migration · cross-shard correctness.

## Invariant
> During any reconfiguration, no key is served by two groups at once, and no acknowledged
> write is lost across the move.

Full objectives: see [`docs/ROADMAP.md`](../../docs/ROADMAP.md#lab-06--sharding--live-reconfiguration-stretch).
