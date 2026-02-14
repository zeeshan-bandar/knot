package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"knot/internal/process"
)

type model struct {
	allProcesses      []process.ProcessInfo
	filteredProcesses []process.ProcessInfo
	err               error
	width             int
	height            int
	
	table     table.Model
	textInput textinput.Model
	filtering bool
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
		{Title: "PROTO", Width: 4},
		{Title: "NAME", Width: 15},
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

	return model{
		allProcesses:      []process.ProcessInfo{},
		filteredProcesses: []process.ProcessInfo{},
		textInput:         ti,
		table:             t,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(fetchProcesses, textinput.Blink)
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

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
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
	
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		
		// Calculate available table height
		// Title (2) + Stats (1) + Border Top/Bottom (2) + Footer (2) = ~7 lines overhead
		tableHeight := m.height - 8
		if tableHeight < 5 {
			tableHeight = 5
		}
		m.table.SetHeight(tableHeight)
		
		// Calculate available width for the table
		// Border (2) + Padding (2) = 4 overhead from borderStyle
		// + Table Cell Padding (1 left + 1 right per column = 2 * 6 columns = 12)
		// Total overhead = 16.
		availableWidth := m.width - 16
		
		// Define fixed widths for columns that don't need to expand
		pidWidth := 6
		portWidth := 6
		protoWidth := 5 
		cpuWidth := 10
		memWidth := 10
		
		// Calculate remaining width for the Name column
		fixedWidths := pidWidth + portWidth + protoWidth + cpuWidth + memWidth
		nameWidth := availableWidth - fixedWidths
		
		// Ensure a reasonable minimum width for Name
		if nameWidth < 15 {
			nameWidth = 15
		}
		
		newColumns := []table.Column{
			{Title: "PID", Width: pidWidth},
			{Title: "PORT", Width: portWidth},
			{Title: "PROTO", Width: protoWidth},
			{Title: "NAME", Width: nameWidth},
			{Title: "CPU %", Width: cpuWidth},
			{Title: "MEM %", Width: memWidth},
		}
		m.table.SetColumns(newColumns)

	case []process.ProcessInfo:
		m.allProcesses = msg
		m.updateFiltered()
		m.err = nil
	
	case error:
		m.err = msg
	}

	m.table, cmd = m.table.Update(msg)
	return m, cmd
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
	
	// Convert to Table Rows
	var rows []table.Row
	for _, proc := range m.filteredProcesses {
		// Use styles from styles.go logic here or pre-render strings
		// But table.Row is just []string. Style is applied by table mostly.
		// However, we can use lipgloss Render() inside cells if we want specialized cell coloring beyond row style.
		// NOTE: bubbles/table truncates ANSI codes carefully.
		
		// cpuBar := ProgressBar(4, proc.CPUPercent, colorPink)
		cpuVal := fmt.Sprintf("%.1f%%", proc.CPUPercent)
		
		// memBar := ProgressBar(4, float64(proc.MemPercent), colorCyan)
		memVal := fmt.Sprintf("%.1f%%", proc.MemPercent)
		
		rows = append(rows, table.Row{
			fmt.Sprintf("%d", proc.PID),
			fmt.Sprintf("%d", proc.Port),
			proc.Protocol,
			proc.Name,
			cpuVal,
			memVal,
		})
	}
	
	m.table.SetRows(rows)
	// Reset cursor if needed or keep relative
}

func (m model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\nPress 'r' to refresh.", m.err)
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
			"[Enter] Kill",
			"[r] Refresh",
			"[q] Quit",
		}
		footer = helpStyle.Render(strings.Join(keys, "  "))
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		title,
		statsView,
		tableView,
		footer,
	)
}
