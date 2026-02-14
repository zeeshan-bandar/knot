package ui

import (
	"time"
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
	selectedProcess   *process.ProcessDetails
	detailsView       bool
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
		{Title: "PROTO", Width: 5},
		{Title: "NAME", Width: 15},
		{Title: "STATUS", Width: 10},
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
				// Allow killing from details view too?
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
		
		// Calculate available table height
		// Title (2) + Stats (1) + Border Top/Bottom (2) + Footer (2) = ~7 lines overhead
		tableHeight := m.height - 8
		if tableHeight < 5 {
			tableHeight = 5
		}
		m.table.SetHeight(tableHeight)
		


		// Calculate available width for the table
		// Overhead analysis:
		// - Outer Border + Padding: 4
		// - Column Padding: 7 columns * ~2 padding each = 14
		// Total Overhead ~= 18.
		// Previous 16 overflowed. 20 fit. 12 overflowed.
		// Setting to 19 to fit consistently with a tiny safety margin.
		availableWidth := m.width - 19
		
		pidWidth := 6
		portWidth := 6
		protoWidth := 5 
		statusWidth := 10 // Added status
		cpuWidth := 10
		memWidth := 10
		
		fixedWidths := pidWidth + portWidth + protoWidth + statusWidth + cpuWidth + memWidth
		nameWidth := availableWidth - fixedWidths
		
		if nameWidth < 15 {
			nameWidth = 15
		}
		
		newColumns := []table.Column{
			{Title: "PID", Width: pidWidth},
			{Title: "PORT", Width: portWidth},
			{Title: "PROTO", Width: protoWidth},
			{Title: "NAME", Width: nameWidth},
			{Title: "STATUS", Width: statusWidth},
			{Title: "CPU %", Width: cpuWidth},
			{Title: "MEM %", Width: memWidth},
		}
		m.table.SetColumns(newColumns)

	case []process.ProcessInfo:
		m.allProcesses = msg
		m.updateFiltered()
		m.err = nil
		
	case *process.ProcessDetails:
		m.selectedProcess = msg
		// m.detailsView is already true
	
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
		
		cpuVal := fmt.Sprintf("%.1f%%", proc.CPUPercent)
		memVal := fmt.Sprintf("%.1f%%", proc.MemPercent)
		
		rows = append(rows, table.Row{
			fmt.Sprintf("%d", proc.PID),
			fmt.Sprintf("%d", proc.Port),
			proc.Protocol,
			proc.Name,
			proc.State,
			cpuVal,
			memVal,
		})
	}
	
	m.table.SetRows(rows)
}

func (m model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\nPress 'r' to refresh.", m.err)
	}

	if m.detailsView && m.selectedProcess != nil {
		return m.detailsViewRender()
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

	return lipgloss.JoinVertical(lipgloss.Left,
		title,
		statsView,
		tableView,
		footer,
	)
}

func (m model) detailsViewRender() string {
	p := m.selectedProcess
	
	// Create a nice box for details
	keyStyle := lipgloss.NewStyle().Foreground(colorHighlight).Bold(true).Width(15)
	valStyle := lipgloss.NewStyle().Foreground(colorText)
	
	row := func(k, v string) string {
		return lipgloss.JoinHorizontal(lipgloss.Top, keyStyle.Render(k), valStyle.Render(v))
	}
	
	// Format time
	started := time.Unix(p.CreateTime/1000, 0).Format(time.RFC822)
	
	content := []string{
		row("Name:", p.Name),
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
			content = append(content, valStyle.Render("- "+f))
		}
	}

    // Add Environment Variables (limited)
    content = append(content, "", lipgloss.NewStyle().Foreground(colorCyan).Bold(true).Render("Environment (First 5):"))
	if len(p.Environ) == 0 {
		content = append(content, valStyle.Render("No environment variables found"))
	} else {
        count := 0
		for _, e := range p.Environ {
            if count >= 5 {
                content = append(content, valStyle.Render("..."))
                break
            }
			content = append(content, valStyle.Render("- "+e))
            count++
		}
	}
	
	block := lipgloss.NewStyle().
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorHighlight).
		Render(lipgloss.JoinVertical(lipgloss.Left, content...))
		
	help := helpStyle.Render("[esc/q] Back  [k] Kill Process")
	
	return lipgloss.JoinVertical(lipgloss.Left, block, help)
}
