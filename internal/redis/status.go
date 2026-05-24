package redis

type Status string

const (
	Success        Status = "success"
	Failure        Status = "failure"
	PartialSuccess Status = "partial_success"
)

func (s Status) String() string {
	return string(s)
}
