package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/AmpedWasTaken/APIRadar/internal/crawl"
)

var workspaceName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,47}$`)

type workspaceStore struct {
	name string
	dir  string
}

func openWorkspaceStore(name string) (*workspaceStore, error) {
	if !workspaceName.MatchString(name) {
		return nil, fmt.Errorf("project name must contain 1-48 letters, digits, underscores or hyphens")
	}
	root, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, "APIRadar", "projects", name)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &workspaceStore{name: name, dir: dir}, nil
}

func (s *workspaceStore) save(result crawl.Result) error {
	file, err := os.CreateTemp(s.dir, time.Now().UTC().Format("20060102-150405.000")+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := writeJSON(file, result)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), strings.TrimSuffix(file.Name(), ".tmp")+".json")
}

func (s *workspaceStore) list() ([]string, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), ".json") {
			names = append(names, entry.Name())
		}
	}
	slices.Sort(names)
	slices.Reverse(names)
	return names[:min(len(names), 100)], nil
}

func (m *workspace) refreshHistory() error {
	names, err := m.store.list()
	if err != nil {
		return err
	}
	m.history, m.historyIndex = names, 0
	return nil
}

func (m *workspace) loadHistory() error {
	if m.store == nil || len(m.history) == 0 {
		return fmt.Errorf("no saved scan selected")
	}
	name := m.history[m.historyIndex]
	entries, err := loadReport(filepath.Join(m.store.dir, name))
	if err != nil {
		return err
	}
	m.entries = entries
	m.report = nil
	m.selected, m.detailOffset, m.tab, m.focus = 0, 0, 0, 5
	m.search = ""
	m.authorized = false
	m.status = fmt.Sprintf("Loaded %d entries from %s", len(entries), name)
	return nil
}
