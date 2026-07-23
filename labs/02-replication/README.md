# Lab 02 — Naive primary/backup replication

> **Status:** planned · **Prereq:** Lab 01

## Goal
Put one primary in front of two backups, replicate writes, then break it on purpose and
watch consistency tear. The point is to *feel* why replication without consensus cannot
survive partitions — the motivation for Raft.

## Invariant (to attempt, then watch fail)
> A read never returns a value older than a write the same client already acknowledged.

## Acceptance test
Reproduce, deterministically, a **stale read** and a **split-brain** (two primaries). Then
show which naive fixes (synchronous replication, a fencing token) close which gap — and
which they don't.

Full objectives: see [`docs/ROADMAP.md`](../../docs/ROADMAP.md#lab-02--naive-primarybackup-replication).
Do **not** fix the deep problem here — climb to Raft (Lab 03).
