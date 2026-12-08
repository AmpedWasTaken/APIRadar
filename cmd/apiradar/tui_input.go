package main

// inputField centralizes editable values, labels and availability so the
// renderer, keyboard handler and mouse hit testing agree.
func (m *workspace) inputField(focus int) (value *string, prefix, placeholder string, enabled bool) {
	switch focus {
	case 0:
		return &m.target, "", "https://...", !m.running
	case 1:
		return &m.workers, "Workers: ", "1-8", !m.running
	case 2:
		return &m.pages, "Requests: ", "1-500", !m.running
	case 3:
		return &m.depth, "Depth: ", "0-5", !m.running
	case 6:
		return &m.search, "", "Filter endpoints...", true
	case 8:
		return &m.file, "", "Path to JSON...", !m.running
	default:
		return nil, "", "", false
	}
}

func (m *workspace) inputPosition(focus int, value string) int {
	length := len([]rune(value))
	if m.editFocus != focus {
		return length
	}
	return max(0, min(m.editCursor, length))
}

func (m *workspace) editInput(key rune) bool {
	field, _, _, enabled := m.inputField(m.focus)
	if !enabled {
		return false
	}
	value := []rune(*field)
	pos := m.inputPosition(m.focus, *field)
	all := m.editFocus == m.focus && m.editAll
	switch key {
	case keyLeft:
		if all {
			pos = 0
		} else {
			pos = max(0, pos-1)
		}
	case keyRight:
		if all {
			pos = len(value)
		} else {
			pos = min(len(value), pos+1)
		}
	case keyHome:
		pos = 0
	case keyEnd:
		pos = len(value)
	case 1: // Ctrl+A selects the entire field.
		m.editFocus, m.editCursor, m.editAll = m.focus, len(value), true
		return true
	case 21: // Ctrl+U clears the field.
		value, pos = nil, 0
	case 8, 127, keyDelete:
		switch {
		case all:
			value, pos = nil, 0
		case key == keyDelete && pos < len(value):
			value = append(value[:pos], value[pos+1:]...)
		case key != keyDelete && pos > 0:
			value = append(value[:pos-1], value[pos:]...)
			pos--
		}
	default:
		if key < 32 || key > 126 {
			return false
		}
		if m.focus >= 1 && m.focus <= 3 && (key < '0' || key > '9') {
			return true
		}
		if all {
			value, pos = nil, 0
		}
		if len(value) < 2048 {
			value = append(value, 0)
			copy(value[pos+1:], value[pos:])
			value[pos] = key
			pos++
		}
	}
	m.editFocus, m.editCursor, m.editAll = m.focus, pos, false
	if next := string(value); next != *field {
		*field = next
		if m.focus == 0 {
			m.authorized = false
		}
		if m.focus == 6 {
			m.selected, m.detailOffset = 0, 0
		}
	}
	return true
}

// Keep the insertion cursor inside the visible portion of a long value.
func inputWindowStart(length, cursor, capacity int, focused bool) int {
	if !focused {
		return 0
	}
	return max(0, min(length, cursor)-capacity+1)
}

func (m *workspace) clickInput(focus, width, x int) {
	field, prefix, _, enabled := m.inputField(focus)
	if !enabled {
		return
	}
	length := len([]rune(*field))
	capacity := width - 4 - len(prefix)
	start := inputWindowStart(length, m.inputPosition(focus, *field), capacity, m.focus == focus)
	m.focus, m.editFocus, m.editAll = focus, focus, false
	m.editCursor = max(0, min(length, start+max(0, x-3-len(prefix))))
}

func (m *workspace) renderInput(focus, width int) string {
	field, prefix, placeholder, enabled := m.inputField(focus)
	focused := m.focus == focus && enabled
	value := terminalText(*field)
	cursor := m.inputPosition(focus, *field)
	capacity := width - 4 - len(prefix)
	start := inputWindowStart(len(value), cursor, capacity, focused)
	style, edge := "\x1b[48;5;234m"+tuiText, tuiMuted
	if !enabled {
		style = tuiDisabled
	} else if focused {
		edge = tuiAccent
	}
	content := tuiCell(prefix, len(prefix), style)
	if value == "" && !focused {
		content += tuiCell(placeholder, capacity, style+tuiMuted)
	} else {
		for i := 0; i < capacity; i++ {
			index := start + i
			char := " "
			if index < len(value) {
				char = value[index : index+1]
			}
			cellStyle := style
			if focused && ((m.editFocus == focus && m.editAll && index < len(value)) || index == cursor) {
				cellStyle = tuiSelected + "\x1b[7m"
			}
			content += tuiCell(char, 1, cellStyle)
		}
	}
	// The vertical rails are trusted renderer glyphs, never remote text.
	return " " + edge + "│" + tuiReset + content + edge + "│" + tuiReset + " "
}
