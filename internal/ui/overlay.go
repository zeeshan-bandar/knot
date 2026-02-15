package ui

import (
    "strings"
	"github.com/mattn/go-runewidth"
	"github.com/charmbracelet/lipgloss"
)

// Overlay renders the foreground string on top of the background string,
// centered both horizontally and vertically.
// It attempts to preserve background dimensions.
func Overlay(bg, fg string) string {
	bgLines := strings.Split(bg, "\n")
	fgLines := strings.Split(fg, "\n")

	if len(bgLines) == 0 {
		return fg
	}

	// Calculate visual dimensions
	bgWidth := 0
	for _, line := range bgLines {
		w := lipgloss.Width(line)
		if w > bgWidth {
			bgWidth = w
		}
	}
	bgHeight := len(bgLines)

	fgWidth := 0
	for _, line := range fgLines {
		w := lipgloss.Width(line)
		if w > fgWidth {
			fgWidth = w
		}
	}
	fgHeight := len(fgLines)

	// Center coordinates
	x := (bgWidth - fgWidth) / 2
	if x < 0 {
		x = 0
	}

	y := (bgHeight - fgHeight) / 2
	if y < 0 {
		y = 0
	}

	// Process lines
	output := make([]string, len(bgLines))
	copy(output, bgLines)

	for i, fgLine := range fgLines {
		// Calculate target line index in bg
		bgY := y + i

		// Safety check
		if bgY >= 0 && bgY < len(output) {
			bgLine := output[bgY]
			output[bgY] = spliceLine(bgLine, fgLine, x, fgWidth)
		}
	}

	return strings.Join(output, "\n")
}

// spliceLine replaces a section of the background line with the foreground line working with visual widths.
func spliceLine(bg, fg string, startX, width int) string {
	// Left part: truncate right side to keep only 'startX' width
	left := truncate(bg, startX)
	
	// Pad left if it's shorter than startX (because bg line was short)
	leftWidth := lipgloss.Width(left)
	if leftWidth < startX {
		left += strings.Repeat(" ", startX-leftWidth)
	}

	// Right part: skip the first (startX + width) visual cells
	right := cutLeft(bg, startX+width)

	return left + fg + right
}

// truncate returns the string truncated to visual width w
func truncate(s string, w int) string {
	return lipgloss.NewStyle().MaxWidth(w).Render(s)
}

// cutLeft returns the string with the first w visual width characters removed.
func cutLeft(s string, w int) string {
	if w <= 0 {
		return s
	}

	curWidth := 0
	runes := []rune(s)
	cutIdx := 0
	
	// 0: Normal, 1: Escaped (saw ESC), 2: CSI (saw [)
	state := 0

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if state == 0 {
			if r == '\x1b' {
				state = 1
				continue
			}
			
			// Printable
			rw := runewidth.RuneWidth(r)
			curWidth += rw

			if curWidth > w {
				// We exceeded w. This char overlaps the cut boundary.
				// We remove it. To preserve alignment, we must prepend spaces eq to overshoot.
				cutIdx = i + 1
				padding := strings.Repeat(" ", curWidth-w)
				// We need to return padding + rest.
				// But we are in a loop.
				// We break, and return padding + rest.
				if cutIdx >= len(runes) {
					return padding
				}
				return padding + string(runes[cutIdx:])
			} else if curWidth == w {
				cutIdx = i + 1
				break
			}
		} else if state == 1 {
			if r == '[' {
				state = 2
			} else {
				state = 0
			}
			continue
		} else if state == 2 {
			if r >= 0x40 && r <= 0x7E {
				state = 0
			}
			continue
		}
	}

	if cutIdx >= len(runes) {
		return ""
	}

	return string(runes[cutIdx:])
}
