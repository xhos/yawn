package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	inactiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

func (m *Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

func (m *Model) render() string {
	// main content
	content := []string{m.username.View(), m.password.View()}
	if m.editingCommand {
		content = []string{m.command.View()}
	}

	// reserve space for the error
	content = append(content, "", errorStyle.Render(m.errorMsg))

	main := lipgloss.JoinVertical(lipgloss.Center, content...)

	if m.minimal {
		return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, main)
	}

	// top command display
	cmd := m.command.Value()
	if cmd == "" {
		cmd = "not set"
	}

	// bottom help display
	help := "F2 edit command"
	if m.editingCommand {
		help = "Enter confirm • ESC cancel"
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.PlaceHorizontal(m.w, lipgloss.Center, inactiveStyle.Render("cmd: "+cmd)),
		lipgloss.Place(m.w, m.h-2, lipgloss.Center, lipgloss.Center, main),
		lipgloss.PlaceHorizontal(m.w, lipgloss.Center, inactiveStyle.Render(help)),
	)
}
