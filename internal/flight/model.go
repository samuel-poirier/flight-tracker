package flight

import "time"

// How a calendar start was written. A named zone is not the same as a floating
// time that was read as Toronto, and the duplicate rule uses the difference.
const (
	StartFloating = "floating"
	StartUTC      = "utc"
	StartTZID     = "tzid"
)

// Which title shape a flight came from. A manual title outranks the others
// when two copies of a flight name the same departure date.
const (
	FormatRoute  = "route"
	FormatManual = "manual"
	FormatGmail  = "gmail"
)

// Event is one calendar entry handed to selection.
type Event struct {
	Summary     string
	Description string
	// Location is the calendar LOCATION. A Gmail flight takes its origin from the trailing airport code.
	Location  string
	Start     time.Time
	End       time.Time
	AllDay    bool
	Cancelled bool
	UID       string
	// StartKind is StartFloating, StartUTC, or StartTZID. TZID is set only for StartTZID.
	StartKind string
	TZID      string
}

// Flight is a card on the board.
type Flight struct {
	Origin          string
	OriginCity      string
	Destination     string
	DestinationCity string
	Designator      string
	// Airline and Number are the parsed carrier and flight number.
	// Designator stays the joined form the cards already show.
	Airline   string
	Number    string
	Departure time.Time
	Arrival   time.Time
	InAir     bool
	UID       string
	// Format is FormatRoute, FormatManual, or FormatGmail.
	Format string
	// StartKind and TZID copy the calendar start. Location is the raw LOCATION text.
	StartKind string
	TZID      string
	Location  string
	// Delay is set when the event description names a delay, such as "delayed 45m".
	// Zero means the description did not name one. The summary stays the route only.
	Delay time.Duration
}
