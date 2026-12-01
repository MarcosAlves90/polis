//go:build unix

package precontract

import "golang.org/x/sys/unix"

// A regular file replaced by a FIFO must not block at open.
const inputOpenFlags = unix.O_NONBLOCK | unix.O_NOFOLLOW
