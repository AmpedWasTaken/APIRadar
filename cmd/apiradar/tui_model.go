package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/crawl"
	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

type workspace struct {
	target       string
	workers      string
	pages        string
	depth        string
	authorized   bool
	focus        int
	search       string
	file         string
	entries      []inventory.Endpoint
	report       *crawl.Result
	selected     int
	tab          int
	detailOffset int
	running      bool
	progress     crawl.Progress
	status       string
	store        *workspaceStore
	history      []string
	historyIndex int
}

func newWorkspace(target string) *workspace {
	return &workspace{
		target: target, workers: "4", pages: "100", depth: "3",
		status: "Enter a URL or open an inventory.",
	}
}

func (m *workspace) config() (crawl.Config, error) {
	u, err := url.Parse(strings.TrimSpace(m.target))
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return crawl.Config{}, fmt.Errorf("enter a valid HTTP(S) URL without credentials")
	}
	if !m.authorized {
		return crawl.Config{}, fmt.Errorf("confirm authorization before starting a scan")
	}
	workers, e1 := strconv.Atoi(m.workers)
	pages, e2 := strconv.Atoi(m.pages)
	depth, e3 := strconv.Atoi(m.depth)
	if e1 != nil || e2 != nil || e3 != nil || workers < 1 || workers > 8 || pages < 1 || pages > 500 || depth < 0 || depth > 5 {
		return crawl.Config{}, fmt.Errorf("limits: workers 1-8, pages 1-500, depth 0-5")
	}
	return crawl.Config{URL: u.String(), Authorized: true, Workers: workers, MaxPages: pages, MaxDepth: depth}, nil
}

func (m *workspace) filtered() []inventory.Endpoint {
	query := strings.ToLower(strings.TrimSpace(m.search))
	if query == "" {
		return m.entries
	}
	var out []inventory.Endpoint
	for _, e := range m.entries {
		text := strings.ToLower(e.Method + " " + e.Origin + e.Path + " " + inventory.ClassifyEvidence(e.Evidence) + " " + e.RouteProfile.Family)
		match := true
		for _, word := range strings.Fields(query) {
			if !strings.Contains(text, word) {
				match = false
				break
			}
		}
		if match {
			out = append(out, e)
		}
	}
	return out
}

func (m *workspace) handle(key rune) string {
	switch key {
	case 3:
		if m.running {
			return "cancel"
		}
		return "quit"
	case 17:
		return "quit"
	case 18:
		if !m.running {
			if !m.authorized {
				m.status = "Confirm authorization before starting a scan."
				break
			}
			return "scan"
		}
	case 15:
		if !m.running {
			return "open"
		}
	case 19:
		if !m.running {
			return "save"
		}
	case 12:
		m.tab, m.focus, m.detailOffset = 4, 7, 0
	case 9:
		m.focus = (m.focus + 1) % 13
	case keyBackTab:
		m.focus = (m.focus + 12) % 13
	case 13, 10:
		if m.focus == 4 && !m.running {
			m.authorized = !m.authorized
		} else if m.focus == 5 {
			m.focus = 7
		} else if m.focus == 7 && m.tab == 4 && !m.running {
			return "history"
		} else if m.focus == 9 {
			if m.running {
				return "cancel"
			}
			return m.handle(18)
		} else if m.focus == 12 {
			return m.handle(15)
		} else if m.focus == 10 {
			return m.handle(19)
		} else if m.focus == 11 {
			return m.handle(12)
		} else {
			m.focus = (m.focus + 1) % 13
		}
	case keyUp, keyDown:
		delta := 1
		if key == keyUp {
			delta = -1
		}
		switch m.focus {
		case 5:
			m.selected = max(0, min(len(m.filtered())-1, m.selected+delta))
			m.detailOffset = 0
		case 7:
			if m.tab == 4 {
				m.historyIndex = max(0, min(len(m.history)-1, m.historyIndex+delta))
			} else {
				m.detailOffset = max(0, min(len(m.detailLines())-1, m.detailOffset+delta))
			}
		default:
			m.focus = (m.focus + delta + 13) % 13
		}
	case keyLeft, keyRight:
		if m.focus == 7 {
			delta := 1
			if key == keyLeft {
				delta = -1
			}
			m.tab = (m.tab + delta + 5) % 5
			m.detailOffset = 0
		}
	default:
		if m.focus == 4 && key == ' ' && !m.running {
			m.authorized = !m.authorized
			break
		}
		var field *string
		switch m.focus {
		case 0:
			field = &m.target
		case 1:
			field = &m.workers
		case 2:
			field = &m.pages
		case 3:
			field = &m.depth
		case 6:
			field = &m.search
		case 8:
			field = &m.file
		}
		if field == nil || (m.running && (m.focus < 5 || m.focus == 8)) {
			break
		}
		before := *field
		if key == 127 || key == 8 {
			runes := []rune(*field)
			if len(runes) > 0 {
				*field = string(runes[:len(runes)-1])
			}
		} else if key >= 32 && key <= 126 && len(*field) < 2048 {
			*field += string(key)
		}
		if *field != before {
			if m.focus == 0 {
				m.authorized = false
			}
			if m.focus == 6 {
				m.selected, m.detailOffset = 0, 0
			}
		}
	}
	return ""
}

func (m *workspace) detailLines() []string {
	if m.tab == 4 {
		if m.store == nil {
			return []string{"No project selected.", "Start with --project NAME."}
		}
		if len(m.history) == 0 {
			return []string{"No scans saved yet."}
		}
		lines := make([]string, 0, len(m.history))
		for i, name := range m.history {
			marker := "  "
			if i == m.historyIndex {
				marker = "> "
			}
			lines = append(lines, marker+strings.TrimSuffix(name, ".json"))
		}
		return lines
	}
	entries := m.filtered()
	if len(entries) == 0 {
		return []string{"No endpoints selected.", "Scan a URL or open a JSON inventory."}
	}
	e := entries[max(0, min(m.selected, len(entries)-1))]
	lines := []string{e.Method + "  " + e.Origin + e.Path, ""}
	switch m.tab {
	case 0:
		lines = append(lines, "Evidence: "+inventory.ClassifyEvidence(e.Evidence), "Family: "+e.RouteProfile.Family,
			"Structure: "+e.RouteProfile.Structure, fmt.Sprintf("HTTP status: %v", e.StatusCodes),
			fmt.Sprintf("Declared status: %v", e.DeclaredStatusCodes),
			"Media: "+strings.Join(e.MediaTypes, ", "), "Auth indicators: "+strings.Join(e.AuthIndicators, ", "))
	case 1, 2:
		fields := e.Parameters
		if m.tab == 2 {
			fields = e.ResponseFields
		}
		if len(fields) == 0 {
			lines = append(lines, "No collected fields.")
		}
		for _, p := range fields {
			required := ""
			if p.Required {
				required = " (required)"
			}
			lines = append(lines, p.In+"  "+p.Name+"  "+p.Type+required, "  Source: "+p.Source)
		}
	case 3:
		lines = append(lines, "Evidence: "+inventory.ClassifyEvidence(e.Evidence), "Types: "+strings.Join(e.Evidence, ", "))
		for _, src := range e.Sources {
			lines = append(lines, "Source: "+src)
		}
		for _, template := range e.TemplateCandidates {
			lines = append(lines, "Template: "+template)
		}
		lines = append(lines, "", "References are not verified requests.")
	}
	return lines
}

func (m *workspace) handleMouse(event workspaceMouse, width, height int) string {
	left, middle, right, body, ok := workspaceLayout(width, height)
	if !ok || event.y < 3 || event.y >= body+3 || event.x < 1 || event.x > left+middle+right+2 {
		return ""
	}
	row := event.y - 3
	if event.x <= left {
		if event.button != 0 || event.x < 2 || event.x >= left {
			return ""
		}
		switch row {
		case 3:
			m.focus = 0
		case 5, 6, 7:
			m.focus = row - 4
		case 9:
			m.focus = 4
			return m.handle(' ')
		case 10:
			m.focus = 9
			return m.handle(13)
		case 13:
			m.focus = 8
		case 14:
			m.focus = 12
			return m.handle(15)
		case 15:
			m.focus = 10
			return m.handle(19)
		case 16:
			return m.handle(12)
		}
		return ""
	}
	if event.x > left+1 && event.x <= left+middle+1 {
		if event.button == 64 || event.button == 65 {
			m.focus = 5
			if event.button == 64 {
				return m.handle(keyUp)
			}
			return m.handle(keyDown)
		}
		if event.button != 0 {
			return ""
		}
		if row == 1 && event.x > left+2 && event.x < left+middle+1 {
			m.focus = 6
		} else if row >= 3 {
			entries := m.filtered()
			first := max(0, m.selected-(body-3)+1)
			index := first + row - 3
			if index < len(entries) {
				m.focus, m.selected, m.detailOffset = 5, index, 0
			}
		}
		return ""
	}
	if event.x > left+middle+2 {
		if event.button == 64 || event.button == 65 {
			m.focus = 7
			if event.button == 64 {
				return m.handle(keyUp)
			}
			return m.handle(keyDown)
		}
		if event.button != 0 {
			return ""
		}
		if row == 1 {
			x := event.x - left - middle - 2
			switch {
			case x >= 2 && x <= 4:
				m.focus = 7
				return m.handle(keyLeft)
			case x >= right-3 && x <= right-1:
				m.focus = 7
				return m.handle(keyRight)
			}
		} else if row >= 3 {
			index := m.detailOffset + row - 3
			if m.tab == 4 && !m.running && index < len(m.history) {
				m.focus, m.historyIndex = 7, index
				return "history"
			}
			if index < len(m.detailLines()) {
				m.focus = 7
			}
		}
	}
	return ""
}
