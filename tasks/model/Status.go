package model

// Status is stored as a word in the data file ("pending" or "done").
type Status string

const (
	Pending Status = "pending"
	Done    Status = "done"
)

// IsValid reports whether s is one of the defined statuses.
func (s Status) IsValid() bool {
	switch s {
	case Pending, Done:
		return true
	}
	return false
}
