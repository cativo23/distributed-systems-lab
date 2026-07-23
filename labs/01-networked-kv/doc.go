// Package kv implements Lab 01: a networked key-value store exercised through a
// chaos transport that drops, duplicates, reorders, and delays RPCs.
//
// The learning target is idempotency at the wire: a stable client request ID
// plus atomic server-side check-and-apply is what turns an at-least-once
// transport into exactly-once application. See README.md for the full spec and
// acceptance tests.
//
// Implementation is written test-first. Start with TestDuplicatesUnderChaos.
package kv
