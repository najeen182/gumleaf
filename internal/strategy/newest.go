package strategy

import (
	"maps"
	"slices"
	"time"
)

// NextNewest returns the tag in builds that was built last, as long as it
// was built after current. Ties keep the current tag, or among candidates
// the first by name, so the choice never flips between checks.
func NextNewest(current time.Time, builds map[string]time.Time) (next string, found bool) {
	best := current
	for _, tag := range slices.Sorted(maps.Keys(builds)) {
		if builds[tag].After(best) {
			best, next = builds[tag], tag
		}
	}
	return next, next != ""
}
