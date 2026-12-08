package main

import (
	"fmt"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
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
	tuiReset     = "\x1b[0m"
	tuiMuted     = "\x1b[38;5;245m"
	tuiAccent    = "\x1b[38;5;44m"
	tuiText      = "\x1b[38;5;252m"
	tuiSelected  = "\x1b[48;5;24m\x1b[38;5;255m"
	tuiSurface   = "\x1b[48;5;235m\x1b[38;5;252m"
	tuiAlternate = "\x1b[48;5;234m"
	tuiPrimary   = "\x1b[48;5;44m\x1b[38;5;16m\x1b[1m"
	tuiDisabled  = "\x1b[48;5;235m\x1b[38;5;242m"
	tuiDanger    = "\x1b[48;5;167m\x1b[38;5;16m\x1b[1m"
)

func tuiCell(text string, width int, color string) string {
	return color + tuiFit(text, width) + tuiReset
}

// Controls occupy the inner cells of their panel; the same bounds are
// used by the mouse handler. Focus has a non-color indicator.
func tuiControl(label string, width int, focused, enabled bool, style string) string {
	marker := " "
	if focused {
		marker = ">"
	}
	if !enabled {
		style = tuiDisabled
	} else if focused && style == tuiSurface {
		style = tuiSelected
	}
	return " " + tuiCell(marker+" "+label, width-2, style) + " "
}

func tuiSection(label string, width int, focused bool) string {
	color := tuiMuted
	marker := "  "
	if focused {
		color = tuiAccent
		marker = "> "
	}
	return tuiCell(marker+label, width, color)
}

func tuiMethodColor(method string) string {
	switch method {
	case "GET":
		return "\x1b[38;5;78m"
	case "POST":
		return "\x1b[38;5;221m"
	case "PUT":
		return "\x1b[38;5;75m"
	case "PATCH":
		return "\x1b[38;5;141m"
	case "DELETE":
		return "\x1b[38;5;203m"
	default:
		return tuiText
	}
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
	middle = (width - left - 2) * 50 / 100
	right = width - left - middle - 2
	body = height - 5
	return left, middle, right, body, true
}

func tuiEndpointRow(e inventory.Endpoint, width, index int, selected bool) string {
	bg := ""
	if index%2 == 1 {
		bg = tuiAlternate
	}
	marker := "  "
	if selected {
		bg, marker = tuiSelected, "> "
	}
	sourceWidth := 0
	if width >= 52 {
		sourceWidth = 13
	}
	methodColor := tuiMethodColor(e.Method)
	pathColor := tuiText
	if selected {
		pathColor = "\x1b[38;5;255m"
	}
	row := tuiCell(marker, 2, bg+pathColor) +
		tuiCell(e.Method, 8, bg+methodColor) +
		tuiCell(e.Path, width-10-sourceWidth, bg+pathColor)
	if sourceWidth > 0 {
		row += tuiCell(inventory.ClassifyEvidence(e.Evidence), sourceWidth, bg+tuiText)
	}
	return row
}

func tuiEndpointHeader(width int) string {
	sourceWidth := 0
	if width >= 52 {
		sourceWidth = 13
	}
	row := tuiCell("  METHOD", 10, tuiSurface) + tuiCell("PATH", width-10-sourceWidth, tuiSurface)
	if sourceWidth > 0 {
		row += tuiCell("EVIDENCE", sourceWidth, tuiSurface)
	}
	return row
}

func tuiInspectorTabs(label string, width int, focused bool) string {
	style := tuiSurface
	if focused {
		style = tuiSelected
	}
	return " " + tuiCell("[<]", 3, style) + tuiCell(" "+label, width-8, tuiText) + tuiCell("[>]", 3, style) + " "
}

func tuiFieldRow(location, name, kind string, width int, style string) string {
	locationWidth := 8
	typeWidth := max(7, width/4)
	return tuiCell(" "+location, locationWidth, style) +
		tuiCell(name, width-locationWidth-typeWidth, style) +
		tuiCell(kind, typeWidth, style)
}

func (m *workspace) render(width, height int) string {
	left, middle, right, body, ok := workspaceLayout(width, height)
	if !ok {
		return "APIRADAR | Resize terminal to at least 70 x 22. Ctrl+Q quits."
	}
	width = left + middle + right + 2
	heading := "  APIRADAR  /  API workspace"
	if m.store != nil {
		heading += "  /  " + m.store.name
	}
	state := " READY "
	if m.running {
		state = " SCANNING "
	} else if len(m.entries) > 0 {
		state = " INVENTORY "
	}
	output := []string{
		tuiCell(heading, width-len(state), tuiAccent+"\x1b[1m") + tuiCell(state, len(state), tuiSurface),
		tuiCell("  [ ] Buttons    > Focus / selection    Mouse or Tab to navigate", width, tuiMuted),
	}

	form := make([]string, body)
	form[0] = tuiSection("SCAN CONFIGURATION", left, m.focus < 5 || m.focus == 9)
	form[2] = tuiCell("  Target URL", left, tuiMuted)
	form[3] = tuiControl(m.target, left, m.focus == 0, !m.running, tuiSurface)
	form[5] = tuiControl("Workers: "+m.workers, left, m.focus == 1, !m.running, tuiSurface)
	form[6] = tuiControl("Max requests: "+m.pages, left, m.focus == 2, !m.running, tuiSurface)
	form[7] = tuiControl("Depth: "+m.depth, left, m.focus == 3, !m.running, tuiSurface)
	check := "[ ] Authorized"
	if m.authorized {
		check = "[x] Authorized"
	}
	form[9] = tuiControl(check, left, m.focus == 4, !m.running, tuiSurface)
	switch {
	case m.running:
		form[10] = tuiControl("[ Cancel ] ^C", left, m.focus == 9, true, tuiDanger)
	case !m.authorized:
		form[10] = tuiControl("[ Start scan ] ^R", left, m.focus == 9, false, tuiPrimary)
	default:
		form[10] = tuiControl("[ Start scan ] ^R", left, m.focus == 9, true, tuiPrimary)
	}
	form[12] = tuiSection("INVENTORY FILE", left, m.focus == 8 || m.focus == 10 || m.focus == 11 || m.focus == 12)
	file := m.file
	if file == "" {
		file = "Path to JSON..."
	}
	form[13] = tuiControl(file, left, m.focus == 8, !m.running, tuiSurface)
	form[14] = tuiControl("[ Open ] ^O", left, m.focus == 12, !m.running, tuiSurface)
	form[15] = tuiControl("[ Save ] ^S", left, m.focus == 10, !m.running, tuiSurface)
	form[16] = tuiControl("[ History ] ^L", left, m.focus == 11, true, tuiSurface)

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
		a := form[i]
		if a == "" {
			a = tuiCell("", left, "")
		}
		b, c := tuiCell("", middle, ""), tuiCell("", right, "")
		switch i {
		case 0:
			b = tuiSection(fmt.Sprintf("ENDPOINTS %d/%d", len(entries), len(m.entries)), middle, m.focus == 5 || m.focus == 6)
		case 1:
			search := m.search
			if search == "" {
				search = "Filter endpoints..."
			}
			b = tuiControl(search, middle, m.focus == 6, true, tuiSurface)
		case 2:
			b = tuiEndpointHeader(middle)
		default:
			index := first + i - 3
			if index < len(entries) {
				b = tuiEndpointRow(entries[index], middle, index, index == m.selected)
			} else if i == 3 && len(entries) == 0 {
				b = tuiCell(" No matching endpoints", middle, tuiMuted)
			}
		}

		switch i {
		case 0:
			c = tuiSection("INSPECTOR", right, m.focus == 7)
		case 1:
			c = tuiInspectorTabs(tabs[m.tab], right, m.focus == 7)
		case 2:
			c = tuiCell(" Left/Right: switch tab", right, tuiMuted)
			if m.tab == 4 {
				c = tuiCell(" Enter/click: open scan", right, tuiMuted)
			}
		default:
			index := m.detailOffset + i - 3
			if index < len(details) {
				color := tuiText
				if m.tab == 4 && len(m.history) > 0 && index == m.historyIndex {
					color = tuiSelected
				}
				c = tuiCell(" "+details[index], right, color)
				if (m.tab == 1 || m.tab == 2) && len(entries) > 0 {
					e := entries[m.selected]
					fields := e.Parameters
					if m.tab == 2 {
						fields = e.ResponseFields
					}
					if len(fields) > 0 {
						if index == 1 {
							c = tuiFieldRow("IN", "NAME", "TYPE", right, tuiSurface)
						} else if index >= 2 && (index-2)%2 == 0 {
							p := fields[(index-2)/2]
							kind := p.Type
							if p.Required {
								kind = "* " + kind
							}
							style := tuiText
							if ((index-2)/2)%2 == 1 {
								style = tuiAlternate + tuiText
							}
							c = tuiFieldRow(p.In, p.Name, kind, right, style)
						} else if index >= 3 {
							c = tuiCell("   "+strings.TrimSpace(details[index]), right, tuiMuted)
						}
					}
				}
			}
		}
		output = append(output, a+tuiMuted+"│"+tuiReset+b+tuiMuted+"│"+tuiReset+c)
	}
	status := m.status
	if m.running {
		p := m.progress
		status = fmt.Sprintf("Scanning | %d requests | %d resources | %d entries | %d queued | %d errors", p.Requests, p.Resources, p.Entries, p.Queued, p.Errors)
	} else if len(entries) > 0 {
		status = fmt.Sprintf("%d-%d/%d | %s", first+1, min(first+listRows, len(entries)), len(entries), status)
	}
	output = append(output, tuiCell(" "+status, width, tuiAccent),
		tuiCell(" Tab focus   Enter activate   Arrows navigate   ^C cancel   ^Q quit", width, tuiMuted))
	return strings.Join(output, "\r\n")
}
