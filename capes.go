package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strconv"
)

// Original designs, drawn in code. All free.
var capes = []struct {
	name, about, rarity string
	a, b                color.NRGBA
	pattern             func(x, y int) bool
}{
	{"Ember", "Orange flames on deep red", "Common", rgb(0x7a1f0f), rgb(0xff8c1a), func(x, y int) bool { return y > 11-(x%3) }},
	{"Tide", "Teal waves on ocean blue", "Common", rgb(0x0b3d66), rgb(0x3fd0d4), func(x, y int) bool { return (y+x/2)%5 == 0 }},
	{"Moss", "Speckled forest greens", "Common", rgb(0x24451f), rgb(0x7fae4a), func(x, y int) bool { return (x*7+y*3)%11 < 3 }},
	{"Checker", "Black and white squares", "Common", rgb(0x222222), rgb(0xdddddd), func(x, y int) bool { return (x/2+y/2)%2 == 0 }},
	{"Sunset", "Coral horizon under purple sky", "Common", rgb(0x52206b), rgb(0xff6f59), func(x, y int) bool { return y > 8 }},
	{"Frost", "Icy crossed streaks", "Rare", rgb(0xbfe6ff), rgb(0x2f6fb0), func(x, y int) bool { return x == y%10 || x == 9-y%10 }},
	{"Royal", "Gold trim on royal purple", "Rare", rgb(0x3b0d73), rgb(0xf2c14e), func(x, y int) bool { return x == 0 || x == 9 || y == 0 || y == 15 }},
	{"Creeping Vine", "A green vine climbing in the dark", "Rare", rgb(0x10210f), rgb(0x49d14f), func(x, y int) bool { return x == 4+(y/2)%3 }},
	{"Starfield", "White stars on midnight blue", "Rare", rgb(0x0a0a23), rgb(0xffffff), func(x, y int) bool { return (x*13+y*29)%23 == 0 }},
	{"Lava Core", "Molten cracks in black rock", "Legendary", rgb(0x1a0b08), rgb(0xff5a00), func(x, y int) bool { return (x*x+y*5)%13 < 3 }},
	{"Aurora", "Green northern lights", "Legendary", rgb(0x071a2b), rgb(0x5cffb0), func(x, y int) bool { return (y+(x*x)/4)%6 < 2 }},
	{"Golden Diamond", "A gold diamond on black", "Legendary", rgb(0x161616), rgb(0xffd23f), func(x, y int) bool { d := abs(2*x-9) + abs(2*y-15); return d > 6 && d < 12 }},
}

func rgb(v uint32) color.NRGBA { return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }

func abs(n int) int {
	return max(n, -n)
}

// builtin draws the 10x16 cape faces on a 64x32 texture.
func builtin(i int) []byte {
	c := capes[i]
	img := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for x := 0; x < 22; x++ { // edges
		for y := 0; y < 17; y++ {
			img.SetNRGBA(x, y, c.a)
		}
	}
	for x := 0; x < 10; x++ {
		for y := 0; y < 16; y++ {
			col := c.a
			if c.pattern(x, y) {
				col = c.b
			}
			img.SetNRGBA(1+x, 1+y, col)
			img.SetNRGBA(12+x, 1+y, col)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func chooseCape() ([]byte, error) {
	for i, c := range capes {
		fmt.Printf("%2d) %s [%s] - %s\n", i+1, c.name, c.rarity, c.about)
	}
	s := ask("Cape number, or drag your own 64x32 PNG here: ")
	if n, err := strconv.Atoi(s); err == nil {
		if n < 1 || n > len(capes) {
			return nil, errors.New("no cape with that number")
		}
		return builtin(n - 1), nil
	}
	return readPNG(s, [2]uint32{64, 32})
}
