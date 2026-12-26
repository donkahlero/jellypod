package model

import "charm.land/bubbles/v2/list"

type JellyfinErr struct {
	Err error
}

type AlbumArtistMsg struct {
	Items []list.Item
}

type TrackMsg struct {
	Items []list.Item
}
