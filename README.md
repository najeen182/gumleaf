<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/wordmark-dark.svg">
    <img src="assets/wordmark-light.svg" alt="gumleaf" width="300">
  </picture>
</p>

Keeps the image tags in your `docker-compose.yml` files up to date by
committing to Git, the way Argo CD Image Updater does for Kubernetes.

Koalas only eat fresh gum leaves. gumleaf does the same for your images.

<p align="center">
  <img src="assets/demo.gif" alt="gumleaf dry run finding nginx 1.27.0 can move to 1.27.5 in its own example compose file" width="800">
</p>

<sub>A dry run against this repo's own
[example](examples/portainer/web/docker-compose.yml). Without `-dry-run`,
gumleaf commits the new tag.</sub>

## Why

I run a handful of servers with plain Docker Compose and keep the compose
files in Git. Watchtower is archived and updates containers behind Git's back.
What's Up Docker is good but edits files on the server itself. I wanted the
Argo CD Image Updater workflow: a tool watches registries, picks the next
version by a rule I set per service, and pushes a commit. Deploying from Git
stays someone else's job.

gumleaf doesn't need the Docker socket. The one exception is optional label
discovery, and even then it only lists containers through a read-only proxy.
It only changes Git: redeploying after a commit is up to Portainer, CI or
whatever you already use. See [Limitations](#limitations) for what it
doesn't cover.

## Quick start

About five minutes, with a GitHub repo you can push to.

1. Commit a compose file with an old tag to that repo, as
   `docker-compose.yml` on `main`:

   ```yaml
   services:
     web:
       image: nginx:1.27.0
       labels:
         gumleaf.strategy: semver
         gumleaf.constraint: "~1.27"
         gumleaf.allow-tags: ^\d+\.\d+\.\d+$$
   ```

2. Create a fine-grained token for that repo with **Contents: read and
   write**, and `export GIT_TOKEN=github_pat_...`.

3. See what gumleaf would do, without changing anything:

   ```sh
   docker run --rm -e GIT_TOKEN -e GUMLEAF_CONFIG='
   repositories:
     - url: https://github.com/you/your-repo.git
       auth: { token_env: GIT_TOKEN }
       compose_files: [docker-compose.yml]
   ' ghcr.io/najeen182/gumleaf:0.4.0 run -once -dry-run
   ```

   It logs a `newer image` line for `web`, from `1.27.0` to the latest
   1.27 patch.

4. Run the same command without `-dry-run`. The repo gets a commit,
   `bump web to nginx:1.27.x`, that changes only the tag.

[Running it](#running-it) shows how to keep gumleaf running next to your
other services.

## How it looks

Add labels to the services you want gumleaf to manage:

```yaml
services:
  web:
    image: nginx:1.27.0
    labels:
      gumleaf.strategy: semver
      gumleaf.constraint: "~1.27"          # patch updates only
      gumleaf.allow-tags: ^\d+\.\d+\.\d+$$ # skip -alpine, -perl, ...
```

When `nginx:1.27.5` shows up, gumleaf pushes:

```
bump web to nginx:1.27.5

web: nginx:1.27.0 -> nginx:1.27.5

file: stacks/web/docker-compose.yml
```

Only the tag changes. Comments, quoting and formatting stay as they were.
Services without a `gumleaf.strategy` label are left alone.

## Labels

| Label | Meaning |
|---|---|
| `gumleaf.strategy` | How to pick the next tag: `semver` or `newest-build`. |
| `gumleaf.constraint` | A semver range: `~1.27`, `^2`, `>=1.4, <2`. Empty means newest stable. |
| `gumleaf.allow-tags` | A regex a tag must match. Remember `$$` for `$` in compose files. |
| `gumleaf.tag-suffix` | A variant like `-alpine`. Only tags ending in it count, and it's ignored when comparing versions. |
| `gumleaf.git.url` | Repo this compose file lives in. Only read with `discovery: docker`. |
| `gumleaf.git.file` | Path of this compose file inside that repo. |
| `gumleaf.git.branch` | Branch, default `main`. |
| `gumleaf.git.write` | `push` (default) or `merge-request`. See [merge requests from labels](#merge-requests-from-labels). |
| `gumleaf.merge_request.assignees`, `gumleaf.merge_request.reviewers` | Comma-separated usernames for those merge requests. |

Prereleases (`1.29.0-rc.1`) are skipped unless the constraint asks for them,
e.g. `>=1.29.0-0`.

For variant tags, set the suffix. This moves `nginx:1.27-alpine` to
`nginx:1.27.5-alpine` and never to `1.27.5` or `1.27.5-perl-alpine`:

```yaml
    image: nginx:1.27-alpine
    labels:
      gumleaf.strategy: semver
      gumleaf.constraint: "~1.27"
      gumleaf.tag-suffix: -alpine
```

For tags without a version, like the `develop-9455d490` your CI pushes on
every merge, use `newest-build`. It picks the tag whose image was built last,
going by the build date in the image itself:

```yaml
    image: registry.example.com/team/api:develop-33877ec3
    labels:
      gumleaf.strategy: newest-build
      gumleaf.allow-tags: ^develop-[0-9a-f]{8}$$
```

`allow-tags` is required here. It keeps moving tags like `develop-latest` and
other branches out, and it's how many tags gumleaf has to look at: it reads
the build date of each matching tag once, then remembers it. A tag pushed a
second time keeps its first date until gumleaf restarts. Images built with
a fixed date, as some reproducible builds do, can't be told apart.

Images shared through a YAML anchor (`<<: *x-app`) are bumped once, in the
anchor, and every service using it moves along. The labels only need to be
on one of those services. Mind that a service's own `labels` replace the
anchor's, as in Compose.

If you'd rather not touch the compose file, put a `.gumleaf.yml` next to it.
It overrides the labels:

```yaml
services:
  web:
    strategy: semver
    constraint: "^1"
```

## Running it

gumleaf needs a `gumleaf.yml`:

```yaml
repositories:
  - url: https://github.com/you/deploy.git
    branch: main                 # default
    auth:
      token_env: GIT_TOKEN       # or token_file, or ssh_key_file
    compose_files:
      - stacks/web/docker-compose.yml
      - stacks/monitoring/docker-compose.yml

  - url: git@gitlab.com:you/apps.git
    auth:
      ssh_key_file: /run/secrets/apps_key
    compose_files:
      - api/docker-compose.yml

author:
  name: gumleaf
  email: gumleaf@example.com
interval: 5m                     # default, minimum 1m
```

One gumleaf can watch as many repositories as you like, each with its own
credentials. An image used in several repos is looked up once per check.

Then run it next to your other services. This matches the config above: a
token for the GitHub repo, an SSH key for the GitLab one.

```yaml
services:
  gumleaf:
    image: ghcr.io/najeen182/gumleaf:0.4.0
    restart: unless-stopped
    environment:
      GIT_TOKEN: ${GIT_TOKEN}
    volumes:
      - ./gumleaf.yml:/etc/gumleaf/gumleaf.yml:ro
      - ./apps_key:/run/secrets/apps_key:ro
      - ./known_hosts:/home/nonroot/.ssh/known_hosts:ro
      - gumleaf-data:/var/lib/gumleaf

volumes:
  gumleaf-data:
```

Or with the binary: `gumleaf run -config gumleaf.yml`. Add `-dry-run` to see
what it would change, and `-once` to check once and exit.

### Keeping the config in Git (Portainer and friends)

You can skip the file and put the whole config in the `GUMLEAF_CONFIG`
environment variable, inline in gumleaf's own compose file:

```yaml
services:
  gumleaf:
    image: ghcr.io/najeen182/gumleaf:0.4.0
    environment:
      GIT_TOKEN: ${GIT_TOKEN}
      GUMLEAF_CONFIG: |
        repositories:
          - url: https://github.com/you/deploy.git
            auth: { token_env: GIT_TOKEN }
            compose_files: [web/docker-compose.yml]
```

Then gumleaf's stack lives in the same deploy repo as everything else, and
only the token stays outside Git. This is the way to go with Portainer CE,
which can't mount files from a Git stack. See
[examples/portainer](examples/portainer) for a full setup where gumleaf pushes
and Portainer redeploys.

Each token or key needs write access to its own repo and nothing else. A
fine-grained GitHub token, a GitLab project access token or a deploy key with
write access all work.

### Merge requests instead of pushing

If the branch is protected, or you want someone to look at each bump before
it deploys, let gumleaf open a merge request instead:

```yaml
repositories:
  - url: https://gitlab.example.com/team/deploy.git
    auth: { token_env: GIT_TOKEN }
    compose_files: [web/docker-compose.yml]
    merge_request:
      provider: gitlab        # github, gitlab, gitea or bitbucket
      assignees: [you]        # optional, usernames
      reviewers: [alice, bob]
```

Each compose file gets its own branch, `gumleaf/web-docker-compose.yml`, and
one merge request (a pull request on GitHub, Gitea and Bitbucket). When a
newer image shows up while it's still open, gumleaf force-pushes the branch
and updates the request rather than opening another. Merging is up to you.
If you close one without merging, gumleaf leaves those versions alone and
only opens a new request once something newer appears.

| Host | `provider` | Notes |
|---|---|---|
| GitHub, GitHub Enterprise | `github` | |
| GitLab, gitlab.com or self-hosted | `gitlab` | Subgroups work. |
| Gitea, Forgejo, Codeberg | `gitea` | |
| Bitbucket Cloud | `bitbucket` | Push with `auth.username: x-token-auth` and a repository access token. |

`provider` can be left out for github.com, gitlab.com, bitbucket.org and
codeberg.org. The API address comes from the repository's host
(`https://<host>/api/v4` for GitLab); set `api_url` if yours differs. It must
be HTTPS. The token needs to be allowed to push branches and open requests:
`api` scope on GitLab, pull requests read and write on GitHub. gumleaf uses
the repository's HTTPS token unless you set `merge_request.token_env` or
`token_file`, which you need with an SSH remote.

Assignees and reviewers are set when gumleaf opens a request. Updates leave
them alone, so whatever you change by hand sticks. Bitbucket only has
reviewers, given as account IDs (`557058:...`) or UUIDs (`{...}`) rather
than usernames. If someone can't be assigned, say a username that doesn't
exist, the request still opens and the error is logged.

### Finding repos from container labels

If you'd rather not list repos in gumleaf's config at all, let each service
say where it lives, the way Argo CD Image Updater reads it from the
Application:

```yaml
services:
  web:
    image: nginx:1.27.0
    labels:
      gumleaf.strategy: semver
      gumleaf.git.url: https://github.com/you/deploy.git
      gumleaf.git.file: web/docker-compose.yml
```

gumleaf's config then shrinks to credentials:

```yaml
discovery: docker
docker_host: tcp://socket-proxy:2375
credentials:
  - url: https://github.com/you/
    token_env: GIT_TOKEN
```

On every check gumleaf lists running containers with `gumleaf.git.url` and
checks the compose files they name, so a newly deployed stack is picked up
without touching gumleaf. `credentials` doubles as the allowlist: a repo
whose URL doesn't match an entry is skipped. Put a socket proxy that only
allows listing containers in front of Docker rather than mounting the socket.
[examples/docker-labels](examples/docker-labels) has the full setup.

#### Merge requests from labels

A stack can ask for its bumps to go through a merge request, like Argo CD
Image Updater's `write-back-method` annotation:

```yaml
labels:
  gumleaf.git.url: https://gitlab.example.com/team/deploy.git
  gumleaf.git.file: web/docker-compose.yml
  gumleaf.git.write: merge-request
  gumleaf.merge_request.reviewers: alice,bob
```

Where to open it comes from the matching `credentials` entry, the same way
the token does. Labels only pick the people:

```yaml
credentials:
  - url: https://gitlab.example.com/team/
    token_env: GIT_TOKEN
    merge_request:
      provider: gitlab        # not needed for github.com, gitlab.com, ...
      reviewers: [lead]       # used when the labels name nobody
    require_merge_request: true
```

`require_merge_request` sends every bump for those repos through a merge
request, whatever the labels say. Anyone who can deploy a stack can set
its labels, so this is how you keep a protected branch protected. If
several containers point at the same repo and branch and one of them asks
for a merge request, they all get one, with the people from all of them.

### Config reference

Per repository, under `repositories:`

| Key | Default | Meaning |
|---|---|---|
| `url` | required | HTTPS or SSH URL of the repo. |
| `compose_files` | required | Paths inside the repo. |
| `name` | end of the URL | Shown in logs as `repo=...` and used as the clone folder name. Set it when two URLs end the same way, e.g. two `deploy.git` repos. |
| `branch` | `main` | Branch to read and push to. |
| `auth.token_env` | | Environment variable holding an HTTPS token. |
| `auth.token_file` | | File holding an HTTPS token, e.g. a Docker secret. |
| `auth.ssh_key_file` | | Private key for SSH URLs. |
| `auth.ssh_passphrase_env` | | Environment variable with the key's passphrase, if it has one. |
| `auth.username` | `x-access-token` | Username sent with an HTTPS token. Only Bitbucket cares: use `x-token-auth`. |
| `merge_request.provider` | from the host | `github`, `gitlab`, `gitea` or `bitbucket`. Turns on [merge requests](#merge-requests-instead-of-pushing). |
| `merge_request.api_url` | from the host | The host's API, HTTPS only. |
| `merge_request.token_env`, `merge_request.token_file` | the repo's token | API token for opening requests. |
| `merge_request.assignees`, `merge_request.reviewers` | | Usernames to set on new requests, up to 20 each. Bitbucket takes reviewers only, by account ID. |

Use one of `token_env`, `token_file` or `ssh_key_file` per repo. Secrets never
go in `gumleaf.yml` itself. A repo without `auth` uses the matching
`credentials` entry, if there is one.

Discovery and credentials

| Key | Default | Meaning |
|---|---|---|
| `discovery` | off | `docker` to find repos from `gumleaf.git.*` labels on running containers. |
| `docker_host` | `DOCKER_HOST`, then `unix:///var/run/docker.sock` | Docker API for discovery. `unix://`, `tcp://`, `http://` or `https://`. |
| `credentials[].url` | required | URL prefix, matched on whole path segments. The longest match wins. |
| `credentials[].token_env`, `token_file`, `ssh_key_file`, `ssh_passphrase_env` | | Same as `auth.*` above. Leave all out to allow a repo that needs no auth. |
| `credentials[].merge_request` | | Same keys as `merge_request` above, for discovered repos whose labels ask for [merge requests](#merge-requests-from-labels). |
| `credentials[].require_merge_request` | `false` | Open merge requests for every discovered repo under this URL, even when its labels say `push`. |

Discovered repos are named after their URL, e.g. `github.com-you-deploy`.
You need `repositories`, `discovery: docker`, or both.

Global

| Key | Default | Meaning |
|---|---|---|
| `author.name` | `gumleaf` | Commit author. |
| `author.email` | `gumleaf@localhost` | Commit author email. |
| `interval` | `5m` | Time between checks. Minimum `1m`. |
| `registry_timeout` | `30s` | Timeout for one registry request. |
| `data_dir` | `/var/lib/gumleaf` | Clones live in `<data_dir>/repos/<name>`. gumleaf owns them and resets them on every check, so don't edit files there. |
| `log_level` | `info` | `debug`, `info`, `warn` or `error`. |

Unknown keys are an error, so a typo doesn't silently fall back to a default.

The config is read from `GUMLEAF_CONFIG` when it's set, otherwise from the
`-config` file (default `gumleaf.yml`, `/etc/gumleaf/gumleaf.yml` in the
image). Setting both is an error.

### Private registries and SSH

gumleaf reads registry logins from `~/.docker/config.json`. In the container
that's `/home/nonroot/.docker/config.json`. Credential helpers aren't in the
image, so the file needs the `auth` entries directly.

For SSH, mount the key and a `known_hosts` file into `/home/nonroot/.ssh/`.
Host keys are always checked.

## How it works

```mermaid
flowchart LR
  subgraph gumleaf
    check[every interval] --> pick[pick the next tag<br/>per service]
  end
  git[(Git repo<br/>compose files)] -->|fetch| check
  docker[Docker, optional<br/>through a socket proxy] -.->|gumleaf.git.* labels| check
  registry[Registries] -->|tags, build dates| pick
  pick -->|commit and push,<br/>or merge request| git
  git -->|redeploy| deployer[Portainer, CI, ...]
```

Every interval gumleaf works out which repos to check (the list, plus any
found on container labels), then fetches each one and resets its own clone to
the remote branch. A repo is cloned the first time it's needed. For each
managed service it lists tags from the registry and picks the next one. Then
it makes one commit per changed compose file and pushes. If the push loses a
race with someone else, the commit is dropped and retried on the next run. A
repo that fails (expired token, host down) is logged and skipped; the others
carry on, and it's tried again next time.

## Limitations

- Discovery only sees running containers. A stack that's stopped isn't
  checked until it's up again.
- Anyone who can deploy a stack can point its `gumleaf.git.*` labels at a
  repo, as long as a `credentials` entry matches it. Keep those entries
  narrow, and set `require_merge_request` where a branch must stay
  protected.
- Image tags with variables (`nginx:${TAG}`) are skipped.
- A digest pinned next to a tag (`nginx:1.27@sha256:...`) is dropped on bump.
- Docker Hub limits anonymous requests. Log in if you watch many images.

## Planned

- `digest` strategy, for tags like `stable` that are pushed again in place

## License

MIT
