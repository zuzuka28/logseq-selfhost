# Logseq on Kubernetes with Authentik

Each tenant runs its own Go gateway, standard Logseq sync server, and web client,
with a separate namespace, PVC, and HTTPS origin. Examples are
`alice.notes.example.com` and `family.notes.example.com`. Each Pod contains three
containers; the Service exposes only the Go gateway port. Scale by adding tenants,
not replicas: the sync server's SQLite storage requires one active instance per
volume.

An optional space selection portal runs at a shared address such as
`notes.example.com`. After signing in through Authentik, users see only their
accessible tenants and follow a link to `<tenant-id>.notes.example.com`.
`tenant-id` names a specific space, such as `alice` or `family`; the
`personal`/`shared` type defines its access policy, not a shared address for all
users.

## Components

- `gateway/`: a Go service with OpenAPI contracts, handler/service/repository
  layers, OIDC Authorization Code + PKCE, and nonce, signature, issuer, and audience
  validation.
- `web/`: a TypeScript bootstrap, server-backed plugin adapter, graph picker, and
  a separate ClojureScript integration namespace.
- `patches/web-authentik.patch`: narrow hooks for authentication, startup graph
  selection, plugin persistence, and plugin resource URLs in eight upstream files.
  The database schema, sync protocol, and graph permissions are unchanged.
- `images/web-authentik/`: a separate web image; the original `images/web/` remains
  available.
- `deploy/kubernetes/base/`: portable ConfigMap, Service, and StatefulSet manifests.
  PVC, route, and NetworkPolicy examples are provided separately in `examples/`.
- `deploy/kubernetes/portal/`: the Go portal, without web or sync containers.
- `deploy/authentik/blueprint.example.yaml`: an example provider and scope mappings.

## Identity and permissions

Configure a confidential OAuth2/OIDC provider in Authentik with the scopes
`openid profile email offline_access groups logseq`. Register exact redirect URIs:
`https://<tenant-host>/selfhost/callback` for each tenant and
`https://<portal-host>/selfhost/callback` for the portal. The `logseq` scope adds
`logseq_user_id = str(request.user.uuid)`; the `groups` scope returns the user's
group names. The example blueprint reads the client ID and secret from
`AUTHENTIK_LOGSEQ_CLIENT_ID` and `AUTHENTIK_LOGSEQ_CLIENT_SECRET`.

For a personal tenant, set `tenantType: personal` and provide exactly one UUID in
`allowedUserIds`. Usernames and email addresses do not determine ownership.
For a shared tenant, set `tenantType: shared`, leave `allowedUserIds` empty, and
list permitted groups in `allowedGroups`. Users must also have access to the
Authentik application itself. An empty or invalid policy prevents startup.

Membership in a shared tenant permits access to that instance. Individual graph
permissions retain their standard behavior: the owner invites another member
through the Logseq interface. Before receiving an invitation, the member must sign
in to that shared tenant so the sync server registers their UUID and email address.
This is particularly important for E2EE key exchange. Tenant membership does not
automatically grant access to every graph.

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
five minutes. Active WebSocket connections are checked every 30 seconds. Removing
a user from a permitted group revokes access at the next claims refresh. Signing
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

## Portal and tenant subdomains

For the portal, create a separate namespace, a `logseq-data` PVC, and a unique
`session-secret`. Use an overlay over `deploy/kubernetes/portal/` and configure
its ConfigMap with the general `access-logseq` sign-in policy and the `spaces`
catalog. Each entry contains `id`, `name`, `url`, and the same access policy as
the tenant itself. Its URL must match `https://<id>.<portal-host>`; invalid URLs
and empty policies prevent startup. In the tenant configuration, `tenantId` must
match the space identifier; `portalUrl` adds a link back to space selection on
the account page.

Point `*.<portal-host>` DNS at the public ingress. Publish routes only for tenants
that have been provisioned. Issue certificates for each exact hostname through
HTTP-01, or use a wildcard certificate through DNS-01. Wildcard DNS alone neither
creates tenants nor grants access. For a new user or group, provision an instance
from `base/`, its access policy, an exact OIDC callback, an HTTPS route, and a portal
catalog entry. Automatic provisioning is not implemented.

The portal and each tenant complete their own OIDC code flow. An existing
Authentik session provides SSO without asking for the password again. Cookies use
the `__Host-` prefix, omit `Domain`, and remain on their own subdomain. The portal
does not pass sessions or tokens between subdomains; each tenant independently
checks access. Signing out of the portal ends only the portal session; signing
out of a tenant ends only that tenant's session.

Separate origins isolate local graph copies in IndexedDB, OPFS, and localStorage.
Switching spaces preserves each space's local unsynced changes. Signing out
requires explicit confirmation before clearing local data for that subdomain.

## Graphs and plugins

On first access, enter a graph name and choose whether to enable end-to-end
encryption. The integration creates a server-synchronized graph instead of an
automatic demo graph. Use **Graphs** to switch between local and remote graphs,
and **New graph** to create another named graph. There is no application-level
limit on graph count; available disk and memory remain practical limits. Existing
graphs, including an older graph named Demo, are preserved. A fresh browser offers
the existing server graphs before offering to create a new one.

Plugins belong to a user within a tenant. Installed plugin records, preferences,
settings, and plugin user files are stored under the gateway data directory on
the tenant PVC, keyed by the authenticated immutable user UUID. A shared tenant
does not share one user's installed plugins or preferences with other users.
Switching graphs within the same tenant keeps that user's plugins. The next
browser session, including another device, loads the saved plugin records and
settings from the server. Existing browser-only plugin records are migrated after
the user's identity has been verified; the source records are removed only after
the server acknowledges each import.

The gateway downloads web plugin resources over HTTPS and caches fetched files on
the PVC, separately for each user and package version. Subsequent loads use the
cached files, including when their original source is unavailable. The adapter
rebuilds the upstream plugin SDK from source and keeps the SDK's normal lifecycle.
Native desktop-only plugins still require desktop APIs and are not made compatible
by storing them on a server. Plugins that contact external services still need
those services, and resources not fetched yet still require their source.

Plugin resource URLs carry an encrypted, session-bound capability usable only for
resource reads. The gateway revalidates the session before each cached or remote
read; sign-out revokes the capability. Downloads strip credentials, reject private
and loopback destinations, validate DNS answers and redirects, and enforce a
16 MiB per-resource limit. Profile documents have a 1 MiB limit. Writes are atomic,
and failed client saves remain pending and block sign-out until a retry succeeds.

An internal per-user encryption marker also persists on the PVC so the standard
sync client's encrypted user key can be reopened after sign-out or on another
device. This marker is separate from Authentik provider credentials and cannot be
read or changed through plugin profile endpoints.
Encrypted graphs retain the standard Logseq encryption password flow. Keep that
password: a fresh device requests it to decrypt the user's private key; Authentik
sign-in does not replace the encryption password.

## Local development and checks

You need Go 1.27, Node 24, npm, Docker, ripgrep, and kubectl to render the manifests.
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

Integration tests use a temporary HTTPS OIDC provider, real signatures, file
storage, and HTTP/WebSocket protocols. They do not require a live cluster or IdP.
The separate `make test-sync` command starts the pinned standard sync image in
Docker and verifies multiple named graphs, rejection of an unrelated user's UUID,
and permission grants to a member. Browser tests start the production gateway
composition with disposable web/sync containers and a test OIDC provider:

```bash
LOGSEQ_WEB_IMAGE=logseq-selfhost-web-authentik:dev \
CHROME_BIN=/usr/bin/google-chrome \
LOGSEQ_TEST_PLUGIN_BASE=https://raw.githubusercontent.com/<owner>/<repo>/<commit>/web/tests/fixtures/plugin \
make test-browser
```

Set `LOGSEQ_TEST_PLUGIN_BASE` to the committed fixture directory for the plugin
scenario. Without it, the browser test covers named graph creation, switching,
sign-out, and reopening encrypted graphs from a fresh browser profile.

Tests also cover another tenant's cookie, incorrect issuer/audience/nonce,
revoked group membership, CSRF, header spoofing, storage encryption, and sign-out.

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
