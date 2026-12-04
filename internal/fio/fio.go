// Package fio provides the Fio domain type. A fio is a thread that holds
// activities in order, like a timeline.
package fio

type (
	// ID identifies a fio. It holds a UUID in its text form.
	ID string

	// Fio is a thread that holds activities in order, like a timeline.
	Fio struct {
		ID     ID     `json:"id"`
		Number int    `json:"number,omitempty"` // 0 means not numbered yet.
		Title  string `json:"title"`
	}
)

const (
	// EmptyID represents an unset fio ID.
	EmptyID ID = ""
)

// String returns the fio ID as a string.
func (id ID) String() string {
	return string(id)
}

// IsEmpty reports whether the fio ID is unset.
func (id ID) IsEmpty() bool {
	return id == EmptyID
}
