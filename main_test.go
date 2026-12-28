package main

import (
	"archive/zip"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestTuneAndRestore(t *testing.T) {
	p := filepath.Join(t.TempDir(), "options.txt")
	orig := "gfx_vsync:1\r\ngfx_viewdistance:320\r\nother:x\r\n"
	os.WriteFile(p, []byte(orig), 0o600)
	if _, err := tune(p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "gfx_vsync:0\r\ngfx_viewdistance:160\r\nother:x\r\n" {
		t.Fatalf("%q", b)
	}
	if err := restore(p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != orig {
		t.Fatalf("%q", b)
	}
}

func TestPack(t *testing.T) {
	d := t.TempDir()
	png := func(n string, w, h uint32) string {
		b := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR")
		b = binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(b, w), h)
		p := filepath.Join(d, n)
		os.WriteFile(p, b, 0o600)
		return p
	}
	out, err := buildPack(png("s", 64, 64), builtin(0), d, false)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(out)
	if err != nil || len(z.File) != 5 {
		t.Fatal("bad pack", err)
	}
	z.Close() // Windows cannot delete open files
	if _, err := buildPack(png("bad", 10, 10), builtin(0), d, false); err == nil {
		t.Fatal("accepted bad cape")
	}
}
