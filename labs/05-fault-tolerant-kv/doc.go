// Package ftkv implements Lab 05: a linearizable, fault-tolerant key-value
// service driven by the Raft log from Lab 04. Replicated state machine,
// exactly-once client semantics over an at-least-once log, and snapshots for log
// compaction.
//
// See README.md for the spec and acceptance tests. Implementation is written
// test-first.
package ftkv
