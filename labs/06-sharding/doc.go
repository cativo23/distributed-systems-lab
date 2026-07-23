// Package sharding implements Lab 06 (stretch): a sharded, horizontally scalable
// KV service across multiple Raft groups, with a Raft-replicated shard
// controller performing live reconfiguration without downtime or lost writes.
//
// See README.md for the spec and acceptance tests. Implementation is written
// test-first.
package sharding
