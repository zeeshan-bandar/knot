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
    
    if len(bgLines) == 0 { return fg }
    
	// Calculate visual dimensions
    bgWidth := lipgloss.Width(bgLines[0]) 
    bgHeight := len(bgLines)
    fgWidth := lipgloss.Width(fgLines[0])
    fgHeight := len(fgLines)

    // Center coordinates
    x := (bgWidth - fgWidth) / 2
    if x < 0 { x = 0 }
    
    y := (bgHeight - fgHeight) / 2
    if y < 0 { y = 0 }
    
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
// bg: "Background content here"
// fg: "[POPUP]"
// x: 5
// width: 7
// desired result: "Backg[POPUP]Xt here" (preserving alignment)
func spliceLine(bg, fg string, startX, width int) string {
    // We use a simpler strategy: 
    // Left Part (0 to startX) + FG + Right Part (startX + width to end)
    
    // Left part: truncate right side to keep only 'startX' width
	// We use lipgloss.NewStyle().MaxWidth(startX).Render(bg) ?
	// No, MaxWidth might add ellipsis. We want hard crop if possible.
	// But lipgloss doesn't have hard crop easily without ellipsis.
	// Actually, if we use a block style with a specific width, it might pad with spaces.
    
    // Let's implement a custom runewidth scanner.
    
    left := truncate(bg, startX)
	// Right part is tricky because we need to skip the first (startX + width) visual cells.
    right := cutLeft(bg, startX + width)
    
    return left + fg + right
}

// truncate returns the string truncated to visual width w
func truncate(s string, w int) string {
    return lipgloss.NewStyle().MaxWidth(w).Render(s)
}

// cutLeft returns the string with the first w visual width characters removed.
// Note: This implementation might lose active ANSI styles for the remainder.
func cutLeft(s string, w int) string {
    // We iterate runes and width until we pass w.
	// We do NOT try to capture ANSI state here for simplicity,
	// relying on the fact that most style blocks are self-contained.
	
	if w <= 0 { return s }
	
	curWidth := 0
	inAnsi := false
	
	runes := []rune(s)
	
	cutIdx := 0
	
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		
		if r == '\x1b' {
			inAnsi = true
		}
		
		if inAnsi {
			if r == 'm' { // Simplified ANSI detection
				inAnsi = false
			}
			continue
		}
		
		// Printable
		rw := runewidth.RuneWidth(r)
		curWidth += rw
		
		if curWidth >= w {
			// We have reached the cut point.
			// If curWidth > w (double width char split), we exclude this char too?
			// Or we include half? 
			// Usually we just cut after this char if we match exactly or exceed.
            // If we exceed, we are effectively cutting "inside" a character, so we lose it.
			cutIdx = i + 1
			break
		}
	}
	
	if cutIdx >= len(runes) {
		return ""
	}
	
	return string(runes[cutIdx:])
}
