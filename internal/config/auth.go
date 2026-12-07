package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Auth says where Git credentials come from. Secrets are never written in
// gumleaf.yml itself, only the environment variable or file that holds them.
type Auth struct {
	// Username goes with an HTTPS token. Most hosts ignore it; Bitbucket
	// access tokens need "x-token-auth".
	Username         string `yaml:"username"`
	TokenEnv         string `yaml:"token_env"`
	TokenFile        string `yaml:"token_file"`
	SSHKeyFile       string `yaml:"ssh_key_file"`
	SSHPassphraseEnv string `yaml:"ssh_passphrase_env"`
}

// Token returns the HTTPS token, or "" when token auth is not configured.
func (a Auth) Token() (string, error) {
	switch {
	case a.TokenEnv != "":
		token := strings.TrimSpace(os.Getenv(a.TokenEnv))
		if token == "" {
			return "", fmt.Errorf("environment variable %s is empty", a.TokenEnv)
		}
		return token, nil
	case a.TokenFile != "":
		data, err := os.ReadFile(a.TokenFile)
		if err != nil {
			return "", fmt.Errorf("read token file: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	default:
		return "", nil
	}
}

// SSHPassphrase returns the key passphrase, or "" for an unencrypted key.
func (a Auth) SSHPassphrase() string {
	if a.SSHPassphraseEnv == "" {
		return ""
	}
	return os.Getenv(a.SSHPassphraseEnv)
}

func (a Auth) validate() error {
	set := 0
	for _, v := range []string{a.TokenEnv, a.TokenFile, a.SSHKeyFile} {
		if v != "" {
			set++
		}
	}
	if set > 1 {
		return errors.New("auth: set only one of token_env, token_file or ssh_key_file")
	}
	return nil
}
