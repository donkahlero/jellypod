package model

import "github.com/google/uuid"

type Artist struct {
	ID     uuid.UUID
	Name   string
	Albums []*Album
}

func (a *Artist) String() string {
	return a.Name
}
