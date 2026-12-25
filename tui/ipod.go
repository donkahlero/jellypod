package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type ipod struct {
	width  int
	height int
}

func (i ipod) Init() tea.Cmd {
	return nil
}

func (i ipod) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.WindowSizeMsg); ok {
		i.width = msg.Width
		i.height = msg.Height
	}

	return i, nil
}

func (i ipod) View() tea.View {
	return tea.NewView(lipgloss.Place(i.width, i.height, lipgloss.Center, lipgloss.Center, ""))
}
