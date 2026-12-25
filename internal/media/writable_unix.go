//go:build unix

package media

import "syscall"

// writable returns nil when this process may add files to dir.
func writable(dir string) error {
	const writeAndEnter = 0x2 | 0x1 // W_OK | X_OK
	return syscall.Access(dir, writeAndEnter)
}
