package main

import (
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

//go:embed ui.html
var page []byte

var ui struct {
	sync.Mutex
	log      []string
	busy     map[string]bool
	lastSeen time.Time
	jobs     sync.WaitGroup
}

// say adds a line to the activity log shown in the window.
func say(s string) {
	ui.Lock()
	defer ui.Unlock()
	ui.log = append(ui.log, s)
	if len(ui.log) > 200 {
		ui.log = ui.log[len(ui.log)-200:]
	}
}

type action struct {
	Action, Version, Confirm, ClientID string
	Skin, Custom                       string // base64 PNG
	Cape                               int
	Slim                               bool
}

// start runs a job unless one of the same kind is already running.
func start(kind string, job func() error) bool {
	ui.Lock()
	defer ui.Unlock()
	if ui.busy == nil {
		ui.busy = map[string]bool{}
	}
	if ui.busy[kind] {
		return false
	}
	ui.busy[kind] = true
	ui.jobs.Add(1)
	go func() {
		defer ui.jobs.Done()
		if err := job(); err != nil {
			say("Error: " + err.Error())
		}
		ui.Lock()
		ui.busy[kind] = false
		ui.Unlock()
	}()
	return true
}

func makePack(dir string, a action) error {
	skin, err := base64.StdEncoding.DecodeString(a.Skin)
	if err != nil || len(skin) == 0 {
		return errors.New("choose your skin PNG first")
	}
	var cape []byte
	switch {
	case a.Custom != "":
		if cape, err = base64.StdEncoding.DecodeString(a.Custom); err != nil {
			return errors.New("could not read your cape image")
		}
	case a.Cape >= 0 && a.Cape < len(capes):
		cape = builtin(a.Cape)
	default:
		return errors.New("choose a cape first")
	}
	out, err := buildPack(skin, cape, dir, a.Slim)
	if err != nil {
		return err
	}
	say("Created " + out + " and sent it to Minecraft.")
	return openFile(out)
}

func dispatch(dir string, a action) (int, string) {
	kind, job := "work", func() error { return nil }
	switch a.Action {
	case "boost":
		job = func() error { return optimize(false) }
	case "undo":
		job = func() error { return optimize(true) }
	case "pack":
		job = func() error { return makePack(dir, a) }
	case "install":
		if a.Confirm != "INSTALL" {
			return http.StatusBadRequest, "installation was not confirmed"
		}
		job = func() error { return installVersion(dir, a.Version) }
	case "signin":
		kind, job = "login", func() error { return signIn(dir, a.ClientID) }
	case "signout":
		kind, job = "login", func() error { return signOut(dir) }
	default:
		return http.StatusBadRequest, "unknown action"
	}
	if !start(kind, job) {
		return http.StatusConflict, "please wait for the current task to finish"
	}
	return http.StatusOK, ""
}

func state(dir string) map[string]any {
	list := []map[string]string{}
	for i, c := range capes {
		list = append(list, map[string]string{"name": c.name, "rarity": c.rarity, "about": c.about,
			"png": base64.StdEncoding.EncodeToString(builtin(i))})
	}
	_, err := os.Stat(filepath.Join(dir, "client_id.txt"))
	return map[string]any{"capes": list, "news": cfg.Announcement, "donations": cfg.Donations,
		"warning": warning, "needClientID": clientID == "" && err != nil}
}

// handler serves the window. Every API call needs the per-run key, and the
// Host check blocks other websites from reaching it through DNS tricks.
func handler(dir, host, key string) http.Handler {
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.URL.Path == "/" && r.Method == http.MethodGet {
			h.Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Vexora-Key")), []byte(key)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		ui.Lock()
		ui.lastSeen = time.Now()
		ui.Unlock()
		switch r.Method + " " + r.URL.Path {
		case "GET /api/state":
			reply(w, 200, state(dir))
		case "GET /api/log":
			ui.Lock()
			defer ui.Unlock()
			reply(w, 200, map[string]any{"log": ui.log, "busy": ui.busy["work"], "login": ui.busy["login"]})
		case "GET /api/versions":
			list, err := fetchVersions()
			if err != nil {
				reply(w, 502, map[string]string{"error": err.Error()})
				return
			}
			names := []string{}
			for _, v := range list {
				names = append(names, v.name)
			}
			reply(w, 200, names)
		case "POST /api/action":
			var a action
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&a); err != nil {
				reply(w, 400, map[string]string{"error": "bad request or file too large"})
				return
			}
			code, msg := dispatch(dir, a)
			reply(w, code, map[string]string{"error": msg})
		default:
			http.NotFound(w, r)
		}
	})
}

func runUI(dir string) error {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	key := newUUID() + newUUID()
	host := l.Addr().String()
	srv := &http.Server{Handler: handler(dir, host, key), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(l)
	defer srv.Close()
	ui.lastSeen = time.Now()
	// The key goes after "#", which is never sent over the network.
	cmd, err := openWindow("http://"+host+"/#"+key, filepath.Join(dir, "window"))
	if err != nil {
		return err
	}
	closed := make(chan struct{})
	if cmd != nil {
		began := time.Now()
		go func() {
			cmd.Wait()
			// A quick exit means Edge handed the window to another process.
			if time.Since(began) > 10*time.Second {
				close(closed)
			}
		}()
	}
	for done := false; !done; {
		select {
		case <-closed:
			done = true
		case <-time.After(5 * time.Second):
			ui.Lock()
			done = time.Since(ui.lastSeen) > 3*time.Minute && !ui.busy["work"]
			ui.Unlock()
		}
	}
	// Never stop halfway through an install.
	ui.Lock()
	installing := ui.busy["work"]
	ui.Unlock()
	if installing {
		ui.jobs.Wait()
	}
	return nil
}
