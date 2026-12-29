package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Versions before 1.21.120 (including 1.16) keep settings in the UWP folder.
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
