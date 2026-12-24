package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var baseBorderStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("201")).
	Padding(1, 2)

type base struct {
	focused  int
	children []tea.Model
}

func Base() base {
	return base{
		children: []tea.Model{
			ConfigWizard(),
		},
	}
}

func (b base) Init() tea.Cmd {
	cmds := make([]tea.Cmd, len(b.children))

	for i, model := range b.children {
		cmds[i] = model.Init()
	}

	return tea.Batch(cmds...)
}

func (b base) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Children only get the space inside the border and padding.
		msg.Width -= baseBorderStyle.GetHorizontalFrameSize()
		msg.Height -= baseBorderStyle.GetVerticalFrameSize()

		return b.updateFocused(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return b, tea.Quit
		}
	}

	return b.updateFocused(msg)
}

func (b base) updateFocused(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	b.children[b.focused], cmd = b.children[b.focused].Update(msg)

	return b, cmd
}

func (b base) View() tea.View {
	ret := tea.NewView(baseBorderStyle.Render(b.children[b.focused].View().Content))
	ret.AltScreen = true

	return ret
}
