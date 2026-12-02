package main

import (
	"fmt"
	"strings"
)

// Terminal content can originate from remote resources and imported reports.
// Only the renderer may emit control sequences.
func terminalText(text string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r > 126 {
			return '?'
		}
		return r
	}, text)
}

func tuiFit(text string, width int) string {
	text = terminalText(text)
	if len(text) > width {
		if width > 3 {
			return text[:width-3] + "..."
		}
		return text[:max(0, width)]
	}
	return text + strings.Repeat(" ", width-len(text))
}

const (
	tuiReset    = "\x1b[0m"
	tuiMuted    = "\x1b[38;5;245m"
	tuiAccent   = "\x1b[38;5;44m"
	tuiSelected = "\x1b[48;5;236m\x1b[38;5;255m"
)

func tuiCell(text string, width int, color string) string {
	return color + tuiFit(text, width) + tuiReset
}

func workspaceLayout(width, height int) (left, middle, right, body int, ok bool) {
	width, height = min(width, 240), min(height, 100)
	if width < 70 || height < 22 {
		return 0, 0, 0, 0, false
	}
	width--
	left = 28
	if width < 100 {
		left = 22
	}
	middle = (width - left - 2) * 44 / 100
	right = width - left - middle - 2
	body = height - 5
	return left, middle, right, body, true
}

func (m *workspace) render(width, height int) string {
	left, middle, right, body, ok := workspaceLayout(width, height)
	if !ok {
		return "APIRADAR | Resize terminal to at least 70 x 22. Ctrl+Q quits."
	}
	width = left + middle + right + 2
	var output []string
	heading := "  APIRADAR  /  API workspace"
	if m.store != nil {
		heading += "  /  " + m.store.name
	}
	output = append(output, tuiCell(heading, width, tuiAccent), tuiCell("  Scan   /   Inventory   /   Inspector", width, tuiMuted))
	form := []string{"SCAN CONFIGURATION", "", "Target URL", m.target, "", "Workers: " + m.workers, "Max requests: " + m.pages, "Depth: " + m.depth, ""}
	check := "[ ]"
	if m.authorized {
		check = "[x]"
	}
	form = append(form, check+" Authorized", "[ Start scan ]  Ctrl+R", "", "INVENTORY FILE", m.file, "Ctrl+O  Open", "Ctrl+S  Save")
	formFocus := map[int]int{0: 3, 1: 5, 2: 6, 3: 7, 4: 9, 8: 13, 9: 10}
	entries := m.filtered()
	m.selected = max(0, min(m.selected, len(entries)-1))
	listRows := body - 3
	first := max(0, m.selected-listRows+1)
	tabs := []string{"Overview", "Params", "Response", "Evidence", "History"}
	details := m.detailLines()
	m.detailOffset = max(0, min(m.detailOffset, len(details)-1))
	if m.tab == 4 {
		m.detailOffset = max(0, m.historyIndex-(body-3)+1)
	}
	for i := 0; i < body; i++ {
		a, b, c := "", "", ""
		ac, bc, cc := "", "", ""
		if i < len(form) {
			a = " " + form[i]
			if i == 0 || i == 10 || i == 12 {
				ac = tuiAccent
			}
			if row, ok := formFocus[m.focus]; ok && row == i {
				ac = tuiSelected
			}
		}
		switch i {
		case 0:
			b = fmt.Sprintf(" ENDPOINTS  %d/%d", len(entries), len(m.entries))
			bc = tuiAccent
		case 1:
			b = " Search: " + m.search
			if m.focus == 6 {
				bc = tuiSelected
			}
		case 2:
			b = " METHOD   PATH"
			bc = tuiMuted
		default:
			index := first + i - 3
			if index < len(entries) {
				e := entries[index]
				b = fmt.Sprintf(" %-7s %s", terminalText(e.Method), e.Path)
				if index == m.selected {
					bc = tuiSelected
				} else {
					switch e.Method {
					case "GET":
						bc = "\x1b[38;5;78m"
					case "POST":
						bc = "\x1b[38;5;221m"
					case "PUT", "PATCH":
						bc = "\x1b[38;5;75m"
					case "DELETE":
						bc = "\x1b[38;5;203m"
					}
				}
			} else if i == 3 && len(entries) == 0 {
				b = " No matching endpoints"
				bc = tuiMuted
			}
		}
		switch i {
		case 0:
			c = " INSPECTOR"
			cc = tuiAccent
		case 1:
			c = fmt.Sprintf(" < %s >  %d/5", tabs[m.tab], m.tab+1)
			if m.focus == 7 {
				cc = tuiSelected
			}
		case 2:
			c = " Left / Right to switch tabs"
			if m.tab == 4 {
				c = " Enter or click to open a scan"
			}
			cc = tuiMuted
		default:
			index := m.detailOffset + i - 3
			if index < len(details) {
				c = " " + details[index]
				if m.tab == 4 && len(m.history) > 0 && index == m.historyIndex {
					cc = tuiSelected
				}
			}
		}
		output = append(output, tuiCell(a, left, ac)+tuiCell("|", 1, tuiMuted)+tuiCell(b, middle, bc)+tuiCell("|", 1, tuiMuted)+tuiCell(c, right, cc))
	}
	status := m.status
	if m.running {
		p := m.progress
		status = fmt.Sprintf("Scanning | %d requests | %d resources | %d entries | %d queued | %d errors", p.Requests, p.Resources, p.Entries, p.Queued, p.Errors)
	}
	output = append(output, tuiCell(" "+status, width, tuiAccent),
		tuiCell(" Mouse / Tab  focus   Ctrl+L  history   Ctrl+C  cancel   Ctrl+Q  quit", width, tuiMuted))
	return strings.Join(output, "\r\n")
}
