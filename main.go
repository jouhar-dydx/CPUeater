package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func main() {
	var err error
	switch {
	case len(os.Args) == 1:
		err = showAll("/sys/fs/cgroup")
	case len(os.Args) == 2 && os.Args[1] == "bench":
		bench()
	case len(os.Args) == 2:
		err = showOne(os.Args[1])
	case len(os.Args) == 3 && os.Args[1] == "eat":
		err = startEating(os.Args[2])
	default:
		err = errors.New("usage: CPUeater [cgroup folder | eat <threads> | bench]")
	}
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}

// showOne explains a single group in detail.
func showOne(group string) error {
	limit, err := readLimit(group)
	if err != nil {
		return err
	}
	fmt.Println("watching for 10 seconds...")
	rates, err := measure(group, 10*time.Second)
	if err != nil {
		return err
	}

	fmt.Println("machine:  ", runtime.NumCPU(), "CPUs")
	if limit == 0 {
		fmt.Println("limit:     none")
	} else {
		fmt.Printf("limit:     %.2f CPUs\n", limit)
	}
	fmt.Printf("used:      %.2f CPUs\n", rates.Used)
	fmt.Printf("throttled: %.0f%% of periods\n", rates.Throttled)

	cause, fix := explain(limit, rates)
	fmt.Println("cause:    ", cause)
	fmt.Println("fix:      ", fix)
	return nil
}

// startEating checks the number of threads before it uses any CPU.
func startEating(text string) error {
	threads, err := strconv.Atoi(text)
	if err != nil || threads < 1 {
		return errors.New("threads must be a number, 1 or more")
	}
	eat(threads)
	return nil
}
