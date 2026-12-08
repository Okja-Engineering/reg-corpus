package extract

import (
	"testing"
	"time"
)

// SetClock makes --stage read the date from now for the rest of t.
func SetClock(t *testing.T, now func() time.Time) {
	old := clock
	clock = now
	t.Cleanup(func() { clock = old })
}

// SetLock makes --stage take staging/'s lock with lock for the rest of t.
func SetLock(t *testing.T, lock func(dir string) (func(), error)) {
	old := lockDir
	lockDir = lock
	t.Cleanup(func() { lockDir = old })
}
