package tideui

import "strings"

// Pane content is often written by somebody else - a mail, a feed, a text
// message - and a terminal obeys whatever it is sent. A carriage return or a
// cursor movement draws outside the pane, and other sequences clear the screen,
// retitle the window or write to the clipboard. sanitizeLine keeps what only
// decorates text and removes the rest.

// sanitizeLine returns one line of output with every control character and
// escape sequence removed except SGR styling, OSC 8 hyperlinks, click marks
// and the inline kitty graphics RenderImage emits. A tab becomes four spaces,
// as lipgloss draws it.
func sanitizeLine(line string) string {
	if !hasControl(line) {
		return line
	}
	var b strings.Builder
	b.Grow(len(line))
	for i := 0; i < len(line); {
		switch c := line[i]; {
		case c == 0x1b:
			n, keep := scanEscape(line[i:])
			if keep {
				b.WriteString(line[i : i+n])
			}
			i += n
		case c == '\t':
			b.WriteString("    ")
			i++
		case c < 0x20 || c == 0x7f:
			i++
		case isC1(line[i:]):
			i += 2
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

func hasControl(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c == 0x7f || isC1(s[i:]) {
			return true
		}
	}
	return false
}

// isC1 reports whether s starts with a UTF-8 encoded C1 control, which some
// terminals read as the equivalent of an escape sequence.
func isC1(s string) bool {
	return len(s) > 1 && s[0] == 0xc2 && s[1] >= 0x80 && s[1] <= 0x9f
}

// scanEscape measures the sequence at the start of s, which begins with ESC,
// and reports whether it may be sent to the terminal. A sequence that is cut
// off loses its introducer only, so what followed shows as ordinary text.
func scanEscape(s string) (n int, keep bool) {
	if len(s) < 2 {
		return 1, false
	}
	switch s[1] {
	case '[': // CSI: parameters, intermediates, one final byte
		i := 2
		for i < len(s) && s[i] >= 0x30 && s[i] <= 0x3f {
			i++
		}
		params := s[2:i]
		inter := i
		for i < len(s) && s[i] >= 0x20 && s[i] <= 0x2f {
			i++
		}
		if i >= len(s) || s[i] < 0x40 || s[i] > 0x7e {
			return i, false
		}
		// "<=>?" mark private sequences, some of which also end in m.
		sgr := s[i] == 'm' && i == inter && !strings.ContainsAny(params, "<=>?")
		return i + 1, sgr
	case ']', 'P', '_', '^', 'X': // string sequences, ended by ST (or BEL for OSC)
		for i := 2; i < len(s); i++ {
			switch {
			case s[i] == 0x07 && s[1] == ']':
				return i + 1, allowedString(s[1], s[2:i])
			case s[i] == 0x1b && i+1 < len(s) && s[i+1] == '\\':
				return i + 2, allowedString(s[1], s[2:i])
			case s[i] < 0x20:
				return 2, false
			}
		}
		return 2, false
	}
	i := 1
	for i < len(s) && s[i] >= 0x20 && s[i] <= 0x2f {
		i++
	}
	if i < len(s) && s[i] >= 0x30 && s[i] <= 0x7e {
		i++
	}
	return i, false
}

// allowedString reports whether a string sequence is a hyperlink, a click mark
// or one of the graphics commands RenderImage writes into pane content. Tide
// apps mark click targets with OSC 7770 and take the marks out of the finished
// screen; a terminal ignores any that is left.
func allowedString(kind byte, body string) bool {
	switch kind {
	case ']':
		return strings.HasPrefix(body, "8;") || strings.HasPrefix(body, "7770;")
	case '_':
		return inlineGraphics(body)
	}
	return false
}

// inlineGraphics accepts a kitty command that carries its own picture and only
// stores it for placeholder cells to show, or a later chunk of one. Anything
// that names a file, deletes, queries or draws at the cursor is refused.
func inlineGraphics(body string) bool {
	control, ok := strings.CutPrefix(body, "G")
	if !ok {
		return false
	}
	control, _, _ = strings.Cut(control, ";")
	keys := map[string]string{}
	for _, field := range strings.Split(control, ",") {
		key, value, _ := strings.Cut(field, "=")
		if _, seen := keys[key]; seen {
			return false
		}
		keys[key] = value
	}
	if t, ok := keys["t"]; ok && t != "d" {
		return false
	}
	if keys["a"] == "T" && keys["U"] == "1" {
		return true
	}
	for key := range keys {
		if key != "m" && key != "q" {
			return false
		}
	}
	return true
}
