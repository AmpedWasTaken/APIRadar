package main

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func TestWorkspaceTableAndControlLayout(t *testing.T) {
	m := newWorkspace("https://example.test")
	m.entries = []inventory.Endpoint{
		{Method: "GET", Path: "/items"},
		{Method: "POST", Path: "/orders"},
	}
	ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for _, size := range [][2]int{{70, 22}, {120, 25}, {240, 100}} {
		frame := ansi.ReplaceAllString(m.render(size[0], size[1]), "")
		for _, line := range strings.Split(frame, "\r\n") {
			if utf8.RuneCountInString(line) != size[0]-1 {
				t.Fatalf("unexpected row width at %v: %q", size, line)
			}
		}
		for _, label := range []string{"[ Start scan ]", "[ Open ]", "[ Save ]", "[ History ]", "METHOD", "PATH", "[<]", "[>]"} {
			if !strings.Contains(frame, label) {
				t.Fatalf("missing label %q at %v", label, size)
			}
		}
	}
}

func TestWorkspaceControlHitTargets(t *testing.T) {
	m := newWorkspace("https://example.test")
	left, middle, right, _, _ := workspaceLayout(120, 25)
	click := func(x, y int) string {
		return m.handleMouse(workspaceMouse{x: x, y: y}, 120, 25)
	}
	if action := click(4, 13); action != "" {
		t.Fatalf("disabled scan activated: %q", action)
	}
	click(1, 12)
	if m.authorized {
		t.Fatal("panel padding toggled authorization")
	}
	click(4, 12)
	if !m.authorized || click(4, 13) != "scan" {
		t.Fatal("enabled scan did not activate")
	}
	m.running = true
	if click(4, 13) != "cancel" || click(4, 18) != "" {
		t.Fatal("incorrect running controls")
	}
	m.running = false
	if click(4, 17) != "open" || click(4, 18) != "save" {
		t.Fatal("file buttons did not activate")
	}
	m.focus = 10
	if m.handle(13) != "save" {
		t.Fatal("save button is not keyboard accessible")
	}
	start := left + middle + 2
	click(start+right/2, 4)
	if m.tab != 0 {
		t.Fatal("inspector label changed tab")
	}
	click(start+right-2, 4)
	if m.tab != 1 {
		t.Fatal("next tab button did not activate")
	}
	click(start+3, 4)
	if m.tab != 0 {
		t.Fatal("previous tab button did not activate")
	}
}
