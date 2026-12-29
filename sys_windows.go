package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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

// powershell runs a fixed script; paths go in an environment variable, never in the script.
func powershell(script, path string) error {
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(exe, "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop'; "+script)
	// Drop an inherited PowerShell 7 module path, which breaks built-in modules.
	env := slices.DeleteFunc(os.Environ(), func(s string) bool { return strings.HasPrefix(strings.ToUpper(s), "PSMODULEPATH=") })
	cmd.Env = append(env, "VEXORA_PATH="+path)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // no console window
	out, err := cmd.CombinedOutput()
	if s := strings.TrimSpace(string(out)); s != "" {
		say(s)
	}
	return err
}

// checkGame reports why the installed game was not accepted.
func checkGame() error {
	err := powershell(`if (Get-AppxPackage -Name Microsoft.MinecraftUWP) { exit 0 }; $f = Get-AppxPackage -Name *Minecraft* | ForEach-Object { '{0} {1}' -f $_.Name, $_.Version }; if (-not $f) { $f = 'none' }; Write-Output ('Minecraft packages found: ' + ($f -join ', ')); exit 2`, "")
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 2 {
		return errNoGame
	}
	if err != nil {
		return fmt.Errorf("could not check installed apps: %w", err)
	}
	return nil
}

func verifySignature(pkg string) error {
	err := powershell(`$s = Get-AuthenticodeSignature -LiteralPath $env:VEXORA_PATH; if ($s.Status -ne 'Valid' -or $s.SignerCertificate.Subject -notmatch 'O=Microsoft Corporation') { Write-Output "$($s.Status): $($s.SignerCertificate.Subject)"; exit 1 }`, pkg)
	if err != nil {
		return errors.New("the download is not validly signed by Microsoft; not installed")
	}
	return nil
}

func register(manifest string) error {
	return powershell("Get-AppxPackage Microsoft.MinecraftUWP | Remove-AppxPackage; Add-AppxPackage -Register $env:VEXORA_PATH", manifest)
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
