package main

import (
	"fmt"
)

type Input struct {
	Runs [][]float64 `json:"runs"`
}

// Frontier finds benchmark configurations that trade latency for energy without being dominated.
func Frontier(in Input) ([]int, error) {
	var zero []int
	if len(in.Runs) > 5000 {
		return zero, fmt.Errorf("use at most 5000 runs")
	}
	for _, p := range in.Runs {
		if len(p) != 2 || min(p[0], p[1]) < 0 {
			return zero, fmt.Errorf("invalid measurement pair")
		}
	}
	out := []int{}
	for i, a := range in.Runs {
		dominated := false
		for _, b := range in.Runs {
			if b[0] <= a[0] && b[1] <= a[1] && (b[0] < a[0] || b[1] < a[1]) {
				dominated = true
				break
			}
		}
		if !dominated {
			out = append(out, i)
		}
	}
	return out, nil
}
