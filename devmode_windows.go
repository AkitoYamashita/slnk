package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const developerModeKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock`
const developerModeValue = "AllowDevelopmentWithoutDevLicense"

func developerModeEnabled() (bool, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, developerModeKey, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer key.Close()
	value, _, err := key.GetIntegerValue(developerModeValue)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	return value == 1, err
}

func enableWindowsDeveloperMode(out io.Writer, elevatedChild bool) error {
	return enableDeveloperMode(out, developerModeEnabled, func() error {
		if !windows.GetCurrentProcessToken().IsElevated() {
			if elevatedChild {
				return fmt.Errorf("administrator approval was not granted")
			}
			if _, err := fmt.Fprintln(out, "[info] Requesting administrator approval (UAC) to enable Windows developer mode."); err != nil {
				return err
			}
			return elevateDeveloperMode()
		}
		// 組織の明示的な禁止ポリシーは変更しない。
		policy, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Policies\Microsoft\Windows\Appx`, registry.QUERY_VALUE|registry.WOW64_64KEY)
		if err == nil {
			value, _, readErr := policy.GetIntegerValue(developerModeValue)
			policy.Close()
			if readErr == nil && value == 0 {
				return fmt.Errorf("developer mode is disabled by policy")
			}
			if readErr != nil && !errors.Is(readErr, registry.ErrNotExist) {
				return readErr
			}
		} else if !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		key, _, err := registry.CreateKey(registry.LOCAL_MACHINE, developerModeKey, registry.SET_VALUE|registry.WOW64_64KEY)
		if err != nil {
			return err
		}
		defer key.Close()
		return key.SetDWordValue(developerModeValue, 1)
	})
}

// ShellExecuteExWで自分自身の専用コマンドだけを昇格し、完了を待つ。
// シェル文字列の組み立てやPowerShellへの依存を避ける。
type shellExecuteInfo struct {
	Size, Mask                        uint32
	Window                            windows.Handle
	Verb, File, Parameters, Directory *uint16
	Show                              int32
	Instance                          windows.Handle
	IDList                            uintptr
	Class                             *uint16
	ClassKey                          windows.Handle
	HotKey                            uint32
	Icon, Process                     windows.Handle
}

func elevateDeveloperMode() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	args, _ := windows.UTF16PtrFromString("windows-devmode enable --elevated")
	info := shellExecuteInfo{Mask: 0x40 | 0x100, Verb: verb, File: file, Parameters: args, Show: 0}
	info.Size = uint32(unsafe.Sizeof(info))
	proc := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	result, _, callErr := proc.Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(info)
	if result == 0 {
		return fmt.Errorf("UAC elevation failed or was cancelled: %w", callErr)
	}
	if info.Process == 0 {
		return fmt.Errorf("elevated process handle unavailable")
	}
	defer windows.CloseHandle(info.Process)
	if _, err = windows.WaitForSingleObject(info.Process, windows.INFINITE); err != nil {
		return err
	}
	var code uint32
	if err = windows.GetExitCodeProcess(info.Process, &code); err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("elevated enable failed (exit %d); check administrator permissions and organization policy", code)
	}
	return nil
}
