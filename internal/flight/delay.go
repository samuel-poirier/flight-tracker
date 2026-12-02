package flight

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A delay lives in the description so the summary can stay a route.
// "delayed 45m" and "delayed by 2 hours" both match. The word alone does not.
var delayRE = regexp.MustCompile(`(?i)\bdelayed(?:\s+by)?\s+(\d+)\s*(m|min|mins|minute|minutes|h|hr|hrs|hour|hours)\b`)

// ParseDelay reads a delay from an event description.
// The duration is what the description states. It is not added on top of the
// event's start and end, which already carry the times to display.
func ParseDelay(description string) (time.Duration, bool) {
	match := delayRE.FindStringSubmatch(description)
	if match == nil {
		return 0, false
	}
	n, err := strconv.Atoi(match[1])
	if err != nil || n <= 0 {
		return 0, false
	}
	if strings.HasPrefix(strings.ToLower(match[2]), "h") {
		return time.Duration(n) * time.Hour, true
	}
	return time.Duration(n) * time.Minute, true
}
