package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	focusedStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("201"))
	blurredStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	cursorStyle         = focusedStyle
	noStyle             = lipgloss.NewStyle()
	helpStyle           = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	cursorModeHelpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	inputBoxStyle       = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("201")).
				Padding(1, 2)

	focusedButton = focusedStyle.Render("[ Submit ]")
	blurredButton = fmt.Sprintf("[ %s ]", blurredStyle.Render("Submit"))
)

const inputWidth = 40

type configWizard struct {
	focusIndex int
	inputs     []textinput.Model
	quitting   bool
	width      int
	height     int
}

func ConfigWizard() configWizard {
	ret := configWizard{
		inputs: make([]textinput.Model, 3),
	}

	for i := range ret.inputs {
		t := textinput.New()
		s := t.Styles()

		s.Cursor.Color = lipgloss.Color("205")
		s.Focused.Prompt = focusedStyle
		s.Focused.Text = focusedStyle
		s.Blurred.Prompt = blurredStyle
		s.Blurred.Text = blurredStyle
		t.SetStyles(s)
		t.SetWidth(inputWidth)

		switch i {
		case 0:
			t.Placeholder = "Jellyfin Instance URL"
			t.Focus()
		case 1:
			t.Placeholder = "Jellyfin Username"
		case 2:
			t.Placeholder = "Jellyfin User Password"
			t.EchoMode = textinput.EchoPassword
			t.EchoCharacter = '*'
		}

		ret.inputs[i] = t
	}

	return ret
}

func (m configWizard) Init() tea.Cmd {
	return textinput.Blink
}

func (m configWizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		// Set focus to next input
		case "tab", "shift+tab", "enter", "up", "down":
			s := msg.String()

			// Did the user press enter while the submit button was focused?
			// If so, exit.
			if s == "enter" && m.focusIndex == len(m.inputs) {
				return m, tea.Quit
			}

			// Cycle indexes
			if s == "up" || s == "shift+tab" {
				m.focusIndex--
			} else {
				m.focusIndex++
			}

			if m.focusIndex > len(m.inputs) {
				m.focusIndex = 0
			} else if m.focusIndex < 0 {
				m.focusIndex = len(m.inputs)
			}

			cmds := make([]tea.Cmd, len(m.inputs))
			for i := 0; i <= len(m.inputs)-1; i++ {
				if i == m.focusIndex {
					// Set focused state
					cmds[i] = m.inputs[i].Focus()
					continue
				}
				// Remove focused state
				m.inputs[i].Blur()
			}

			return m, tea.Batch(cmds...)
		}
	}

	// Handle character input and blinking
	cmd := m.updateInputs(msg)

	return m, cmd
}

func (m *configWizard) updateInputs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(m.inputs))

	// Only text inputs with Focus() set will respond, so it's safe to simply
	// update all of them here without any further logic.
	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}

	return tea.Batch(cmds...)
}

func (s configWizard) View() tea.View {
	var inputs strings.Builder

	for i, in := range s.inputs {
		inputs.WriteString(in.View())
		if i < len(s.inputs)-1 {
			inputs.WriteRune('\n')
		}
	}

	button := blurredButton
	if s.focusIndex == len(s.inputs) {
		button = focusedButton
	}

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		helpStyle.Render("jellypod configuration missing."),
		helpStyle.Render("please add required data."),
		"",
		inputBoxStyle.Render(inputs.String()),
		"",
		button,
	)

	if s.quitting {
		content += "\n"
	}

	v := tea.NewView(
		lipgloss.Place(
			s.width,
			s.height,
			lipgloss.Center,
			lipgloss.Center,
			content,
		),
	)

	return v
}
