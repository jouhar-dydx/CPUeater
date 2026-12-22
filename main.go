package main

import (
	"fmt"
	"runtime"
)

func main() {

	cpu := runtime.NumCPU()
	fmt.Println("CPUeater: this machine has", cpu, "CPUs")

}
