package migrate

import "errors"

func mkfifo(string) error { return errors.New("not on Windows") }
