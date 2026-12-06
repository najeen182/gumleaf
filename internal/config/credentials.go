package config

import "strings"

// Credential gives access to every repository whose URL starts with URL,
// like Argo CD's credential templates. A discovered repository is only used
// when a credential matches, so a container label alone can never point
// gumleaf at a repository you did not allow.
type Credential struct {
	URL  string `yaml:"url"`
	Auth `yaml:",inline"`
}

// CredentialFor returns the most specific credential whose URL prefixes url.
func CredentialFor(creds []Credential, url string) (Credential, bool) {
	var best Credential
	found := false
	for _, c := range creds {
		if hasURLPrefix(url, c.URL) && (!found || len(c.URL) > len(best.URL)) {
			best, found = c, true
		}
	}
	return best, found
}

// hasURLPrefix matches whole path segments, so "https://host/you" covers
// "https://host/you/deploy.git" but not "https://host/younger/deploy.git".
// The ":" case handles scp-style URLs such as "git@host:you/deploy.git".
func hasURLPrefix(url, prefix string) bool {
	prefix = strings.TrimSuffix(prefix, "/")
	if prefix == "" {
		return false
	}
	return url == prefix || strings.HasPrefix(url, prefix+"/") || strings.HasPrefix(url, prefix+":")
}
