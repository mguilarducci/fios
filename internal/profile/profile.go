// Package profile defines the Profile domain type.
package profile

type (
	// ID is a UUID in text form.
	ID string

	// Profile is a person who authors or is assigned to a Fio.
	Profile struct {
		ID          ID     `json:"id"`
		DisplayName string `json:"display_name"`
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
