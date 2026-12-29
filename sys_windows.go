package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

type blob struct {
	size uint32
	data *byte
}

var crypt32 = syscall.NewLazyDLL("crypt32.dll")

func dpapi(proc string, in []byte) ([]byte, error) {
	if len(in) == 0 {
		return nil, syscall.EINVAL
	}
	src := blob{uint32(len(in)), &in[0]}
	var dst blob
	r, _, err := crypt32.NewProc(proc).Call(uintptr(unsafe.Pointer(&src)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&dst)))
	if r == 0 {
		return nil, err
	}
	defer syscall.LocalFree(syscall.Handle(unsafe.Pointer(dst.data)))
	return append([]byte(nil), unsafe.Slice(dst.data, dst.size)...), nil
}

func protect(b []byte) ([]byte, error)   { return dpapi("CryptProtectData", b) }
func unprotect(b []byte) ([]byte, error) { return dpapi("CryptUnprotectData", b) }

// openFile hands the pack to Minecraft using the full path of rundll32.
func openFile(path string) error {
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe")
	return exec.Command(exe, "url.dll,FileProtocolHandler", path).Start()
}

// openWindow shows the interface in an Edge app window, or the default browser.
func openWindow(url, profile string) (*exec.Cmd, error) {
	for _, base := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		exe := filepath.Join(os.Getenv(base), "Microsoft", "Edge", "Application", "msedge.exe")
		if _, err := os.Stat(exe); err == nil {
			cmd := exec.Command(exe, "--app="+url, "--user-data-dir="+profile, "--window-size=1000,760",
				"--no-first-run", "--no-default-browser-check", "--disable-extensions", "--disable-sync")
			return cmd, cmd.Start()
		}
	}
	return nil, openFile(url)
}

func fatal(msg string) {
	text, _ := syscall.UTF16PtrFromString(msg)
	title, _ := syscall.UTF16PtrFromString("VEXORA")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
}
