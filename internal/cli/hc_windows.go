package cli

import "errors"

// writeTTY is not there on Windows: the restore record is sent only on Linux
// and macOS, and hookHerdrCore never gets this far.
var writeTTY = func(string, []byte) error {
	return errors.New("writing to a terminal device is not supported on Windows")
}
