package app

import (
	"fmt"
	"strings"
)

const (
	singleSubject = "bump %s to %s"
	multiSubject  = "bump %d images in %s"
	bumpLine      = "%s: %s -> %s\n"
	fileLine      = "\nfile: %s\n"
)

// commitMessage reads like a person wrote it: a short subject, then one line
// per change so `git log` shows exactly what moved.
func commitMessage(path string, bumps []Bump) string {
	var b strings.Builder
	if len(bumps) == 1 {
		fmt.Fprintf(&b, singleSubject, bumps[0].Service, bumps[0].To)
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
