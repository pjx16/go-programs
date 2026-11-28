package model

type Priority string

const (
	High   Priority = "high"
	Medium Priority = "medium"
	Low    Priority = "low"
)

// IsValid reports whether p is one of the defined priorities.
func (p Priority) IsValid() bool {
	switch p {
	case High, Medium, Low:
		return true
	}
	return false
}
