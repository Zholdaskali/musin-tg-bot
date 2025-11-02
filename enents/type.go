package events

type Fetcher interface {
	Fetch(limit int) ([]Event, error)
}

type Processor interface {
	Process(E Event) error
}

type Type int

const (
	Uncnown Type = iota
	Message
)

type Event struct {
	Type Type
	Text string
	Meta interface{}
}
