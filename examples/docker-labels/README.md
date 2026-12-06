# Finding repositories from container labels

Like Argo CD Image Updater, but the "where does this come from" part lives
on the service itself:

```yaml
labels:
  gumleaf.strategy: semver
  gumleaf.git.url: https://github.com/you/deploy.git
  gumleaf.git.file: web/docker-compose.yml
  gumleaf.git.branch: main   # optional
```

On every check gumleaf lists running containers that have `gumleaf.git.url`,
groups them by repo and branch, and checks the compose files they name. Deploy
a new stack with these labels and gumleaf picks it up on its next check. You
never edit gumleaf's config to add an app.

```
deploy/
├── gumleaf/docker-compose.yml   gumleaf + socket proxy
└── web/docker-compose.yml       an app, labels say where it lives
```

## Credentials are the allowlist

gumleaf only touches a discovered repo if its URL matches a `credentials`
entry. Matching is by prefix on whole path segments, and the longest match
wins:

```yaml
credentials:
  - url: https://github.com/you/           # every repo under you/
    token_env: GIT_TOKEN
  - url: https://github.com/you/infra.git  # this one uses its own token
    token_file: /run/secrets/infra_token
  - url: git@gitlab.com:team/
    ssh_key_file: /run/secrets/gitlab_key
```

A container labelled with any other URL is logged and skipped. A label alone
can't make gumleaf push somewhere you didn't allow.

## The Docker socket

Discovery needs to list containers, and the Docker socket is effectively root
on the host. So gumleaf doesn't mount it. The example runs
[socket-proxy](https://github.com/linuxserver/docker-socket-proxy) with only
`CONTAINERS=1`, on an internal network gumleaf alone can reach. gumleaf only
ever sends `GET /containers/json`, and the proxy refuses everything else.

## With Portainer

This works the same when Portainer deploys the stacks from Git. Put the labels
in the compose files in your repo, deploy `gumleaf/` as a Git stack with
`GIT_TOKEN` set as a stack environment variable, and turn on GitOps updates
for your app stacks so Portainer redeploys when gumleaf pushes. See
[../portainer](../portainer) for the Portainer settings.

## Mixing with a repository list

`repositories:` still works next to `discovery: docker`. If both name the same
repo and branch, the compose files are merged and the listed entry's name and
auth win.
