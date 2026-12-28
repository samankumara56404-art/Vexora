package main

import (
	"archive/zip"
	"bytes"
	"image"
	"image/png"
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
	file := func(n string, w, h int) string {
		var buf bytes.Buffer
		png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, w, h)))
		p := filepath.Join(d, n)
		os.WriteFile(p, buf.Bytes(), 0o600)
		return p
	}
	out, err := buildPack(file("s", 64, 64), builtin(0), d, false)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(out)
	if err != nil || len(z.File) != 5 {
		t.Fatal("bad pack", err)
	}
	z.Close() // Windows cannot delete open files
	if _, err := buildPack(file("bad", 10, 10), builtin(0), d, false); err == nil {
		t.Fatal("accepted bad cape")
	}
}

func TestRestoreKeepsLaterChanges(t *testing.T) {
	p := filepath.Join(t.TempDir(), "options.txt")
	os.WriteFile(p, []byte("gfx_vsync:1\nvolume:1\n"), 0o600)
	if _, err := tune(p); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(p, []byte("gfx_vsync:0\nvolume:5\n"), 0o600)
	if err := restore(p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "gfx_vsync:1\nvolume:5\n" {
		t.Fatalf("%q", b)
	}
}

func TestDamagedPNG(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cape.png")
	os.WriteFile(p, builtin(0)[:40], 0o600)
	if _, err := readPNG(p, [2]uint32{64, 32}); err == nil {
		t.Fatal("accepted damaged PNG")
	}
}
