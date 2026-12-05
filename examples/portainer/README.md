# gumleaf with Portainer

This is the setup I'd use when Portainer deploys stacks from Git. Everything,
including gumleaf's own config, lives in one deploy repo:

```
deploy/
├── gumleaf/docker-compose.yml   gumleaf itself, config inline
└── web/docker-compose.yml       an app, with gumleaf labels
```

The loop:

1. gumleaf sees `nginx:1.27.5` and pushes a commit to `web/docker-compose.yml`.
2. Portainer notices the new commit and redeploys the `web` stack.

Nobody touches the server, and every update is a commit you can revert.

## Why the config is inline

Portainer CE can't bind mount files from a Git stack (relative paths are a
Business Edition feature), so `./gumleaf.yml:/etc/gumleaf/gumleaf.yml` won't
work there. gumleaf reads its whole config from the `GUMLEAF_CONFIG`
environment variable instead, so it can sit right in the compose file.

The token is the only thing that stays out of Git. Portainer substitutes
`${GIT_TOKEN}` from the stack's environment variables.

## Setup

1. Copy `gumleaf/` and `web/` into your deploy repo and change the repo URL
   in `GUMLEAF_CONFIG`.
2. Create a token that can push to the deploy repo: a fine-grained GitHub
   token with *Contents: read and write*, or a GitLab project access token
   with `write_repository`.
3. In Portainer, add the **web** stack: *Stacks → Add stack → Repository*.
   - Compose path: `web/docker-compose.yml`
   - Turn on **GitOps updates**, polling every few minutes or a webhook.
   - Turn on **Re-pull image** so the new tag is pulled on redeploy.
4. Add the **gumleaf** stack the same way.
   - Compose path: `gumleaf/docker-compose.yml`
   - Add the environment variable `GIT_TOKEN` with your token.
   - GitOps updates on as well, so config changes and gumleaf's own
     upgrades are picked up.

Portainer needs its own read access to the repo if it's private. That's a
separate, read-only token you set in the stack's authentication settings.

## Check it before it pushes

Look at the gumleaf stack's logs in Portainer after it starts. On the first
run you'll see a `newer image` line for anything that's behind, then a
`pushed` line with the commit. To try it without pushing, temporarily set the
stack's command to `run -dry-run`.

## Adding another app

Give its services `gumleaf.*` labels and add its compose file to
`compose_files` in the gumleaf stack. Both changes are commits, and
Portainer applies them on its next poll.
