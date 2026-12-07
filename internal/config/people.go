package config

import (
	"fmt"
	"regexp"
)

// maxPeople keeps a typo'd list from turning into a mass mention.
const maxPeople = 20

// personPattern fits usernames on every supported host, and Bitbucket
// account IDs ("557058:c0b1...") and UUIDs ("{d2b5...}").
var personPattern = regexp.MustCompile(`^[A-Za-z0-9{][A-Za-z0-9._:{}-]{0,99}$`)

func checkPeople(key string, people []string) error {
	if len(people) > maxPeople {
		return fmt.Errorf("merge_request.%s: at most %d people", key, maxPeople)
	}
	for _, p := range people {
		if !personPattern.MatchString(p) {
			return fmt.Errorf("merge_request.%s: %q is not a username or account ID", key, p)
		}
	}
	return nil
}
