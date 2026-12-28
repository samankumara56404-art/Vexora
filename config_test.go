package main

import "testing"

func TestConfig(t *testing.T) {
	c := parseConfig([]byte(`{"announcement":"hi\u001b[2J","maxViewDistance":9999,"donations":[{"coin":"BTC","address":"bad address"}]}`))
	if c.Announcement != "hi[2J" || c.MaxViewDistance != 160 || len(c.Donations) != 0 {
		t.Fatalf("%+v", c)
	}
}

func TestCapes(t *testing.T) {
	for i := range capes {
		if len(builtin(i)) == 0 {
			t.Fatal(i)
		}
	}
}
