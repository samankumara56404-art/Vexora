//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os/exec"
)

var errWin = errors.New("Windows only")

func protect([]byte) ([]byte, error)   { return nil, errWin }
func unprotect([]byte) ([]byte, error) { return nil, errWin }
func openFile(string) error            { return nil }
func checkGame() error                 { return errNoGame }
func verifySignature(string) error     { return errWin }
func register(string) error            { return errWin }

func openWindow(url, _ string) (*exec.Cmd, error) { fmt.Println(url); return nil, nil }
func fatal(msg string)                            { fmt.Println(msg) }
