package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: CPUeater <cgroup folder>")
		os.Exit(1)
	}
	group := os.Args[1]

	limit, err := readLimit(group)
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	fmt.Println("watching for 10 seconds...")
	rates, err := measure(group, 10*time.Second)
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	fmt.Println("machine:  ", runtime.NumCPU(), "CPUs")
	if limit == 0 {
		fmt.Println("limit:     none")
	} else {
		fmt.Printf("limit:     %.2f CPUs\n", limit)
	}
	fmt.Printf("used:      %.2f CPUs\n", rates.Used)
	fmt.Printf("throttled: %.0f%% of periods\n", rates.Throttled)
}
