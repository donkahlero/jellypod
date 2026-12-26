package tui

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/donkahlero/jellypod/jellyfin"
	"github.com/donkahlero/jellypod/model"
)

var (
	blurredBorderColor = lipgloss.Color("240")

	artistBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 1).
			Margin(0, 0)
	trackBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 1).
			Margin(0, 0)
)

type library struct {
	width       int
	height      int
	artistWidth int

	artistList   list.Model
	trackList    list.Model
	trackFocused bool
	err          error

	jf jellyfin.Jellyfin
}

func Library() library {
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false

	artistList := list.New(nil, delegate, 0, 0)
	artistList.Title = "Artists"
	artistList.SetShowHelp(false)

	trackList := list.New(nil, delegate, 0, 0)
	trackList.Title = "Tracks"
	trackList.SetShowHelp(true)

	return library{
		artistList: artistList,
		trackList:  trackList,
	}
}

func (l library) Init() tea.Cmd {
	return nil
}

func (l library) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		l.width = msg.Width
		l.height = msg.Height

		l.artistWidth = l.width / 4

		// Box size minus border (2) and padding (2).
		l.artistList.SetSize(l.artistWidth-4, l.height-4)
		l.trackList.SetSize(l.width-l.artistWidth-4, l.height-4)

		return l, nil
	case tea.KeyPressMsg:
		return l.updateKey(msg)
	case jellyfinReadyMsg:
		l.jf = msg.jf

		return l, getArtistListItems(l.jf)
	case model.AlbumArtistMsg:
		l.err = nil

		return l, l.artistList.SetItems(msg.Items)
	case model.TrackMsg:
		l.err = nil

		l.trackList.ResetSelected()

		return l, l.trackList.SetItems(msg.Items)
	case model.JellyfinErr:
		l.err = msg.Err

		return l, nil
	}

	var artistListCmd tea.Cmd
	var trackListCmd tea.Cmd

	l.artistList, artistListCmd = l.artistList.Update(msg)
	l.trackList, trackListCmd = l.trackList.Update(msg)

	return l, tea.Batch(artistListCmd, trackListCmd)
}

// updateKey sends keys only to the focused list. Enter on an artist loads its
// tracks and focuses the track list, enter on the track list goes back.
func (l library) updateKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	if l.trackFocused {
		if msg.String() == "enter" && l.trackList.FilterState() != list.Filtering {
			l.trackFocused = false

			return l, nil
		}

		l.trackList, cmd = l.trackList.Update(msg)

		return l, cmd
	}

	if msg.String() == "enter" && l.artistList.FilterState() != list.Filtering {
		selected, ok := l.artistList.SelectedItem().(*model.Artist)
		if !ok {
			return l, nil
		}

		l.trackFocused = true

		return l, getTrackListItems(l.jf, selected)
	}

	l.artistList, cmd = l.artistList.Update(msg)

	return l, cmd
}

func (l library) View() tea.View {
	if l.err != nil {
		return tea.NewView(lipgloss.Place(l.width, l.height, lipgloss.Center, lipgloss.Center, errorStyle.Render(l.err.Error())))
	}

	artistBox := artistBoxStyle.Width(l.artistWidth).Height(l.height)
	trackBox := trackBoxStyle.Width(l.width - l.artistWidth).Height(l.height)

	if l.trackFocused {
		artistBox = artistBox.BorderForeground(blurredBorderColor)
	} else {
		trackBox = trackBox.BorderForeground(blurredBorderColor)
	}

	res := lipgloss.JoinHorizontal(
		lipgloss.Top,
		artistBox.Render(l.artistList.View()),
		trackBox.Render(l.trackList.View()),
	)

	return tea.NewView(lipgloss.Place(l.width, l.height, lipgloss.Left, lipgloss.Top, res))
}

func getArtistListItems(jf jellyfin.Jellyfin) tea.Cmd {
	return func() tea.Msg {
		albumArtist, err := jf.AlbumArtists()
		if err != nil {
			return model.JellyfinErr{
				Err: err,
			}
		}

		res := make([]list.Item, len(albumArtist))

		for i, aa := range albumArtist {
			res[i] = aa
		}

		return model.AlbumArtistMsg{
			Items: res,
		}
	}
}

func getTrackListItems(jf jellyfin.Jellyfin, artist *model.Artist) tea.Cmd {
	return func() tea.Msg {
		res := make([]list.Item, 0)

		albums, err := jf.Albums(artist)
		if err != nil {
			return model.JellyfinErr{
				Err: err,
			}
		}

		for _, a := range albums {
			res = append(res, a)

			tracks, err := jf.Tracks(a)
			if err != nil {
				return model.JellyfinErr{
					Err: err,
				}
			}

			for _, t := range tracks {
				res = append(res, t)
			}
		}

		return model.TrackMsg{
			Items: res,
		}
	}
}
