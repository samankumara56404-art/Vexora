package main

import (
	"errors"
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
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func gameInstalled() bool {
	return powershell("if (-not (Get-AppxPackage Microsoft.MinecraftUWP)) { exit 1 }", "") == nil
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
