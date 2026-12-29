package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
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

func TestParseVersions(t *testing.T) {
	const id = `"8ecef46e-e8be-473c-bfe3-db35ef3c173d"`
	got, err := parseVersions([]byte(`[["1.21.120.1",` + id + `,0],["1.16.0.2",` + id + `,0],["1.14.0.1",` + id + `,0],["1.16.0.51",` + id + `,1],["1.17.0.1","x",0]]`))
	if err != nil || len(got) != 1 || got[0].name != "1.16.0.2" {
		t.Fatal(got, err)
	}
}

func TestDownloadLink(t *testing.T) {
	u, err := downloadLink(strings.NewReader(`<a><Url>http://evil.example/x</Url><Url>` + cdnPrefix + `f?P1=1&amp;P2=2</Url></a>`))
	if err != nil || u != cdnPrefix+"f?P1=1&P2=2" {
		t.Fatal(u, err)
	}
}

func TestExtractRefusesEscape(t *testing.T) {
	d := t.TempDir()
	pkg := filepath.Join(d, "p.appx")
	f, _ := os.Create(pkg)
	z := zip.NewWriter(f)
	z.Create("../evil.txt")
	z.Close()
	f.Close()
	if extract(pkg, filepath.Join(d, "out")) == nil {
		t.Fatal("accepted unsafe path")
	}
}

// Uses the real Microsoft servers; run by the verify workflow.
func TestRealDownload(t *testing.T) {
	if os.Getenv("VEXORA_NETWORK_TEST") == "" {
		t.Skip("set VEXORA_NETWORK_TEST=1")
	}
	list, err := fetchVersions()
	if err != nil {
		t.Fatal(err)
	}
	t.Log(len(list), "versions", list[0].name, "to", list[len(list)-1].name)
	for _, v := range []version{list[0], list[len(list)-1]} {
		link, err := resolve(v.id)
		if err != nil {
			t.Fatal(v.name, err)
		}
		pkg := filepath.Join(t.TempDir(), "p.appx")
		if err := download(link, pkg); err != nil {
			t.Fatal(err)
		}
		if err := verifySignature(pkg); err != nil {
			t.Fatal(v.name, err)
		}
		out := t.TempDir()
		if err := extract(pkg, out); err != nil {
			t.Fatal(err)
		}
		if err := checkManifest(filepath.Join(out, "AppxManifest.xml")); err != nil {
			t.Fatal(err)
		}
		t.Log(v.name, "downloaded, signature valid, unpacked")
	}
}
