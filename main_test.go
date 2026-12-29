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
	file := func(w, h int) []byte {
		var buf bytes.Buffer
		png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, w, h)))
		return buf.Bytes()
	}
	out, err := buildPack(file(64, 64), builtin(0), d, false)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(out)
	if err != nil || len(z.File) != 5 {
		t.Fatal("bad pack", err)
	}
	z.Close() // Windows cannot delete open files
	if _, err := buildPack(file(10, 10), builtin(0), d, false); err == nil {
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
	if checkPNG(builtin(0)[:40], [2]uint32{64, 32}) == nil {
		t.Fatal("accepted damaged PNG")
	}
}

// Versions before 1.21.120 keep settings in the UWP folder.
func TestFindsOldVersionSettings(t *testing.T) {
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	t.Setenv("APPDATA", t.TempDir())
	dir := filepath.Join(local, "Packages", "Microsoft.MinecraftUWP_8wekyb3d8bbwe", "LocalState", "games", "com.mojang", "minecraftpe")
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "options.txt"), []byte("gfx_vsync:1\n"), 0o600)
	if got := findOptions(); len(got) != 1 {
		t.Fatal(got)
	}
}
