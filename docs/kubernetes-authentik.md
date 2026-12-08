# Logseq on Kubernetes with Authentik

Each tenant runs a dedicated Go gateway, standard Logseq sync server, and web
client for exactly one user. Each Pod has three containers and its own namespace,
PVC, and HTTPS origin, such as `alice.notes.example.com`. The Service exposes only
the Go gateway. Scale by adding users' tenants, not replicas: the sync server's
SQLite storage requires one active instance per volume.

## Components

- `gateway/`: a Go service with OpenAPI contracts, handler/service/repository
  layers, OIDC Authorization Code + PKCE, and nonce, signature, issuer, and audience
  validation.
- `web/`: native ClojureScript authentication and plugin integration, plus a
  profile worker following Logseq's worker RPC and shared-service conventions.
- `patches/web-authentik.patch`: source hooks for authentication, native graph
  startup, plugin persistence, and package preparation. Graph schemas, graph sync
  protocol, and graph permissions retain upstream behavior.
- `images/web-authentik/`: a separate web image; the original `images/web/` remains
  available.
- `deploy/kubernetes/base/`: portable ConfigMap, Service, and StatefulSet manifests.
  PVC, route, and NetworkPolicy examples are provided separately in `examples/`.
- `deploy/authentik/blueprint.example.yaml`: an example provider and scope mappings.

## Identity and permissions

Configure a confidential OAuth2/OIDC provider in Authentik with the scopes
`openid profile email offline_access logseq`. Register the exact redirect URI
`https://<tenant-host>/selfhost/callback`. The `logseq` scope adds
`logseq_user_id = str(request.user.uuid)`. The example blueprint reads the client
ID and secret from `AUTHENTIK_LOGSEQ_CLIENT_ID` and
`AUTHENTIK_LOGSEQ_CLIENT_SECRET`.

Set `userId` to the owner's canonical, nonzero Authentik user UUID. Every tenant
has exactly one owner; another user's verified identity cannot access it.
Usernames, email addresses, and group membership do not grant access. The owner
must also have access to the Authentik application. Missing or invalid owner
configuration prevents startup.

The Go gateway stores Authentik refresh tokens on the server in AES-GCM encrypted
records. The browser receives a random HttpOnly, Secure, SameSite=Lax session
cookie and a short-lived internal JWT. The JWT is bound to the tenant's issuer,
audience, and RSA key, and preserves the user's UUID. The `cognito:*` fields provide
compatibility with the standard sync server; sign-in does not call Cognito.

Every HTTP and WebSocket request requires a valid session. Before forwarding a
request, the gateway strips client-supplied Authorization, cookie, and operator
headers and signs the authenticated identity itself. It also removes the `token`
URL parameter. The sync server's signature verification remains enabled.

The gateway refreshes OIDC claims on requests, with a maximum cache lifetime of
five minutes. Active WebSocket connections are checked every 30 seconds. A refresh returning a different identity revokes the browser session. Signing
out immediately revokes the session and closes its connections. Sessions have an
absolute lifetime of eight hours.

## Deployment

1. Create a separate namespace for each tenant. Configure DNS and TLS.
2. Create an Authentik provider using the example and grant users access.
3. Create a Secret named `logseq-credentials` in the namespace, with the keys
   `oidc-client-secret` and `session-secret`. The latter is a base64-encoded random
   32-byte value, unique to each tenant; generate it with `openssl rand -base64 32`.
   Use Vault/External Secrets or create the Secret locally. Keep secret values out
   of Git, ConfigMaps, Docker build arguments, and CI logs.
4. Create a PVC named `logseq-data` using the example. For SQLite, use local or
   block storage with correct POSIX locking and fsync behavior; do not use NFS for
   this database.
5. Create a Kustomize overlay over `base/`: set the namespace, replace
   `logseq-config.data.config.yaml`, configure the sync container's issuer,
   audience, and base URL, and pin image tags or digests. See
   `gateway/config/config.example.yaml` for configuration. Leave secrets empty in
   YAML: the gateway reads them from `OIDC_CLIENT_SECRET` and `SESSION_SECRET`.
6. Apply NetworkPolicy rules adapted to your ingress controller selectors, DNS,
   Authentik, and public HTTPS plugin downloads. Ports 8080 and 8787 must not be reachable by
   neighboring Pods or ingress. Your networking implementation must enforce
   NetworkPolicy.
7. Add an HTTPS HTTPRoute to the `logseq:80` Service. Preserve the original Host.
   For a private CA, mount a trusted bundle and set `SSL_CERT_FILE`; TLS
   verification does not need to be disabled.

The public base intentionally contains only example addresses and UUIDs. Replace
them before deployment. Replace the `dev` tags as well: the `tenant-stack` workflow
publishes `ghcr.io/<owner>/logseq-selfhost-{gateway,web-authentik}:sha-<commit>`.
On a GitHub fork, you may need to enable Actions and make the generated GHCR
packages public once. The sync image is also built by this fork and pinned by
digest; the standard image workflows publish it under `ghcr.io/<owner>`.

## Tenant isolation

Provision a separate namespace, PVC, HTTPS origin, and configured owner for each
user. Publish only provisioned tenant addresses and register each exact OIDC
callback. Automatic tenant provisioning is not implemented.

Each tenant completes its own OIDC code flow. Cookies use the `__Host-` prefix,
omit `Domain`, and remain on their own subdomain. Separate origins isolate local
graphs in OPFS, IndexedDB, and localStorage. Signing out clears local data only
for that tenant after explicit confirmation.

## Graphs and plugins

The first session creates a server-synchronized **Demo** graph with the standard
Logseq encryption password flow. Existing local graphs are restored first. A fresh
browser downloads an existing server graph automatically when only one is
available, or opens the native **All graphs** page when several are available.
A failed server listing never triggers graph creation. Use the native graph
selector and **All graphs** page to create, open, synchronize, or delete graphs.
The normal restriction on deleting the only local Demo graph remains in place;
server deletion is a separate action requiring graph management permission.

Use the native **Plugins** menu for installed plugins, marketplace packages,
and settings. Developer mode also exposes the native **Load from web URL** action.
There is no self-hosted toolbar or graph dialog.

Plugin state belongs to a user within a tenant and persists across graph switches.
A dedicated ClojureScript worker stores installed package descriptors, preferences,
settings, user files, and a durable operation queue in a private SQLite/WASM OPFS
pool. Logseq's shared-service election gives one worker ownership of that pool
across tabs. Saving data and enqueueing its operation use one local transaction.
Closing or reloading a tab retains pending operations.

The gateway serves the `/selfhost/profile-sync/push`, `/pull`, and `/events`
protocol. Each operation has an immutable UUID and a base revision. The server
stores the document, journal entry, and replay acknowledgement in one SQLite
transaction. Replaying a request returns the original acknowledgement. Stale
writes return the current revision, including deletion tombstones. Clients merge
independent field changes and retain overlapping conflicts locally; a native
notification explains that editing the affected settings resolves the conflict.
The WebSocket sends change hints; clients pull ordered changes by cursor after
notifications and reconnects. A periodic catch-up also covers missed hints.
The complete journal is retained; no cursor expiry or history compaction is
currently performed. Profile data does not inherit graph E2EE.

The profile database lives at `<dataDirectory>/profile.sqlite` on the tenant
PVC. The gateway opens one connection pool at startup, uses transactions per
request, and closes the pool after HTTP shutdown. Separate tenants use separate data directories. The old `/selfhost/profile/*`
API has been removed. At startup, the repository imports legacy JSON records for the configured
owner transactionally and marks the import complete, preserving the original files.
Browser-only plugin records are imported once after server catch-up; existing
server documents and tombstones take precedence. Graph databases are untouched.

The gateway downloads web plugin resources over HTTPS and caches fetched files on
the PVC, separately for each user and package version. Subsequent loads use the
cached files, including when their original source is unavailable. The adapter
rebuilds the unmodified upstream plugin SDK from source and prepares transient
resource URLs in ClojureScript before registration. Session grants are never
persisted in synchronized package descriptors.
Native desktop-only plugins still require desktop APIs and are not made compatible
by storing them on a server. Plugins that contact external services still need
those services, and resources not fetched yet still require their source.

Plugin resource URLs carry an encrypted, session-bound capability usable only for
resource reads. The gateway revalidates the session before each cached or remote
read; sign-out revokes the capability. Downloads strip credentials, reject private
and loopback destinations, validate DNS answers and redirects, and enforce a
16 MiB per-resource limit. Profile sync requests have a 1 MiB limit. Failed sends remain in the local
queue. Native sign-out waits for synchronization and refuses to discard pending
operations or unresolved conflicts. The explicit gateway logout confirmation
warns before clearing browser storage.

An internal per-user encryption marker also persists on the PVC so the standard
sync client's encrypted user key can be reopened after sign-out or on another
device. This marker is separate from Authentik provider credentials and cannot be
read or changed through plugin profile endpoints.
Encrypted graphs retain the standard Logseq encryption password flow. Keep that
password: a fresh device requests it to decrypt the user's private key; Authentik
sign-in does not replace the encryption password.

## Local development and checks

You need Go 1.27, Node 24, Docker, and kubectl to render the manifests.
All repository text, including interface messages and test fixtures, is written
in English. `make language` checks for accidental Cyrillic text.

```bash
make language test lint generate web manifests
git diff --exit-code -- gateway/internal/handler/rest/web/gen
docker build -f gateway/Dockerfile -t logseq-selfhost-gateway:dev .
docker build -f images/web-authentik/Dockerfile \
  --build-arg LOGSEQ_REF="$(cat images/web/UPSTREAM_LOGSEQ_DB_REF)" \
  -t logseq-selfhost-web-authentik:dev .
```

Integration tests use a temporary HTTPS OIDC provider, real signatures, disposable
SQLite databases, file storage, and HTTP/WebSocket protocols. They do not require a live cluster or IdP.
The separate `make test-sync` command starts the pinned standard sync image in
Docker and verifies multiple named graphs, rejection of an unrelated user's UUID,
and upstream permission grants. Browser tests start the production gateway
composition with disposable web/sync containers and a test OIDC provider:

```bash
LOGSEQ_WEB_IMAGE=logseq-selfhost-web-authentik:dev \
CHROME_BIN=/usr/bin/google-chrome \
LOGSEQ_TEST_PLUGIN_BASE=https://raw.githubusercontent.com/<owner>/<repo>/<commit>/web/tests/fixtures/plugin \
make test-browser
```

Set `LOGSEQ_TEST_PLUGIN_BASE` to the committed fixture directory for the plugin
scenario. Without it, the browser test covers automatic Demo creation, native
named graph creation, switching,
sign-out, and reopening encrypted graphs from a fresh browser profile. With the
fixture, it also verifies native plugin installation, settings and binary files,
remote changes on a second device, recovery of pending operations after a browser
restart, independent-field merging, and explicit conflict resolution. A test-only
transport wrapper simulates profile service outages and closes that device's
WebSockets; it is not included in the gateway binary.

Tests also cover another tenant's cookie, incorrect issuer/audience/nonce,
changed owner claims, request middleware order, CSRF, header spoofing, storage encryption, and sign-out.

If Docker cannot reach download.clojure.org, download the pinned CLI archive into
a separate directory as `clojure.tar.gz` and add
`--build-context clojure-cache=/absolute/path/to/catalog`. The checksum is verified
as it is during a normal download. Do not commit the archive.

## Updates and backups

`images/web/UPSTREAM_LOGSEQ_DB_REF` pins the upstream version. When updating it,
CI first runs `git apply --check` against the minimal patch, then builds the web
client. A conflict stops the build; the patch is not applied with fuzz, and compiled
JavaScript is not edited. After building, verify real sign-in, graph creation,
reopening graphs, sync, attachments, and member invitations.

Before taking a file backup, stop the tenant's StatefulSet and wait for its Pod
to be deleted. Back up the entire PVC, including sync SQLite/WAL files,
attachments, and the entire gateway directory: its RSA key, user profiles,
encryption markers, and downloaded plugin files. Back up the Secret or Vault separately.
Test restores in a separate namespace with a separate hostname. Changing
`session-secret` makes existing sessions unreadable and requires users to sign
in again.

Logseq stores local graph copies in the browser. Different tenants use different
origins. The bootstrap prevents startup when the browser profile contains data
belonging to another UUID; sign-out clears local storage after explicit
confirmation. Export unsynced changes before signing out.

This authentication integration targets the web client. Standard desktop/mobile
clients using Cognito sign-in, and API clients without a browser cookie, require
a separate OIDC integration. The semantic API, PAT/MCP, and publish server are not
exposed by this stack. The repository's existing images retain their separate
operating modes.
