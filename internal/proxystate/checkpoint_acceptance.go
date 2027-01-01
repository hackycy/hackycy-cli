//go:build acceptance

package proxystate

// Checkpoint lets an acceptance subprocess pause on a durable boundary.
var Checkpoint = func(string) {}

func checkpoint(step string) { Checkpoint(step) }
