//go:build !unix

package media

import "os"

// writable only checks that dir is there: the service runs on Linux, and
// other systems build this package for the CLI.
func writable(dir string) error {
	_, err := os.Stat(dir)
	return err
}
