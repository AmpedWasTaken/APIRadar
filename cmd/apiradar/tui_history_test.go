package main

import (
	"testing"

	"github.com/AmpedWasTaken/APIRadar/internal/crawl"
	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func TestWorkspaceHistory(t *testing.T) {
	store := &workspaceStore{name: "test", dir: t.TempDir()}
	if err := store.save(crawl.Result{Endpoints: []inventory.Endpoint{{Method: "GET", Path: "/items", Evidence: []string{"har"}}}}); err != nil {
		t.Fatal(err)
	}
	m := newWorkspace("")
	m.store = store
	if err := m.refreshHistory(); err != nil || len(m.history) != 1 {
		t.Fatalf("unexpected history: %v %v", m.history, err)
	}
	m.authorized = true
	if err := m.loadHistory(); err != nil {
		t.Fatal(err)
	}
	if len(m.entries) != 1 || m.entries[0].Path != "/items" || m.authorized {
		t.Fatalf("unexpected loaded workspace: %+v", m)
	}
	if _, err := openWorkspaceStore("../escape"); err == nil {
		t.Fatal("invalid project name accepted")
	}
}
