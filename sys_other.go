//go:build !windows

package main

import "errors"

var errWin = errors.New("Windows only")

func protect([]byte) ([]byte, error)   { return nil, errWin }
func unprotect([]byte) ([]byte, error) { return nil, errWin }
func openFile(string) error            { return nil }
func gameInstalled() bool              { return false }
func verifySignature(string) error     { return errWin }
func register(string) error            { return errWin }
