// Package fio defines the Fio domain type.
package fio

type (
	// ID is a UUID in text form.
	ID string

	// Fio is a timeline of activities.
	Fio struct {
		ID     ID     `json:"id"`
		Number int    `json:"number,omitempty"`
		Title  string `json:"title"`
	}
)

const (
	// EmptyID is an unset ID.
	EmptyID ID = ""
)

func (id ID) String() string {
	return string(id)
}

// IsEmpty reports whether the ID is unset.
func (id ID) IsEmpty() bool {
	return id == EmptyID
}
