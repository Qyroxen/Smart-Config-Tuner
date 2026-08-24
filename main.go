package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	workers := 4
	bufferSize := 256
	timeout := 30
	if len(os.Args) > 1 {
		workers, _ = strconv.Atoi(os.Args[1])
	}
	if len(os.Args) > 2 {
		bufferSize, _ = strconv.Atoi(os.Args[2])
	}
	if len(os.Args) > 3 {
		timeout, _ = strconv.Atoi(os.Args[3])
	}
	fmt.Println("Smart Config Tuner")
	fmt.Println("==================")
	score := 0.0
	if workers >= 4 && workers <= 16 {
		fmt.Printf("  [OK]   Workers: %d\n", workers)
		score += 1
	} else {
		fmt.Printf("  [WARN] Workers: %d (recommended: 4-16)\n", workers)
	}
	if bufferSize >= 128 && bufferSize <= 1024 {
		fmt.Printf("  [OK]   Buffer: %d\n", bufferSize)
		score += 1
	} else {
		fmt.Printf("  [WARN] Buffer: %d (recommended: 128-1024)\n", bufferSize)
	}
	if timeout >= 10 && timeout <= 120 {
		fmt.Printf("  [OK]   Timeout: %ds\n", timeout)
		score += 1
	} else {
		fmt.Printf("  [WARN] Timeout: %ds (recommended: 10-120)\n", timeout)
	}
	optimalWorkers := int(math.Min(16, math.Max(4, float64(workers))))
	optimalBuffer := int(math.Min(1024, math.Max(128, float64(bufferSize))))
	fmt.Printf("\nOptimal config: workers=%d buffer=%d timeout=30\n", optimalWorkers, optimalBuffer)
	fmt.Printf("Score: %.0f/3\n", score)
}