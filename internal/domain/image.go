package domain

import (
	"regexp"
	"strings"
)

// maxImageLen is well above any real reference but stops absurd input early.
const maxImageLen = 512

// imagePattern is deliberately strict: it is the gate before a reference is
// written back into a compose file, so quotes, spaces and newlines never pass.
var imagePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/:@-]*$`)

// ValidImage reports whether ref looks like a plain image reference.
func ValidImage(ref string) bool {
	return len(ref) <= maxImageLen && imagePattern.MatchString(ref)
}

// SplitImage splits "host:5000/app:1.2@sha256:..." into "host:5000/app" and
// "1.2". A digest is dropped and tag is empty when the reference has none.
func SplitImage(ref string) (repository, tag string) {
	ref, _, _ = strings.Cut(ref, "@")
	slash := strings.LastIndex(ref, "/")
	colon := strings.LastIndex(ref, ":")
	if colon > slash {
		return ref[:colon], ref[colon+1:]
	}
	return ref, ""
}

// JoinImage builds "repository:tag".
func JoinImage(repository, tag string) string {
	return repository + ":" + tag
}

// ShortImage drops the registry and path, so
// "registry.example.com:5005/team/app:1.2" becomes "app:1.2".
func ShortImage(ref string) string {
	repository, tag := SplitImage(ref)
	name := repository[strings.LastIndex(repository, "/")+1:]
	if tag == "" {
		return name
	}
	return JoinImage(name, tag)
}
