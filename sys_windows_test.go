package main

import (
	"errors"
	"strings"
	"testing"
)

// The build machine has no Minecraft, so the check must say "not found", not fail.
func TestCheckGameWithoutMinecraft(t *testing.T) {
	ui.log = nil
	err := checkGame()
	log := strings.Join(ui.log, "\n")
	if !errors.Is(err, errNoGame) || !strings.Contains(log, "Minecraft packages found: none") {
		t.Fatal(err, log)
	}
}
