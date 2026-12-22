package main

import "fmt"

// explain says why a group is throttled and what to change.
func explain(limit float64, rates Rates) (cause, fix string) {
	switch {
	case limit == 0:
		return "not throttled", "nothing, it has no limit"
	case rates.Throttled < 1:
		return "not throttled", "nothing, it fits inside its limit"
	case rates.Used >= 0.8*limit:
		return "limit too low", "raise the limit, then measure again"
	case limit < 1:
		return "short bursts", "raise the limit to 1 CPU, the most one thread can use"
	default:
		return "too many threads", fmt.Sprintf("run at most %d at the same time, or raise the limit", int(limit))
	}
}
