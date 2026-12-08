package main

import (
	"context"
	"strings"
	"testing"
)

func TestWorkspaceInputEditing(t *testing.T) {
	m := newWorkspace("https://example.test")
	m.authorized = true
	m.handle(keyLeft)
	m.handle(keyRight)
	if !m.authorized {
		t.Fatal("cursor movement revoked authorization")
	}
	m.handle(1)
	m.handle('x')
	if m.target != "x" || m.authorized {
		t.Fatal("replacement did not update target and authorization")
	}
	m.handle(keyHome)
	m.handle('a')
	m.handle(keyEnd)
	m.handle('b')
	m.handle(keyLeft)
	m.handle(keyDelete)
	m.handle(127)
	if m.target != "a" {
		t.Fatalf("unexpected edited value: %q", m.target)
	}
	m.handle(21)
	if m.target != "" {
		t.Fatal("clear failed")
	}
	m.focus = 1
	m.handle(1)
	m.handle('z')
	m.handle('8')
	if m.workers != "8" {
		t.Fatalf("numeric input accepted text: %q", m.workers)
	}
	m.running = true
	m.handle(21)
	if m.workers != "8" {
		t.Fatal("disabled input changed")
	}
	m.focus = 6
	m.selected, m.detailOffset = 3, 2
	m.handle('g')
	if m.search != "g" || m.selected != 0 || m.detailOffset != 0 {
		t.Fatal("search did not update during scan")
	}
}

func TestWorkspaceInputMouseAndLongValue(t *testing.T) {
	m := newWorkspace("abcdefgh")
	m.handleMouse(workspaceMouse{x: 5, y: 6}, 120, 25)
	m.handle('X')
	if m.target != "abXcdefgh" {
		t.Fatalf("mouse cursor inserted at wrong position: %q", m.target)
	}
	m.target = strings.Repeat("a", 100) + "TAIL"
	m.handle(keyEnd)
	if !strings.Contains(m.renderInput(0, 22), "T") {
		t.Fatal("long input did not scroll to cursor")
	}
}

func TestWorkspaceInputEscapeKeys(t *testing.T) {
	keys := make(chan workspaceInput, 5)
	readWorkspaceKeys(context.Background(), strings.NewReader("\x1b[H\x1b[4~\x1b[3~"), keys)
	for _, want := range []rune{keyHome, keyEnd, keyDelete} {
		if got := <-keys; got.key != want {
			t.Fatalf("key = %v, want %v", got.key, want)
		}
	}
}
