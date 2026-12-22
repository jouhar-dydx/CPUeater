package main

import (
	"runtime"
	"sync"
	"time"
)

// eat uses CPU on purpose, in bursts: all threads work for 80 ms,
// then rest for 500 ms. It runs until you stop it.
func eat(threads int) {
	// Go normally picks a number that fits the CPU limit. We want to break it.
	runtime.GOMAXPROCS(threads)

	for {
		var wg sync.WaitGroup
		for range threads {
			wg.Go(func() { burn(80 * time.Millisecond) })
		}
		wg.Wait()
		time.Sleep(500 * time.Millisecond)
	}
}

// burn keeps one thread busy.
func burn(length time.Duration) {
	end := time.Now().Add(length)
	for time.Now().Before(end) {
	}
}
