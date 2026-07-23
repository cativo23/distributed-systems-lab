# Note 00 — The 8 fallacies of distributed computing

> Concept notes are how I prove I understand something: restated in my own words, not
> copied. This one is seeded; the rest I write as I climb the ladder.

The fallacies (Deutsch & Gosling, Sun Microsystems) are the false assumptions that make a
naive distributed design fall apart in production. Every later lab breaks because one of
these was quietly assumed true.

1. **The network is reliable.** Messages are dropped, duplicated, and delivered out of
   order. → *Lab 01 makes this the whole point.*
2. **Latency is zero.** Remote calls are orders of magnitude slower than local; a chatty
   design dies under real RTTs.
3. **Bandwidth is infinite.** Payload size and fan-out matter; replication cost is real.
4. **The network is secure.** Boundaries are hostile; authenticate and encrypt.
5. **Topology doesn't change.** Nodes join, leave, and get repartitioned; addresses move.
6. **There is one administrator.** Coordination and config drift across owners.
7. **Transport cost is zero.** Serialization, connection setup, and marshalling aren't free.
8. **The network is homogeneous.** Mixed protocols, versions, and hardware (you've lived
   this: REST + SOAP/XML + ISO 8583 in one payment processor).

## Why they anchor the whole lab

The single most consequential one for this repo is **#1**. Once you accept that the network
drops and duplicates messages, three things follow immediately:

- A timeout tells you *nothing* about whether the request, the response, or neither
  arrived — so clients must **retry**.
- Retries mean the server sees **duplicates** — so it must **deduplicate**.
- Dedup requires a **stable request ID** and an **atomic check-and-apply**, or two
  concurrent retries both slip through.

That chain *is* Lab 01. Everything above the wire — replication, consensus, linearizable
KV — is built on surviving #1 honestly.

## Open question to answer in my own words (Phase 0 deliverable)

- State CAP **correctly** (it is not "pick 2 of 3" — it's: *under a partition*, choose
  availability or linearizability). Then place Raft on the consistency spectrum and explain
  the PACELC *else* branch.
