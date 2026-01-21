package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View implements tea.Model
func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	var b strings.Builder

	// Title
	title := TitleStyle.Render("CM - Claude Manager")
	help := HelpStyle.Render("[R]efresh  [Q]uit")
	headerLine := lipgloss.JoinHorizontal(
		lipgloss.Top,
		title,
		strings.Repeat(" ", max(0, m.width-lipgloss.Width(title)-lipgloss.Width(help)-6)),
		help,
	)
	b.WriteString(headerLine)
	b.WriteString("\n")

	// Filter input
	if m.filtering || m.filterText != "" {
		filterLabel := "Filter: "
		filterValue := m.filterText
		if m.filtering {
			filterValue += "_"
		}
		filterLine := FilterLabelStyle.Render(filterLabel) + FilterInputStyle.Render(filterValue)
		if m.filterText != "" && !m.filtering {
			filterLine += HelpStyle.Render("  (Esc to clear)")
		}
		b.WriteString(filterLine)
		b.WriteString("\n")
	}

	// Column headers
	headers := fmt.Sprintf("  %s │ %s │ %s │ %s │ %s │ %s",
		padRight("#", 2),
		padRight("Status", 6),
		padRight("Project", 25),
		padRight("Branch", 15),
		padRight("Activity", 10),
		padRight("Task", 6),
	)
	b.WriteString(HeaderStyle.Render(headers))
	b.WriteString("\n")

	// Separator
	b.WriteString(strings.Repeat("─", min(m.width-4, 85)))
	b.WriteString("\n")

	// Instance rows (use filtered list)
	filtered := m.FilteredInstances()
	if len(m.instances) == 0 {
		b.WriteString(NormalStyle.Render("  No Claude instances found"))
		b.WriteString("\n")
	} else if len(filtered) == 0 {
		b.WriteString(NormalStyle.Render("  No matching instances"))
		b.WriteString("\n")
	} else {
		for i, instance := range filtered {
			cursor := "  "
			if i == m.cursor {
				cursor = "> "
			}

			// Status indicator
			var status string
			if instance.Running {
				status = RunningStyle.Render("●")
			} else {
				status = StoppedStyle.Render("○")
			}

			// Format the row
			row := fmt.Sprintf("%s%s │   %s    │ %s │ %s │ %s │ %s",
				cursor,
				padRight(fmt.Sprintf("%d", i+1), 2),
				status,
				padRight(instance.ShortProjectName(25), 25),
				BranchStyle.Render(padRight(instance.ShortBranch(15), 15)),
				ActivityStyle.Render(padRight(instance.ActivityAge(), 10)),
				padRight(instance.TodoProgress(), 6),
			)

			if i == m.cursor {
				b.WriteString(SelectedStyle.Render(row))
			} else {
				b.WriteString(NormalStyle.Render(row))
			}
			b.WriteString("\n")
		}
	}

	// Detail pane for selected instance
	if selected := m.SelectedInstance(); selected != nil {
		b.WriteString("\n")
		b.WriteString(strings.Repeat("─", min(m.width-4, 85)))
		b.WriteString("\n")

		detailPath := fmt.Sprintf("%s @ %s", selected.ProjectPath, selected.GitBranch)
		b.WriteString(DetailStyle.Render(detailPath))
		b.WriteString("\n")

		if selected.CurrentTask != "" {
			taskLine := fmt.Sprintf("Task: \"%s\"", selected.CurrentTask)
			b.WriteString(DetailStyle.Render(taskLine))
			b.WriteString("\n")
		} else if selected.FirstPrompt != "" {
			promptLine := fmt.Sprintf("Last: \"%s\"", selected.FirstPrompt)
			b.WriteString(DetailStyle.Render(promptLine))
			b.WriteString("\n")
		}
	}

	// Help footer
	b.WriteString("\n")
	legend := HelpStyle.Render("Legend: ● Running  ○ Stopped  │  j/k: Nav  Enter: Jump  s: Start  /: Filter  r: Refresh  q: Quit")
	b.WriteString(legend)

	// Status message display
	if m.statusMessage != "" {
		b.WriteString("\n")
		b.WriteString(StatusStyle.Render(m.statusMessage))
	}

	// Error display
	if m.err != nil {
		b.WriteString("\n")
		errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444"))
		b.WriteString(errStyle.Render(fmt.Sprintf("Error: %v", m.err)))
	}

	return b.String()
}

// Helper functions
func padRight(s string, length int) string {
	if len(s) >= length {
		return s[:length]
	}
	return s + strings.Repeat(" ", length-len(s))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
