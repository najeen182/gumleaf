package gitops

import (
	"fmt"

	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
)

// GitHub, GitLab and Gitea ignore the username for token auth but need it
// non-empty.
const tokenUser = "x-access-token"

const sshUser = "git"

// TokenAuth authenticates over HTTPS with a personal access or deploy token.
// An empty username uses one that most hosts accept.
func TokenAuth(username, token string) transport.AuthMethod {
	if username == "" {
		username = tokenUser
	}
	return &http.BasicAuth{Username: username, Password: token}
}

// SSHKeyAuth authenticates with a private key file. Host keys are checked
// against known_hosts; there is deliberately no option to skip that check.
func SSHKeyAuth(keyPath, passphrase string) (transport.AuthMethod, error) {
	auth, err := ssh.NewPublicKeysFromFile(sshUser, keyPath, passphrase)
	if err != nil {
		return nil, fmt.Errorf("load ssh key %s: %w", keyPath, err)
	}
	return auth, nil
}
