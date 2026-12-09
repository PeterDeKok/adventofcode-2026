package aoc

import "sync"

// resetParams forgets what loadParams read, so a test can set the
// environment again.
func resetParams() {
	envOnce = sync.Once{}
	isSample = false
	params = nil
}
