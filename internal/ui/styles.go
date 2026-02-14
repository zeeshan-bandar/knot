package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

// Color Palette (Neon / Cyberpunk inspired)
var (
	colorText      = lipgloss.AdaptiveColor{Light: "#333333", Dark: "#FFFFFF"}
	colorSubtext   = lipgloss.AdaptiveColor{Light: "#555555", Dark: "#888888"}
	colorHighlight = lipgloss.Color("#bd93f9") // Dracula Purple
	
	colorCyan      = lipgloss.Color("#8be9fd")
	colorGreen     = lipgloss.Color("#50fa7b")
	colorOrange    = lipgloss.Color("#ffb86c")
	colorPink      = lipgloss.Color("#ff79c6")
	colorRed       = lipgloss.Color("#ff5555")
	colorYellow    = lipgloss.Color("#f1fa8c")
	colorDarkGray  = lipgloss.Color("#44475a")
	colorBlack     = lipgloss.Color("#282a36")

	// Styles
	baseStyle = lipgloss.NewStyle().
		Foreground(colorText)

	headerStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(colorBlack).
		Background(colorHighlight).
		Padding(0, 1)
	
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(colorCyan).
		MarginBottom(1)

	borderStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorHighlight).
		Padding(0, 1)

	selectedRowStyle = lipgloss.NewStyle().
		Background(colorDarkGray).
		Bold(true)
	
	helpStyle = lipgloss.NewStyle().
		Foreground(colorSubtext).
		MarginTop(1)
		
	// CPU/Mem Styles
	cpuStyle = lipgloss.NewStyle().Foreground(colorPink)
	memStyle = lipgloss.NewStyle().Foreground(colorCyan)

    // Dimmed colors for overlay background
    colorDimmedText = lipgloss.Color("#555555")
    colorDimmedHighlight = lipgloss.Color("#6272a4") // Darker purple
)

func GetTableStyles(dimmed bool) table.Styles {
    s := table.DefaultStyles()
    
    if dimmed {
        s.Header = s.Header.
            BorderStyle(lipgloss.NormalBorder()).
            BorderForeground(colorDimmedHighlight).
            BorderBottom(true).
            Foreground(colorDimmedText).
            Bold(false)
        s.Selected = s.Selected.
            Foreground(colorDimmedText).
            Background(lipgloss.NoColor{}). // Remove highlight background
            Bold(false)
        s.Cell = s.Cell.Foreground(colorDimmedText)
    } else {
        s.Header = s.Header.
            BorderStyle(lipgloss.NormalBorder()).
            BorderForeground(colorHighlight).
            BorderBottom(true).
            Bold(true)
        s.Selected = s.Selected.
            Foreground(colorText).
            Background(colorDarkGray).
            Bold(true)
    }
    return s
}

// ProgressBar renders a simple progress bar
func ProgressBar(width int, percentage float64, color lipgloss.Color) string {
	if width < 2 {
		return ""
	}
	
	// Clamp percentage 0-100
	if percentage < 0 {
		percentage = 0
	}
	if percentage > 100 {
		percentage = 100
	}

	// Calculate filled width
	// Subtract 2 for brackets [] if we wanted them, but let's go cleaner block style
	// actually standard block style
	filledWidth := int(float64(width) * (percentage / 100.0))
	
	if filledWidth > width {
		filledWidth = width
	}
	emptyWidth := width - filledWidth

	filledSymbol := "█"
	emptySymbol := "░"

	bar := ""
	if filledWidth > 0 {
		bar += strings.Repeat(filledSymbol, filledWidth)
	}
	if emptyWidth > 0 {
		bar += strings.Repeat(emptySymbol, emptyWidth)
	}

	return lipgloss.NewStyle().Foreground(color).Render(bar)
}
