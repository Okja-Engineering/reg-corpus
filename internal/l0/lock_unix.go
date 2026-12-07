//go:build darwin || linux

package l0

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// Lock takes an exclusive flock(2) on dir, waiting while another holder has
// it, and returns the function that releases it: Update's on a source
// directory, one Update per source at a time across processes. The lock
// belongs to the open directory, so it is released when that is closed,
// even by a crash: no lock file is left behind. It opens only a directory
// itself: not what a symlink at dir points to (O_NOFOLLOW), and never
// anything else, which fails at once, a named pipe too (O_DIRECTORY).
func Lock(dir string) (unlock func(), err error) { return flock(dir, 0) }

// TryLock is Lock without the wait: while another holder has dir it
// returns ErrLocked at once. regcorpus verify and inventory --init take it
// on registry/, so one writer at a time writes there (plan steps 14 and 19;
// ADR 0022).
func TryLock(dir string) (unlock func(), err error) { return flock(dir, syscall.LOCK_NB) }

func flock(dir string, how int) (unlock func(), err error) {
	f, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|how)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("locking %s: %w", dir, ErrLocked)
		}
		return nil, fmt.Errorf("locking %s: %w", dir, err)
	}
	return func() { f.Close() }, nil
}
