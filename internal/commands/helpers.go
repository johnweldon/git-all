package commands

import "runtime"

// adjustConcurrencyForNetwork caps concurrency for network operations
// to avoid overwhelming the network or remote servers.
// Default: min(4, NumCPU), Max: 4
func adjustConcurrencyForNetwork(concurrency int) int {
	if concurrency == 0 {
		return min(4, runtime.NumCPU())
	}
	if concurrency > 4 {
		return 4
	}
	return concurrency
}
