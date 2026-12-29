// VEXORA: FPS settings, cape packs, Microsoft sign-in. Never injects into the game.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Set at build time: -ldflags "-X main.clientID=<your Azure app ID>"
var clientID = ""

const (
	ms    = "https://login.microsoftonline.com/consumers/oauth2/v2.0"
	scope = "XboxLive.signin offline_access"
)

// Changed only when options.txt already has the key.
var fps = map[string]string{
	"gfx_vsync": "0", "gfx_max_framerate": "0", "gfx_msaa": "1",
	"gfx_fancygraphics": "0", "gfx_fancyskies": "0",
	"gfx_smoothlighting": "0", "gfx_transparentleaves": "0",
}

func appDir() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return "", errors.New("LOCALAPPDATA is not set")
	}
	d := filepath.Join(base, "Vexora")
	return d, os.MkdirAll(d, 0o700)
}

func atomicWrite(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), "tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// ---------- FPS ----------
func findOptions() (found []string) {
	add := func(base string, parts ...string) {
		if base == "" {
			return
		}
		m, _ := filepath.Glob(filepath.Join(append([]string{base}, parts...)...))
		found = append(found, m...)
	}
	for _, e := range []string{"Minecraft Bedrock", "Minecraft Bedrock Preview"} {
		add(os.Getenv("APPDATA"), e, "Users", "*", "games", "com.mojang", "minecraftpe", "options.txt")
	}
	for _, p := range []string{"Microsoft.MinecraftUWP", "Microsoft.MinecraftWindowsBeta"} {
		add(os.Getenv("LOCALAPPDATA"), "Packages", p+"_8wekyb3d8bbwe", "LocalState", "games", "com.mojang", "minecraftpe", "options.txt")
	}
	return
}

func tune(path string) ([]string, error) {
	orig, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.SplitAfter(string(orig), "\n")
	var changes []string
	for i, line := range lines {
		body := strings.TrimRight(line, "\r\n")
		key, val, ok := strings.Cut(body, ":")
		if !ok {
			continue
		}
		nv, want := fps[key]
		if n, err := strconv.Atoi(val); key == "gfx_viewdistance" && err == nil && n > cfg.MaxViewDistance {
			nv, want = strconv.Itoa(cfg.MaxViewDistance), true
		}
		if want && nv != val {
			lines[i] = key + ":" + nv + line[len(body):]
			changes = append(changes, key+": "+val+" -> "+nv)
		}
	}
	if len(changes) == 0 {
		return nil, nil
	}
	backup := path + ".backup"
	if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
		if err := atomicWrite(backup, orig); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	return changes, atomicWrite(path, []byte(strings.Join(lines, "")))
}

// restore puts back only the keys VEXORA changes; later in-game changes stay.
func restore(path string) error {
	old, err := os.ReadFile(path + ".backup")
	if err != nil {
		return err
	}
	cur, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	prev := map[string]string{}
	for _, line := range strings.Split(string(old), "\n") {
		key, val, ok := strings.Cut(strings.TrimRight(line, "\r"), ":")
		if _, ours := fps[key]; ok && (ours || key == "gfx_viewdistance") {
			prev[key] = val
		}
	}
	lines := strings.SplitAfter(string(cur), "\n")
	for i, line := range lines {
		body := strings.TrimRight(line, "\r\n")
		key, _, ok := strings.Cut(body, ":")
		if val, found := prev[key]; ok && found {
			lines[i] = key + ":" + val + line[len(body):]
		}
	}
	if err := atomicWrite(path, []byte(strings.Join(lines, ""))); err != nil {
		return err
	}
	return os.Remove(path + ".backup")
}

func optimize(undo bool) error {
	files := findOptions()
	if len(files) == 0 {
		return errors.New("no options.txt found. Start Minecraft once, close it, and retry")
	}
	for _, p := range files {
		say(p)
		if undo {
			if err := restore(p); err != nil {
				say("  not restored: " + err.Error())
			} else {
				say("  restored")
			}
			continue
		}
		c, err := tune(p)
		if err != nil {
			return err
		}
		if len(c) == 0 {
			say("  already tuned")
		}
		for _, s := range c {
			say("  " + s)
		}
	}
	return nil
}

// ---------- Capes ----------
func checkPNG(d []byte, sizes ...[2]uint32) error {
	if len(d) > 1<<20 {
		return errors.New("image is larger than 1 MB")
	}
	if len(d) < 24 || string(d[:8]) != "\x89PNG\r\n\x1a\n" || string(d[12:16]) != "IHDR" {
		return errors.New("that is not a PNG image")
	}
	got := [2]uint32{binary.BigEndian.Uint32(d[16:20]), binary.BigEndian.Uint32(d[20:24])}
	for _, s := range sizes {
		if got == s {
			if _, err := png.Decode(bytes.NewReader(d)); err != nil {
				return fmt.Errorf("damaged PNG: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("image size is %v, expected %v", got, sizes)
}

func newUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func buildPack(skin, cape []byte, dir string, slim bool) (string, error) {
	if err := checkPNG(skin, [2]uint32{64, 64}, [2]uint32{64, 32}); err != nil {
		return "", fmt.Errorf("skin: %w", err)
	}
	if err := checkPNG(cape, [2]uint32{64, 32}); err != nil {
		return "", fmt.Errorf("cape: %w", err)
	}
	tag := "cape_" + newUUID()[:8]
	geo := "geometry.humanoid.custom"
	if slim {
		geo += "Slim"
	}
	v := []int{1, 0, 0}
	manifest, _ := json.Marshal(map[string]any{
		"format_version": 1,
		"header":         map[string]any{"name": tag, "uuid": newUUID(), "version": v},
		"modules":        []any{map[string]any{"type": "skin_pack", "uuid": newUUID(), "version": v}},
	})
	skins, _ := json.Marshal(map[string]any{
		"serialize_name": tag, "localization_name": tag,
		"skins": []any{map[string]string{"localization_name": "me", "type": "free",
			"geometry": geo, "texture": "skin.png", "cape": "cape.png"}},
	})
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range []struct {
		name string
		data []byte
	}{
		{"manifest.json", manifest}, {"skins.json", skins},
		{"texts/en_US.lang", []byte(fmt.Sprintf("skinpack.%s=My Cape\nskin.%s.me=My Skin with Cape\n", tag, tag))},
		{"skin.png", skin}, {"cape.png", cape},
	} {
		w, err := z.Create(f.name)
		if err != nil {
			return "", err
		}
		if _, err := w.Write(f.data); err != nil {
			return "", err
		}
	}
	if err := z.Close(); err != nil {
		return "", err
	}
	out := filepath.Join(dir, tag+".mcpack")
	return out, atomicWrite(out, buf.Bytes())
}

// ---------- Microsoft sign-in (device code; the password never reaches this app) ----------
var client = &http.Client{
	Timeout:       20 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type reply struct {
	Error         string `json:"error"`
	AccessToken   string `json:"access_token"`
	RefreshToken  string `json:"refresh_token"`
	DeviceCode    string `json:"device_code"`
	Message       string `json:"message"`
	Interval      int    `json:"interval"`
	ExpiresIn     int    `json:"expires_in"`
	Token         string
	XErr          int64
	DisplayClaims struct {
		Xui []struct {
			Gtg string `json:"gtg"`
		} `json:"xui"`
	}
}

func post(target, ctype string, body []byte) (r reply, err error) {
	req, err := http.NewRequest("POST", target, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", ctype)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("x-xbl-contract-version", "1")
	res, err := client.Do(req) // TLS certificates are verified
	if err != nil {
		return
	}
	defer res.Body.Close()
	derr := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&r)
	if res.StatusCode != 200 && r.Error == "" {
		r.Error = fmt.Sprintf("HTTP %d (XErr %d)", res.StatusCode, r.XErr)
	} else if res.StatusCode == 200 {
		err = derr
	}
	return
}

func form(path string, v url.Values) (reply, error) {
	return post(ms+path, "application/x-www-form-urlencoded", []byte(v.Encode()))
}

func xbox(target, relying string, props map[string]any) (reply, error) {
	b, _ := json.Marshal(map[string]any{"Properties": props, "RelyingParty": relying, "TokenType": "JWT"})
	return post(target, "application/json", b)
}

func gamertag(access string) (string, error) {
	x, err := xbox("https://user.auth.xboxlive.com/user/authenticate", "http://auth.xboxlive.com",
		map[string]any{"AuthMethod": "RPS", "SiteName": "user.auth.xboxlive.com", "RpsTicket": "d=" + access})
	if err != nil {
		return "", err
	}
	if x.Token == "" {
		return "", errors.New("Xbox sign-in failed: " + x.Error)
	}
	s, err := xbox("https://xsts.auth.xboxlive.com/xsts/authorize", "http://xboxlive.com",
		map[string]any{"SandboxId": "RETAIL", "UserTokens": []string{x.Token}})
	if err != nil {
		return "", err
	}
	if len(s.DisplayClaims.Xui) == 0 {
		return "", errors.New("Xbox profile unavailable: " + s.Error)
	}
	return s.DisplayClaims.Xui[0].Gtg, nil
}

func deviceLogin(cid string) (reply, error) {
	s, err := form("/devicecode", url.Values{"client_id": {cid}, "scope": {scope}})
	if err != nil {
		return s, err
	}
	if s.DeviceCode == "" {
		return s, errors.New("sign-in failed: " + s.Error)
	}
	say(s.Message)
	wait := max(s.Interval, 5)
	end := time.Now().Add(time.Duration(s.ExpiresIn) * time.Second)
	for time.Now().Before(end) {
		time.Sleep(time.Duration(wait) * time.Second)
		r, err := form("/token", url.Values{"client_id": {cid}, "device_code": {s.DeviceCode},
			"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}})
		if err != nil {
			return r, err
		}
		switch {
		case r.AccessToken != "":
			return r, nil
		case r.Error == "slow_down":
			wait += 5
		case r.Error != "authorization_pending":
			return r, errors.New("sign-in failed: " + r.Error)
		}
	}
	return s, errors.New("sign-in code expired")
}

func signIn(dir, typedID string) error {
	if _, err := protect([]byte("test")); err != nil {
		return err
	}
	cid := clientID
	idFile := filepath.Join(dir, "client_id.txt")
	if cid == "" {
		if b, err := os.ReadFile(idFile); err == nil {
			cid = strings.TrimSpace(string(b))
		} else {
			cid = strings.TrimSpace(typedID)
		}
		if !regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`).MatchString(cid) {
			os.Remove(idFile)
			return errors.New("that is not a client ID")
		}
		if err := atomicWrite(idFile, []byte(cid)); err != nil {
			return err
		}
	}
	tokenFile := filepath.Join(dir, "token.bin")
	var r reply
	if enc, err := os.ReadFile(tokenFile); err == nil {
		if old, err := unprotect(enc); err == nil {
			r, err = form("/token", url.Values{"client_id": {cid}, "grant_type": {"refresh_token"},
				"refresh_token": {string(old)}, "scope": {scope}})
			if err != nil {
				return err
			}
		}
	}
	if r.AccessToken == "" {
		var err error
		if r, err = deviceLogin(cid); err != nil {
			return err
		}
	}
	enc, err := protect([]byte(r.RefreshToken))
	if err != nil {
		return err
	}
	if err := atomicWrite(tokenFile, enc); err != nil {
		return err
	}
	name, err := gamertag(r.AccessToken)
	if err != nil {
		return err
	}
	say("Signed in as " + name)
	return nil
}

func signOut(dir string) error {
	for _, name := range []string{"token.bin", "client_id.txt"} {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	say("Saved login deleted.")
	return nil
}

func main() {
	dir, err := appDir()
	if err == nil {
		cfg = loadConfig(configURL)
		err = runUI(dir)
	}
	if err != nil {
		fatal("VEXORA could not start: " + err.Error())
	}
}
