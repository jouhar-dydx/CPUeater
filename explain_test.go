package main

import "testing"

func TestExplain(t *testing.T) {
	tests := []struct {
		name  string
		limit float64
		rates Rates
		want  string
	}{
		{"no limit", 0, Rates{Used: 3, Throttled: 0}, "not throttled"},
		{"fits its limit", 2, Rates{Used: 0.5, Throttled: 0}, "not throttled"},
		{"never stops working", 0.2, Rates{Used: 0.2, Throttled: 100}, "limit too low"},
		{"one thread in bursts", 0.5, Rates{Used: 0.2, Throttled: 33}, "short bursts"},
		{"many threads at once", 2, Rates{Used: 0.6, Throttled: 40}, "too many threads"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := explain(test.limit, test.rates)
			if got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
