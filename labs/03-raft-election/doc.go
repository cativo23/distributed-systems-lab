// Package raftelection implements Lab 03: Raft leader election — the first of
// Raft's three sub-problems. Terms as a logical clock, RequestVote, randomized
// election timeouts, heartbeats, and the Election Safety property (at most one
// leader per term).
//
// See README.md for the spec and acceptance tests. Implementation is written
// test-first.
package raftelection
