# Lab 05 — Fault-tolerant KV on Raft

> **Status:** planned · **Prereq:** Lab 04

## Goal
Build a **linearizable** key-value service on top of your Raft log. Clients see a single,
consistent, always-available store.

## Concepts
Replicated state machine · driving a state machine from the committed log ·
**linearizability** · **exactly-once** client semantics over an at-least-once log (dedup
returns from Lab 01) · log compaction & **snapshots**.

## Invariant
> The externally observed history of the store is linearizable.

## Acceptance tests
Linearizability check over concurrent clients under partitions; correct dedup of retried
client ops; snapshot + restore preserves state; available while a majority survives.

Full objectives: see [`docs/ROADMAP.md`](../../docs/ROADMAP.md#lab-05--fault-tolerant-kv-on-raft).
