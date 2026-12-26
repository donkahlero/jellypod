package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/donkahlero/jellypod/config"
	"github.com/donkahlero/jellypod/jellyfin"
)

var (
	highlightColor = lipgloss.Color("201")

	inactiveTabBorder = tabBorderWithBottom("┴", "─", "┴")
	activeTabBorder   = tabBorderWithBottom("┘", " ", "└")

	doc = lipgloss.NewStyle().
		Padding(1, 2, 1, 2)
	inactiveTab = lipgloss.NewStyle().
			Border(inactiveTabBorder, true).
			BorderForeground(highlightColor).
			Padding(0, 1)
	activeTab = inactiveTab.
			Border(activeTabBorder, true)
	window = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		UnsetBorderTop().
		BorderForeground(highlightColor).
		Padding(1, 2).
		Align(lipgloss.Center)
	tabGap = lipgloss.NewStyle().Foreground(highlightColor)
	popup  = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(highlightColor).
		Padding(1, 2)

	tabRowHeight = lipgloss.Height(inactiveTab.Render(""))
)

type base struct {
	width  int
	height int

	popup tea.Model

	tabActive  int
	tabName    []string
	tabContent []tea.Model
}

func Base() base {
	ret := base{
		tabName: []string{
			"Library",
			"iPod",
			"Test",
		},
		tabContent: []tea.Model{
			Library(),
			ipod{},
			ipod{},
		},
	}

	if !config.Complete() {
		ret.popup = ConfigWizard()
	}

	return ret
}

func (b base) Init() tea.Cmd {
	cmds := make([]tea.Cmd, len(b.tabContent))

	for i, model := range b.tabContent {
		cmds[i] = model.Init()
	}

	if b.popup != nil {
		cmds = append(cmds, b.popup.Init())
	} else {
		cmds = append(cmds, connectJellyfin)
	}

	return tea.Batch(cmds...)
}

func (b base) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		b.width = msg.Width
		b.height = msg.Height

		w, h := b.windowSize()

		childMsg := tea.WindowSizeMsg{
			Width:  max(0, w-window.GetHorizontalFrameSize()),
			Height: max(0, h-window.GetVerticalFrameSize()),
		}

		return b, b.updateAllTabs(childMsg)
	case configSavedMsg:
		b.popup = nil

		return b, connectJellyfin
	case jellyfinErrMsg:
		// Most likely wrong credentials, so let the user fix the config.
		wizard := ConfigWizard()
		wizard.err = msg.err.Error()
		b.popup = wizard

		return b, wizard.Init()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return b, tea.Quit
		}

		if b.popup != nil {
			return b.updatePopup(msg)
		}

		switch msg.String() {
		case "tab":
			b.tabActive = min(b.tabActive+1, len(b.tabName)-1)
			return b, nil
		case "shift+tab":
			b.tabActive = max(b.tabActive-1, 0)
			return b, nil
		}

		return b.updateFocused(msg)
	}

	// Everything except key presses goes to all tabs, so inactive tabs don't
	// miss results like the Jellyfin client or loaded data.
	var popupCmd tea.Cmd
	if b.popup != nil {
		b.popup, popupCmd = b.popup.Update(msg)
	}

	return b, tea.Batch(popupCmd, b.updateAllTabs(msg))
}

func (b base) updateAllTabs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(b.tabContent))
	for i := range b.tabContent {
		b.tabContent[i], cmds[i] = b.tabContent[i].Update(msg)
	}

	return tea.Batch(cmds...)
}

func (b base) updatePopup(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	b.popup, cmd = b.popup.Update(msg)

	return b, cmd
}

func (b base) updateFocused(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	b.tabContent[b.tabActive], cmd = b.tabContent[b.tabActive].Update(msg)

	return b, cmd
}

func (b base) View() tea.View {
	w, h := b.windowSize()

	var renderedTabs []string
	tabsWidth := 0

	for _, t := range b.tabName {
		tabsWidth += lipgloss.Width(inactiveTab.Render(t))
	}

	gapWidth := w - tabsWidth

	for i, t := range b.tabName {
		var style lipgloss.Style
		isFirst, isLast, isActive := i == 0, i == len(b.tabName)-1, i == b.tabActive

		if isActive {
			style = activeTab
		} else {
			style = inactiveTab
		}
		border, _, _, _, _ := style.GetBorder()
		if isFirst && isActive {
			border.BottomLeft = "│"
		} else if isFirst && !isActive {
			border.BottomLeft = "├"
		}

		// Without a gap, the last tab closes the window's top border itself.
		if isLast && gapWidth <= 0 {
			if isActive {
				border.BottomRight = "│"
			} else {
				border.BottomRight = "┤"
			}
		}
		style = style.Border(border)
		renderedTabs = append(renderedTabs, style.Render(t))
	}

	if gapWidth > 0 {
		renderedTabs = append(renderedTabs, renderTabGap(gapWidth))
	}

	row := lipgloss.JoinHorizontal(lipgloss.Bottom, renderedTabs...)
	content := window.
		Width(max(w, tabsWidth)).
		Height(h).
		Render(b.tabContent[b.tabActive].View().Content)

	view := doc.Render(lipgloss.JoinVertical(lipgloss.Left, row, content))

	if b.popup != nil {
		view = overlayCentered(view, popup.Render(b.popup.View().Content))
	}

	v := tea.NewView(view)
	v.AltScreen = true

	return v
}

// windowSize returns the outer size of the window below the tab row.
func (b base) windowSize() (int, int) {
	return max(0, b.width-doc.GetHorizontalFrameSize()),
		max(0, b.height-doc.GetVerticalFrameSize()-tabRowHeight)
}

type jellyfinReadyMsg struct {
	jf jellyfin.Jellyfin
}

type jellyfinErrMsg struct {
	err error
}

func connectJellyfin() tea.Msg {
	jf, err := jellyfin.New()
	if err != nil {
		return jellyfinErrMsg{err}
	}

	if err := jf.Login(); err != nil {
		return jellyfinErrMsg{err}
	}

	return jellyfinReadyMsg{jf}
}

func overlayCentered(background, foreground string) string {
	x := max(0, (lipgloss.Width(background)-lipgloss.Width(foreground))/2)
	y := max(0, (lipgloss.Height(background)-lipgloss.Height(foreground))/2)

	return lipgloss.NewCompositor(
		lipgloss.NewLayer(background),
		lipgloss.NewLayer(foreground).X(x).Y(y).Z(1),
	).Render()
}

// renderTabGap extends the tab row's bottom line to the window's right edge.
func renderTabGap(width int) string {
	blank := strings.Repeat(" ", width)
	lines := make([]string, tabRowHeight)

	for i := range lines {
		lines[i] = blank
	}

	lines[len(lines)-1] = strings.Repeat("─", width-1) + lipgloss.RoundedBorder().TopRight

	return tabGap.Render(strings.Join(lines, "\n"))
}

func tabBorderWithBottom(left, middle, right string) lipgloss.Border {
	border := lipgloss.RoundedBorder()
	border.BottomLeft = left
	border.Bottom = middle
	border.BottomRight = right
	return border
}
