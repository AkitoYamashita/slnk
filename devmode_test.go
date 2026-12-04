package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestEnableDeveloperMode(t *testing.T) {
	for _, tc := range []struct {
		name                string
		on, fail, unchanged bool
		wantErr             bool
	}{
		{name: "already enabled", on: true}, {name: "enable"},
		{name: "UAC cancelled", fail: true, wantErr: true},
		{name: "policy blocked", unchanged: true, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			on, calls := tc.on, 0
			var out bytes.Buffer
			err := enableDeveloperMode(&out, func() (bool, error) { return on, nil }, func() error {
				calls++
				if tc.fail {
					return errors.New("cancelled")
				}
				if !tc.unchanged {
					on = true
				}
				return nil
			})
			if (err != nil) != tc.wantErr {
				t.Fatal(err)
			}
			if tc.on && calls != 0 {
				t.Fatal("enabled mode modified")
			}
			if !tc.on && calls != 1 {
				t.Fatal("enable not attempted once")
			}
			if tc.wantErr && !strings.Contains(err.Error(), "fallback remains available") {
				t.Fatal(err)
			}
			if !tc.wantErr && !strings.Contains(out.String(), "enabled") {
				t.Fatal(out.String())
			}
		})
	}
}

func TestDeveloperModeCommandValidation(t *testing.T) {
	for _, args := range [][]string{
		{"windows-devmode"}, {"windows-devmode", "disable"},
		{"windows-devmode", "enable", "extra"},
	} {
		var out bytes.Buffer
		if ok, err := runCommand(args, &out, &out); ok || err == nil {
			t.Fatal(args)
		}
	}
	var out bytes.Buffer
	if ok, err := runCommand([]string{"windows-devmode", "--help"}, &out, &out); !ok || err != nil {
		t.Fatal(err)
	}
}
