package config

import "runtime"

// OptimalWorkers returns the recommended file-level worker count
// based on available CPUs. File workers are I/O bound.
func OptimalWorkers() int {
	n := runtime.NumCPU()
	if n < 1 {
		return 1
	}
	return n
}

// OptimalPageWorkers returns the recommended page-level worker count.
// Page workers are CPU bound, so we cap at half the CPUs, max 4.
func OptimalPageWorkers() int {
	n := runtime.NumCPU() / 2
	if n < 1 {
		return 1
	}
	if n > 4 {
		return 4
	}
	return n
}
