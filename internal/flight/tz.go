package flight

import (
	"sync"
	"time"
	_ "time/tzdata" // The board must show America/Toronto even when the host has no zoneinfo files.
)

var toronto = sync.OnceValue(func() *time.Location {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		panic("America/Toronto: " + err.Error())
	}
	return loc
})

// Toronto is the clock every card uses.
func Toronto() *time.Location {
	return toronto()
}
