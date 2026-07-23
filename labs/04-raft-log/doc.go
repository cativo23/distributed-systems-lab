// Package raftlog implements Lab 04: Raft log replication and safety — the core
// of the repo. AppendEntries consistency checks, the Log Matching Property,
// commit rules, and State Machine Safety (no two servers apply different entries
// at the same index).
//
// See README.md for the spec and acceptance tests. Implementation is written
// test-first.
package raftlog
