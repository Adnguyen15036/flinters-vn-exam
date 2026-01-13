package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"flinters-vn-exam/app/config"
	"flinters-vn-exam/app/services"
)

func main() {
	// init config
	config.Init("config.yaml")

	fmt.Println("Start processing Ad Performance Aggregator")
	start := time.Now()

	// cpu profiling
	f, err := os.Create("cpu.prof")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	pprof.StartCPUProfile(f)
	defer pprof.StopCPUProfile()

	err = services.GenerateAggregateData()
	if err != nil {
		fmt.Println("error processing Ad Performance Aggregator", err)
		return
	}

	fmt.Println("End processing Ad Performance Aggregator")

	// mem profiling
	f, err = os.Create("mem.prof")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	runtime.GC() // bắt buộc
	pprof.WriteHeapProfile(f)

	elapsed := time.Since(start)
	fmt.Println("Total execution time:", elapsed)
	return
}
