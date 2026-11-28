package model

type Status int

const (
	Pending Status = 0
	Done    Status = 1
)

// IsValid reports whether s is one of the defined statuses.
func (s Status) IsValid() bool {
	switch s {
	case Pending, Done:
		return true
	}
	return false
}
