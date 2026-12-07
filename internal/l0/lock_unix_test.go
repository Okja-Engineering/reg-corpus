//go:build darwin || linux

package l0

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// TestLockOpensOnlyADirectoryItself: Lock (and TryLock) takes a directory as it is at the
// path, never what a symlink there points to, and returns at once, with an
// error, for anything but a directory: a named pipe never blocks it.
func TestLockOpensOnlyADirectoryItself(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, p string)
		ok    bool
	}{
		{"a directory", func(t *testing.T, p string) {
			if err := os.Mkdir(p, 0o755); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"a named pipe", func(t *testing.T, p string) {
			if err := syscall.Mkfifo(p, 0o644); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"a regular file", func(t *testing.T, p string) {
			if err := os.WriteFile(p, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"a symlink to a directory", func(t *testing.T, p string) {
			if err := os.Symlink(t.TempDir(), p); err != nil {
				t.Fatal(err)
			}
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "src")
			tc.setup(t, p)
			type result struct {
				unlock func()
				err    error
			}
			done := make(chan result, 1)
			go func() {
				unlock, err := Lock(p)
				done <- result{unlock, err}
			}()
			select {
			case r := <-done:
				if (r.err == nil) != tc.ok {
					t.Errorf("Lock: %v; want ok %v", r.err, tc.ok)
				}
				if r.unlock != nil {
					r.unlock()
				}
			case <-time.After(5 * time.Second):
				t.Fatal("Lock did not return within 5s")
			}
		})
	}
}

// TestTryLockRefusesAHeldLock: TryLock never waits. While another holder
// (here Lock, as another process's verify or inventory --init would) holds
// the directory, it returns ErrLocked at once; once released, it takes it,
// and Lock then waits for it in turn (plan steps 14 and 19; ADR 0022).
func TestTryLockRefusesAHeldLock(t *testing.T) {
	dir := t.TempDir()
	unlock, err := Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		u, err := TryLock(dir)
		if u != nil {
			u()
		}
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, ErrLocked) {
			t.Errorf("TryLock on a held lock: %v; want ErrLocked", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("TryLock on a held lock waited")
	}
	unlock()
	unlock, err = TryLock(dir)
	if err != nil {
		t.Fatalf("TryLock once released: %v", err)
	}
	if again, err := TryLock(dir); !errors.Is(err, ErrLocked) {
		if again != nil {
			again()
		}
		t.Errorf("TryLock while TryLock holds it: %v; want ErrLocked", err)
	}
	unlock()
	for _, p := range []string{filepath.Join(dir, "nothing"), filepath.Join(dir, "f")} {
		if err := os.WriteFile(filepath.Join(dir, "f"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if u, err := TryLock(p); err == nil || errors.Is(err, ErrLocked) {
			if u != nil {
				u()
			}
			t.Errorf("TryLock(%s): %v; want an error that is not ErrLocked", p, err)
		}
	}
}
