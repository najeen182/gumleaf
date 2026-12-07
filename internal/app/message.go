package app

import (
	"fmt"
	"strings"

	"github.com/najeen182/gumleaf/internal/domain"
)

const (
	singleSubject = "bump %s to %s"
	multiSubject  = "bump %d services in %s"
	bumpLine      = "%s: %s -> %s\n"
	fileLine      = "\nfile: %s\n"
)

// commitMessage reads like a person wrote it: a short subject with just the
// image name, then one line per change with the full reference so `git log`
// shows exactly what moved.
func commitMessage(path string, bumps []Bump) string {
	var b strings.Builder
	if len(bumps) == 1 {
		fmt.Fprintf(&b, singleSubject, bumps[0].Service, domain.ShortImage(bumps[0].To))
	} else {
		fmt.Fprintf(&b, multiSubject, len(bumps), path)
	}
	b.WriteString("\n\n")
	for _, bump := range bumps {
		fmt.Fprintf(&b, bumpLine, bump.Service, bump.From, bump.To)
	}
	fmt.Fprintf(&b, fileLine, path)
	return b.String()
}
