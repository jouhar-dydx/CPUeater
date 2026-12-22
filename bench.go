package main

import (
	"fmt"
	"slices"
	"time"
)

// bench acts like a small web server. It answers 100 requests that all need
// the same work, and prints how long the users had to wait.
func bench() {
	var waits []time.Duration
	for range 100 {
		start := time.Now()
		work()
		waits = append(waits, time.Since(start))
		time.Sleep(200 * time.Millisecond)
	}

	slices.Sort(waits)
	fmt.Println("p50:", waits[49].Milliseconds(), "ms (half of the requests took this long or less)")
	fmt.Println("p99:", waits[98].Milliseconds(), "ms (99 of the 100 requests took this long or less)")
}

// work always does the same 25 million small steps, so a longer wait can
// only come from the CPU, not from the request.
//
//go:noinline
func work() uint64 {
	x := uint64(1)
	for range 25_000_000 {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	return x
}
