package main

import (
	"strings"
	"testing"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func TestWorkspaceForm(t *testing.T) {
	m := newWorkspace("https://example.test")
	if _, err := m.config(); err == nil {
		t.Fatal("scan without authorization")
	}
	m.focus = 4
	m.handle(' ')
	if config, err := m.config(); err != nil || !config.Authorized || config.Workers != 4 {
		t.Fatalf("unexpected config: %+v %v", config, err)
	}
	m.focus = 0
	m.handle('/')
	if m.authorized {
		t.Fatal("changed target retained authorization")
	}
	m.running = true
	if m.handle(18) != "" || m.handle(3) != "cancel" {
		t.Fatal("unexpected running actions")
	}
}

func TestWorkspaceFilterAndRender(t *testing.T) {
	m := newWorkspace("")
	m.entries = []inventory.Endpoint{
		{Method: "GET", Path: "/items", Evidence: []string{"har"}},
		{Method: "POST", Path: "/orders\x1b[2J", Evidence: []string{"script-source-reference"}},
	}
	m.search = "post inferred"
	if got := m.filtered(); len(got) != 1 || got[0].Method != "POST" {
		t.Fatalf("unexpected filter: %+v", got)
	}
	view := m.render(120, 25)
	if !strings.Contains(view, "/orders") || strings.Contains(view, "\x1b[2J") {
		t.Fatal("invalid rendered terminal content")
	}
	if !strings.Contains(m.render(60, 10), "Resize terminal") {
		t.Fatal("missing small terminal fallback")
	}
}
