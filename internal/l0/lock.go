package l0

import "errors"

// ErrLocked is TryLock's refusal (errors.Is) while another holder has the
// directory's lock.
var ErrLocked = errors.New("l0: locked by another process")
