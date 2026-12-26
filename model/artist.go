package model

import (
	"charm.land/bubbles/v2/list"
	"github.com/google/uuid"
)

var _ list.DefaultItem = (*Artist)(nil)

type Artist struct {
	ID     uuid.UUID
	Name   string
	Albums []*Album
}

func (a *Artist) String() string {
	return a.Name
}

func (a *Artist) FilterValue() string {
	return a.Name
}

func (a *Artist) Title() string {
	return a.Name
}

func (a *Artist) Description() string {
	return ""
}
