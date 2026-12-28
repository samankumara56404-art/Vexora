package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode"
)

// Settings the owner edits in config.json (see admin.html). No rebuild needed.
const configURL = "https://raw.githubusercontent.com/samankumara56404-art/emberlite/main/config.json"

type wallet struct {
	Coin    string `json:"coin"`
	Network string `json:"network"`
	Address string `json:"address"`
}

type config struct {
	Announcement    string   `json:"announcement"`
	MaxViewDistance int      `json:"maxViewDistance"`
	Donations       []wallet `json:"donations"`
}

var cfg = config{MaxViewDistance: 160}

var addressRe = regexp.MustCompile(`^[A-Za-z0-9:_-]{20,120}$`)

// clean strips control characters so remote text cannot manipulate the console.
func clean(s string, limit int) string {
	r := []rune(strings.Map(func(c rune) rune {
		if unicode.IsPrint(c) {
			return c
		}
		return -1
	}, s))
	return string(r[:min(len(r), limit)])
}

func parseConfig(data []byte) config {
	def := config{MaxViewDistance: 160}
	var c config
	if json.Unmarshal(data, &c) != nil {
		return def
	}
	c.Announcement = clean(c.Announcement, 200)
	if c.MaxViewDistance < 64 || c.MaxViewDistance > 512 {
		c.MaxViewDistance = def.MaxViewDistance
	}
	var ok []wallet
	for _, w := range c.Donations {
		if addressRe.MatchString(w.Address) {
			ok = append(ok, wallet{clean(w.Coin, 12), clean(w.Network, 30), w.Address})
		}
	}
	c.Donations = ok
	return c
}

func loadConfig(u string) config {
	def := config{MaxViewDistance: 160}
	hc := http.Client{Timeout: client.Timeout / 4, CheckRedirect: client.CheckRedirect}
	res, err := hc.Get(u)
	if err != nil {
		return def
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return def
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return def
	}
	return parseConfig(data)
}

func donate() {
	if len(cfg.Donations) == 0 {
		fmt.Println("Donations are not set up yet.")
		return
	}
	fmt.Println("Donations are optional and unlock nothing. Crypto payments cannot be reversed.")
	for _, w := range cfg.Donations {
		fmt.Printf("%s (%s network): %s\n", w.Coin, w.Network, w.Address)
	}
}
