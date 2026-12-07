//go:build !darwin && !linux

package l0

import "errors"

// errNoFlock is every lock's refusal here: this platform has no flock(2),
// so Update (exit 2), verify and inventory --init always refuse; a file is
// written under its directory's lock only.
var errNoFlock = errors.New("regcorpus writes only under a directory's lock (flock), built for darwin and linux only")

// Lock has no flock(2) on this platform: it always refuses.
func Lock(string) (func(), error) { return nil, errNoFlock }

// TryLock has no flock(2) on this platform: it always refuses.
func TryLock(string) (func(), error) { return nil, errNoFlock }
