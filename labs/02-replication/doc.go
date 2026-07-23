// Package replication implements Lab 02: naive primary/backup replication, built
// specifically to break under partitions. It demonstrates stale reads and
// split-brain, motivating the need for consensus (Raft) in later labs.
//
// See README.md for the spec, the invariant to attempt, and the failure
// scenarios to reproduce. Implementation is written test-first.
package replication
