package main

import (
	"fmt"
	"io"
)

// OS操作を分離し、テストではレジストリやUACに触れない。
func enableDeveloperMode(out io.Writer, enabled func() (bool, error), apply func() error) error {
	on, err := enabled()
	if err != nil {
		return err
	}
	if on {
		_, err = fmt.Fprintln(out, "[SKIP] Windows developer mode is already enabled.")
		return err
	}
	if err = apply(); err != nil {
		return fmt.Errorf("cannot enable Windows developer mode: %w; junction/hardlink fallback remains available", err)
	}
	on, err = enabled()
	if err != nil {
		return err
	}
	if !on {
		return fmt.Errorf("Windows developer mode is still disabled; junction/hardlink fallback remains available")
	}
	_, err = fmt.Fprintln(out, "[ok] Windows developer mode enabled. Existing links are unchanged. Run uninstall (without -f), then install to recreate them.")
	return err
}
