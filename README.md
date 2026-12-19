# Logseq Self-hosted Images Monorepo

[![Build Sync Image](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/build-selfhost-sync-image.yml/badge.svg)](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/build-selfhost-sync-image.yml)
[![Build Sync Worker Image](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/build-selfhost-sync-worker-image.yml/badge.svg)](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/build-selfhost-sync-worker-image.yml)
[![Build Publish Image](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/build-selfhost-publish-image.yml/badge.svg)](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/build-selfhost-publish-image.yml)
[![Build Web Image](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/build-selfhost-web-image.yml/badge.svg)](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/build-selfhost-web-image.yml)
[![Bump Sync Ref](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/bump-selfhost-sync-ref.yml/badge.svg)](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/bump-selfhost-sync-ref.yml)
[![Bump Publish Ref](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/bump-selfhost-publish-ref.yml/badge.svg)](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/bump-selfhost-publish-ref.yml)
[![Bump Web Ref](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/bump-selfhost-web-ref.yml/badge.svg)](https://github.com/zuzuka28/logseq-selfhost/actions/workflows/bump-selfhost-web-ref.yml)
[![License](https://img.shields.io/github/license/zuzuka28/logseq-selfhost.svg)](https://github.com/zuzuka28/logseq-selfhost/blob/master/LICENSE)

This repository publishes six self-hosted images from one codebase:

- `ghcr.io/<owner>/logseq-selfhost-sync` (Logseq `deps/db-sync` node adapter)
- `ghcr.io/<owner>/logseq-selfhost-sync-worker` (Logseq `deps/db-sync` Worker with semantic REST and MCP APIs; incompatible storage with `sync`)
- `ghcr.io/<owner>/logseq-selfhost-publish` (Logseq `deps/publish` worker through Wrangler local runtime)
- `ghcr.io/<owner>/logseq-selfhost-web` (Logseq DB web app static bundle)
- `ghcr.io/<owner>/logseq-selfhost-web-authentik` (web app with Authentik integration)
- `ghcr.io/<owner>/logseq-selfhost-gateway` (Go OIDC gateway)

The Authentik integration is limited to authentication and Kubernetes deployment.
Graph workflows and plugins follow upstream Logseq behavior.

## Layout

- `images/sync`: sync image Docker/build/deploy/smoke files
- `images/sync-worker`: sync Worker image Docker/build/deploy/smoke files
- `images/publish`: publish image Docker/build/deploy/smoke files
- `images/web`: web image Docker/build/deploy/smoke files
- `images/web-authentik`: web image with minimal self-hosted authentication hooks
- `gateway`: Go gateway and authentication integration tests
- `deploy`: Kubernetes manifests and Authentik provider examples
- `.github/workflows`: reusable build/bump workflows and thin wrappers
- `mise.toml`: shared pinned toolchain for image builds

## Authentik integration

The `tenant-stack` workflow builds the gateway and Authentik web images from this
fork and publishes immutable `sha-<commit>` tags with source revision metadata.
Upstream Logseq versions remain pinned in the `UPSTREAM_*_REF` files. Standard
images retain their existing build workflows.

## Documentation

- [Kubernetes and Authentik with one tenant per user](docs/kubernetes-authentik.md)
- [Sync image guide](images/sync/README.md)
- [Sync Worker image guide](images/sync-worker/README.md)
- [Publish image guide](images/publish/README.md)
- [Web image guide](images/web/README.md)

## Upstream

- [Logseq repository](https://github.com/logseq/logseq)
- Custom sync server URL support: [logseq/logseq#12459](https://github.com/logseq/logseq/pull/12459)
- Semantic REST and MCP APIs: [logseq/logseq#12896](https://github.com/logseq/logseq/pull/12896)
- Publish server URL support is required in the Logseq client to point at `logseq-selfhost-publish`
- DB web branch currently tracked: `master`

## License

This repository is licensed under `AGPL-3.0-or-later` (see `LICENSE`).
