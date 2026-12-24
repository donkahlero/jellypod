package model

import (
	"fmt"

	"github.com/google/uuid"
)

type Track struct {
	ID   uuid.UUID
	Name string
	// Number and Disc are 0 if unknown.
	Number int
	Disc   int
	// FileName includes the extension, e.g. "01 Thunderstruck.flac". Set by Download.
	FileName string
	// Data holds the file content. Set by Download.
	Data []byte
}

func (t *Track) String() string {
	if t.Disc > 0 {
		return fmt.Sprintf("%d-%02d %s", t.Disc, t.Number, t.Name)
	}

	return fmt.Sprintf("%02d %s", t.Number, t.Name)
}
