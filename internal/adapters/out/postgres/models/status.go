package models

type Status struct {
	value string
}

func (s Status) String() string {
	return s.value
}

var (
	StatusDraft      = Status{value: "draft"}
	StatusIssued     = Status{value: "issued"}
	StatusCheckedOut = Status{value: "checked_out"}
	StatusConfirmed  = Status{value: "confirmed"}
)
