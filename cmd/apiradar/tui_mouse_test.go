package main

import (
	"context"
	"strings"
	"testing"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func TestWorkspaceMouseInput(t *testing.T) {
	keys := make(chan workspaceInput, 4)
	readWorkspaceKeys(context.Background(), strings.NewReader("\x1b[<0;4;12M\x1b[<0;4;12m\x1b[A"), keys)
	click := <-keys
	if click.mouse == nil || click.mouse.x != 4 || click.mouse.y != 12 {
		t.Fatalf("unexpected click: %+v", click)
	}
	if next := <-keys; next.key != keyUp || next.mouse != nil {
		t.Fatalf("unexpected arrow: %+v", next)
	}
	if _, ok := <-keys; ok {
		t.Fatal("unexpected mouse release event")
	}
}

func TestWorkspaceMouseNavigation(t *testing.T) {
	m := newWorkspace("https://example.test")
	m.handleMouse(workspaceMouse{x: 4, y: 12}, 120, 25)
	if !m.authorized {
		t.Fatal("authorization checkbox not selected")
	}
	if action := m.handleMouse(workspaceMouse{x: 4, y: 13}, 120, 25); action != "scan" {
		t.Fatalf("unexpected action: %q", action)
	}
	m.entries = []inventory.Endpoint{{Method: "GET", Path: "/one"}, {Method: "GET", Path: "/two"}}
	m.handleMouse(workspaceMouse{x: 40, y: 7}, 120, 25)
	if m.selected != 1 || m.focus != 5 {
		t.Fatal("endpoint not selected")
	}
	m.handleMouse(workspaceMouse{button: 64, x: 40, y: 7}, 120, 25)
	if m.selected != 0 {
		t.Fatal("wheel did not navigate")
	}
}
