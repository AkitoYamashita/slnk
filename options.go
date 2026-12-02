package main

import (
	"fmt"
	"strings"
)

type action string

const (
	status    action = "status"
	install   action = "install"
	uninstall action = "uninstall"
)

type options struct {
	Action                                    action
	Force, Help, Version, HasGroup, HasConfig bool
	Group, Config                             string
}

func parseOptions(args []string) (options, error) {
	o := options{Action: status}
	command := false
	for i := 0; i < len(args); i++ {
		s := args[i]
		switch {
		case s == "--config":
			if o.HasConfig {
				return o, fmt.Errorf("duplicate --config")
			}
			i++
			if i == len(args) {
				return o, fmt.Errorf("--config requires a path")
			}
			o.Config, o.HasConfig = args[i], true
		case s == "-h" || s == "--help":
			o.Help = true
		case s == "help" && !command:
			o.Help, command = true, true
		case s == "-V" || s == "--version":
			o.Version = true
		case s == "version" && !command:
			o.Version, command = true, true
		case s == "-f":
			o.Force = true
		case strings.HasPrefix(s, "-"):
			return o, fmt.Errorf("unknown option: %s", s)
		case !command:
			switch action(s) {
			case status, install, uninstall:
				o.Action = action(s)
			default:
				return o, fmt.Errorf("unknown command: %s", s)
			}
			command = true
		case !o.HasGroup:
			o.Group, o.HasGroup = s, true
		default:
			return o, fmt.Errorf("unexpected argument (expected one group)")
		}
	}
	if o.Force && o.Action != uninstall {
		return o, fmt.Errorf("-f is only supported by uninstall")
	}
	return o, nil
}
