package ui

import (
	"time"
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"knot/internal/process"
)

type model struct {
	allProcesses      []process.ProcessInfo
	filteredProcesses []process.ProcessInfo
	selectedProcess   *process.ProcessDetails
	detailsView       bool
	err               error
	width             int
	height            int
	
	table     table.Model
	textInput textinput.Model
	viewport  viewport.Model
	filtering bool
    activeColumns []table.Column
}

func NewModel() model {
	ti := textinput.New()
	ti.Placeholder = "Filter by name, PID, or port..."
	ti.CharLimit = 156
	ti.Width = 30
	ti.PromptStyle = lipgloss.NewStyle().Foreground(colorHighlight)
	ti.TextStyle = lipgloss.NewStyle().Foreground(colorText)

	columns := []table.Column{
		{Title: "PID", Width: 6},
		{Title: "PORT", Width: 6},
		{Title: "NAME", Width: 15},
		{Title: "STATUS", Width: 10},
		{Title: "PROTO", Width: 5},
		{Title: "CPU %", Width: 10},
		{Title: "MEM %", Width: 10},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(colorHighlight).
		BorderBottom(true).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(colorText).
		Background(colorDarkGray).
		Bold(true)
	t.SetStyles(s)

	vp := viewport.New(0, 0)
    vp.Style = lipgloss.NewStyle().
        Background(colorBlack).
        Padding(0, 2) // We can move padding to viewport instead of container

	m := model{
		allProcesses:      []process.ProcessInfo{},
		filteredProcesses: []process.ProcessInfo{},
		textInput:         ti,
		table:             t,
        viewport:          vp,
		activeColumns:     columns,
	}
	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(fetchProcesses, waitForNextTick(), textinput.Blink)
}

type tickMsg time.Time

func waitForNextTick() tea.Cmd {
	return tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func fetchProcesses() tea.Msg {
	procs, err := process.GetProcesses()
	if err != nil {
		return err
	}
	// Sort by port for better readability
	sort.Slice(procs, func(i, j int) bool {
		return procs[i].Port < procs[j].Port
	})
	return procs
}

func fetchDetails(base process.ProcessInfo) tea.Cmd {
	return func() tea.Msg {
		details, err := process.GetProcessDetails(base)
		if err != nil {
			return err
		}
		return details
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// If in details view, handle exit keys
		if m.detailsView {
			switch msg.String() {
			case "esc", "q":
				m.detailsView = false
				m.selectedProcess = nil
				return m, nil
			case "k":
				// Allow killing from details view
				if m.selectedProcess != nil {
					err := process.KillProcess(m.selectedProcess.PID)
					if err != nil {
						m.err = err
					} else {
						m.detailsView = false
						m.selectedProcess = nil
						return m, fetchProcesses
					}
				}
            // Delegate other keys to viewport
            default:
                var cmd tea.Cmd
                m.viewport, cmd = m.viewport.Update(msg)
                return m, cmd
			}
			return m, nil
		}

		if m.filtering {
			switch msg.String() {
			case "enter":
				m.filtering = false
				m.textInput.Blur()
				m.table.Focus()
				return m, nil
			case "esc":
				m.filtering = false
				m.textInput.Blur()
				m.textInput.Reset()
				m.updateFiltered()
				m.table.Focus()
				return m, nil
			}
			var tiCmd tea.Cmd
			m.textInput, tiCmd = m.textInput.Update(msg)
			m.updateFiltered()
			m.updateViewportContent() // In case viewport needs update? No, we filter outside details view.
			return m, tiCmd
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			if len(m.filteredProcesses) > 0 {
				selectedRow := m.table.SelectedRow()
				if selectedRow == nil {
					return m, nil
				}
				// PID is in the first column
				var pid int32
				fmt.Sscanf(selectedRow[0], "%d", &pid)
				
				// Find the process info
				var selectedProc process.ProcessInfo
				found := false
				for _, p := range m.filteredProcesses {
					if p.PID == pid {
						selectedProc = p
						found = true
						break
					}
				}
				
				if found {
					m.detailsView = true
					// Temporarily set selectedProcess with basic info until details arrive
					m.selectedProcess = &process.ProcessDetails{ProcessInfo: selectedProc}
                    m.updateViewportContent()
                    m.viewport.GotoTop()
					return m, fetchDetails(selectedProc)
				}
			}
		case "k":
			if len(m.filteredProcesses) > 0 {
				selectedRow := m.table.SelectedRow()
				if selectedRow == nil {
					return m, nil
				}
				var pid int32
				fmt.Sscanf(selectedRow[0], "%d", &pid)
				
				err := process.KillProcess(pid)
				if err != nil {
					m.err = err
				} else {
					return m, fetchProcesses
				}
			}
		case "/":
			m.filtering = true
			m.textInput.Focus()
			m.table.Blur()
			return m, textinput.Blink
		case "r":
			return m, fetchProcesses
		}
	
	case tickMsg:
		// Only refresh list if not in details view (or maybe even then?)
		// To avoid jitter when selecting, we might pause refresh if user is interacting heavily.
		// For now simple refresh.
		var cmds []tea.Cmd
		cmds = append(cmds, waitForNextTick())
		
		// If we are just viewing the list, update it.
		// If we are in details view, we might want to update details?
		// User requirement "list refresh auto". 
		if !m.detailsView {
			cmds = append(cmds, fetchProcesses)
		} else if m.selectedProcess != nil {
			// Optional: refresh details if open
			cmds = append(cmds, fetchDetails(m.selectedProcess.ProcessInfo))
		}
		return m, tea.Batch(cmds...)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		
		// --- Viewport / Popup Sizing ---
		// Dynamic width: 70% of terminal, restricted to reasonable bounds
		targetWidth := int(float64(m.width) * 0.7)
		if targetWidth > 120 {
			targetWidth = 120
		}
		// Ensure it fits within valid width (minus borders/overhead)
		maxAvail := m.width - 6
		if targetWidth > maxAvail {
			targetWidth = maxAvail
		}
		if targetWidth < 40 {
			targetWidth = 40 // Minimum usable width
			if targetWidth > maxAvail {
				targetWidth = maxAvail // Absolute cap if terminal is tiny
			}
		}
		m.viewport.Width = targetWidth

		// Dynamic height: 60% of terminal
		targetHeight := int(float64(m.height) * 0.6)
		if targetHeight < 10 {
			targetHeight = 10
		}
		maxHeight := m.height - 4
		if targetHeight > maxHeight {
			targetHeight = maxHeight
		}
		m.viewport.Height = targetHeight
		
		// --- Table Sizing ---
		// Calculate available height
		// Title (2) + Stats (1) + Border Top/Bottom (2) + Footer (2) = ~7 lines overhead
		tableHeight := m.height - 8
		if tableHeight < 5 {
			tableHeight = 5
		}
		m.table.SetHeight(tableHeight)
		
		// Calculate available width for the table content
		// Overhead: Border(2) + Padding(2) + Column Spacing (2 * ~7 cols)
		// Approx 20 chars of overhead to be safe
		const totalOverhead = 20
		availableWidth := m.width - totalOverhead
		if availableWidth < 20 {
			availableWidth = 20
		}
		
		// Define column allocations as percentages
		// PID: 8%, PORT: 8%, STATUS: 12%, PROTO: 7%, CPU: 10%, MEM: 10%
		// NAME: Remainder
		
		calcWidth := func(pct float64, minW int) int {
			w := int(float64(availableWidth) * pct)
			if w < minW {
				return minW
			}
			return w
		}
		
		// Calculate Potential Widths
		pidWidth := calcWidth(0.08, 5)
		portWidth := calcWidth(0.08, 5)
		statusWidth := calcWidth(0.12, 8)
		protoWidth := calcWidth(0.07, 4)
		cpuWidth := calcWidth(0.10, 6)
		memWidth := calcWidth(0.10, 6)
		
		// Determine which columns fit
		// We add columns in priority order. 
		// PID, PORT, NAME must always be there.
		
		var cols []table.Column
		cols = append(cols, table.Column{Title: "PID", Width: pidWidth})
		cols = append(cols, table.Column{Title: "PORT", Width: portWidth})
		
		// We'll calculate used width to see what remains for NAME
		usedWidth := pidWidth + portWidth
		
		// Optional Columns
		showStatus := availableWidth >= 50
		showProto := availableWidth >= 70
		showStats := availableWidth >= 90
		
		// Layout: PID | PORT | NAME | STATUS | PROTO | CPU | MEM
		type colDef struct { title string; width int }
		var optionalCols []colDef
		
		if showStatus {
			optionalCols = append(optionalCols, colDef{"STATUS", statusWidth})
			usedWidth += statusWidth
		}
		if showProto {
			optionalCols = append(optionalCols, colDef{"PROTO", protoWidth})
			usedWidth += protoWidth
		}
		if showStats {
			optionalCols = append(optionalCols, colDef{"CPU %", cpuWidth})
			usedWidth += cpuWidth
			optionalCols = append(optionalCols, colDef{"MEM %", memWidth})
			usedWidth += memWidth
		}
		
		// Remainder for name
		nameWidth := availableWidth - usedWidth
		if nameWidth < 10 {
			nameWidth = 10
		}
		
		// Assemble final columns
		cols = append(cols, table.Column{Title: "NAME", Width: nameWidth})
		for _, c := range optionalCols {
			cols = append(cols, table.Column{Title: c.title, Width: c.width})
		}
		
		m.activeColumns = cols
		m.table.SetColumns(cols)
        
        // Update text input width to match table width roughly
        if m.width > 20 {
            m.textInput.Width = m.width - 10
        } else {
            m.textInput.Width = 10
        }
		
		// Force update of rows to match new columns
		m.updateFiltered()

        // Re-render viewport if details open to adjust wrapping
        if m.detailsView {
            m.updateViewportContent()
        }

	case []process.ProcessInfo:
		m.allProcesses = msg
		m.updateFiltered()
		m.err = nil
		
	case *process.ProcessDetails:
		m.selectedProcess = msg
        m.updateViewportContent()
		// m.detailsView is already true
	
	case error:
		m.err = msg
	}

	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m *model) updateViewportContent() {
    if m.selectedProcess == nil { return }
    content := m.renderDetailsContent(m.selectedProcess)
    m.viewport.SetContent(content)
}

func (m model) renderDetailsContent(p *process.ProcessDetails) string {
	// Create a nice box for details
    // Use viewport width for layout
    width := m.viewport.Width
    // default if 0
    if width == 0 { width = 50 } 

	keyWidth := 15
    valWidth := width - keyWidth - 4 // -4 padding/margin safety
    if valWidth < 10 { valWidth = 10 }
    
	keyStyle := lipgloss.NewStyle().Foreground(colorHighlight).Bold(true).Width(keyWidth)
	valStyle := lipgloss.NewStyle().Foreground(colorText).Width(valWidth) // Let value wrap
	
	row := func(k, v string) string {
		return lipgloss.JoinHorizontal(lipgloss.Top, keyStyle.Render(k), valStyle.Render(v))
	}
	
	// Format time
	started := time.Unix(p.CreateTime/1000, 0).Format(time.RFC822)
	
	header := lipgloss.NewStyle().
		Foreground(colorCyan).
		Bold(true).
		Width(width).
		Align(lipgloss.Center).
		Render(fmt.Sprintf("Process Details: %s", p.Name))
	
	content := []string{
		header,
		"",
		row("PID:", fmt.Sprintf("%d", p.PID)),
		row("Port:", fmt.Sprintf("%d", p.Port)),
		row("Protocol:", p.Protocol),
		row("State:", p.State),
		row("Started:", started),
		row("CWD:", p.Cwd),
		row("Command:", p.CmdLine),
		"",
		lipgloss.NewStyle().Foreground(colorPink).Bold(true).Render("Open Files:"),
	}
	
	if len(p.OpenFiles) == 0 {
		content = append(content, valStyle.Render("No open files found or access denied"))
	} else {
		for _, f := range p.OpenFiles {
            // No limit now, since we have scrolling
			content = append(content, valStyle.Render("- "+f))
		}
	}

    // Add Environment Variables (limited or full?)
    // Let's show more since we can scroll
    content = append(content, "", lipgloss.NewStyle().Foreground(colorCyan).Bold(true).Render("Environment:"))
	if len(p.Environ) == 0 {
		content = append(content, valStyle.Render("No environment variables found"))
	} else {
		for _, e := range p.Environ {
			content = append(content, valStyle.Render("- "+e))
		}
	}
    
    return lipgloss.JoinVertical(lipgloss.Left, content...)
}

func (m *model) updateFiltered() {
	if m.textInput.Value() == "" {
		m.filteredProcesses = m.allProcesses
	} else {
		filter := strings.ToLower(m.textInput.Value())
		var filtered []process.ProcessInfo
		for _, p := range m.allProcesses {
			if strings.Contains(strings.ToLower(p.Name), filter) || 
			   strings.Contains(fmt.Sprintf("%d", p.Port), filter) ||
			   strings.Contains(fmt.Sprintf("%d", p.PID), filter) {
				filtered = append(filtered, p)
			}
		}
		m.filteredProcesses = filtered
	}
	
	// Get current columns from activeColumns
	cols := m.activeColumns
    if len(cols) == 0 {
         // Fallback if activeColumns is empty (e.g. init)
         cols = m.table.Columns()
    }
    
	var rows []table.Row
	for _, proc := range m.filteredProcesses {
		// Use styles from styles.go logic here or pre-render strings
		
		cpuVal := fmt.Sprintf("%.1f%%", proc.CPUPercent)
		memVal := fmt.Sprintf("%.1f%%", proc.MemPercent)
		
		// Create row with exact length of active columns
		row := make(table.Row, len(cols))
		
		// Match by Title so row order follows whatever columns are active.
		for i, col := range cols {
			switch col.Title {
			case "PID":
				row[i] = fmt.Sprintf("%d", proc.PID)
			case "PORT":
				row[i] = fmt.Sprintf("%d", proc.Port)
			case "NAME":
				row[i] = proc.Name
			case "STATUS":
				row[i] = proc.State
			case "PROTO":
				row[i] = proc.Protocol
			case "CPU %":
				row[i] = cpuVal
			case "MEM %":
				row[i] = memVal
			}
		}
		
		rows = append(rows, row)
	}
	
	m.table.SetRows(rows)
}

func (m model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\nPress 'r' to refresh.", m.err)
	}

    // Render list view first
    var listView string
    if m.detailsView {
        // Use dimmed styles for background
        m.table.SetStyles(GetTableStyles(true))
    } else {
        m.table.SetStyles(GetTableStyles(false))
    }
    
	title := titleStyle.Render("KNOT • NETWORK PROCESS MANAGER")
	
	totalProcs := len(m.allProcesses)
	stats := fmt.Sprintf("Total Processes: %d | Active: %d", totalProcs, len(m.filteredProcesses))
	statsView := lipgloss.NewStyle().Foreground(colorSubtext).Render(stats)

	// Wrap table in border
	tableView := borderStyle.Render(m.table.View())

	var footer string
	if m.filtering {
		footer = m.textInput.View()
	} else {
		keys := []string{
			"[/] Filter",
			"[k] Kill",
			"[Enter] Details",
			"[r] Refresh",
			"[q] Quit",
		}
		footer = helpStyle.Render(strings.Join(keys, "  "))
	}
    
    listView = lipgloss.JoinVertical(lipgloss.Left,
		title,
		statsView,
		tableView,
		footer,
	)

	if m.detailsView && m.selectedProcess != nil {
        // Render popup
        // Use a modified render for popup that returns only the box
        popupBox := m.detailsPopupBox()
		return Overlay(listView, popupBox)
	}

	return listView
}

func (m model) detailsPopupBox() string {
	// Popup styling
	// Use viewport dimensions which are updated in WindowSizeMsg
    // Add border overhead
    
	block := lipgloss.NewStyle().
		Padding(0, 0). // Padding is inside viewport now? Or viewport style has padding?
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorHighlight).
		Background(colorBlack). 
        Width(m.viewport.Width + 2). // +2 for border
        Height(m.viewport.Height + 2). // +2 for border
		Render(m.viewport.View())
		
	help := helpStyle.Copy().
		Align(lipgloss.Center).
		Width(m.viewport.Width + 2). // Match the outer width of the block
		Render("[esc/q] Back  [k] Kill Process  [↑/↓] Scroll")
	
	return lipgloss.JoinVertical(lipgloss.Center, block, help)
}
