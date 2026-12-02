//go:build !windows

package main

import (
	"fmt"
	"io"
)

func enableWindowsDeveloperMode(_ io.Writer, _ bool) error {
	return fmt.Errorf("windows-devmode is only available on Windows")
}
