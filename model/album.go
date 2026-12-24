package model

import "github.com/google/uuid"

type Album struct {
	ID     uuid.UUID
	Name   string
	Tracks []*Track
}

func (a *Album) String() string {
	return a.Name
}
