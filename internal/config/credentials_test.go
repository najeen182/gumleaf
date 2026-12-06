package config

import "testing"

func TestCredentialFor(t *testing.T) {
	creds := []Credential{
		{URL: "https://github.com/you", Auth: Auth{TokenEnv: "ORG"}},
		{URL: "https://github.com/you/infra.git", Auth: Auth{TokenEnv: "INFRA"}},
		{URL: "git@gitlab.com:team/", Auth: Auth{SSHKeyFile: "key"}},
	}
	tests := []struct {
		url, want string
	}{
		{"https://github.com/you/deploy.git", "ORG"},
		{"https://github.com/you/infra.git", "INFRA"},
		{"git@gitlab.com:team/apps.git", "key"},
		{"https://github.com/younger/deploy.git", ""},
		{"https://evil.example/https://github.com/you/x", ""},
	}
	for _, tt := range tests {
		c, ok := CredentialFor(creds, tt.url)
		got := c.TokenEnv + c.SSHKeyFile
		if got != tt.want || ok != (tt.want != "") {
			t.Errorf("CredentialFor(%q) = %q, %v; want %q", tt.url, got, ok, tt.want)
		}
	}
}

func TestLoadDiscovery(t *testing.T) {
	cfg, err := Load(writeConfig(t, `
discovery: docker
credentials:
  - url: https://github.com/you/
    token_env: GIT_TOKEN
`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Discovery != DiscoveryDocker || cfg.Credentials[0].TokenEnv != "GIT_TOKEN" {
		t.Errorf("got %+v", cfg)
	}

	for _, body := range []string{
		"discovery: portainer\n",
		"discovery: docker\ncredentials: [{token_env: X}]\n",
		"discovery: docker\ncredentials: [{url: x, token_env: A, token_file: B}]\n",
		"discovery: docker\ncredentials: [{url: x, tokn_env: A}]\n",
	} {
		if _, err := Load(writeConfig(t, body)); err == nil {
			t.Errorf("expected error for %q", body)
		}
	}
}
