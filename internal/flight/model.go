package flight

import "time"

// Event is one calendar entry handed to selection.
type Event struct {
	Summary     string
	Description string
	Start       time.Time
	End         time.Time
	AllDay      bool
	Cancelled   bool
	UID         string
}

// Flight is a card on the board.
type Flight struct {
	Origin          string
	OriginCity      string
	Destination     string
	DestinationCity string
	Designator      string
	Departure       time.Time
	Arrival         time.Time
	InAir           bool
	UID             string
	// Delay is set when the event description names a delay, such as "delayed 45m".
	// Zero means the description did not name one. The summary stays the route only.
	Delay time.Duration
}
