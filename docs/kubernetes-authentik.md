# Logseq on Kubernetes with Authentik

This integration adds Authentik sign-in and Kubernetes deployment to the upstream
Logseq DB web client and sync server. Graph creation, selection, encryption, and
synchronization use Logseq's native interface and protocol. Plugin behavior follows
upstream; this project adds no plugin storage, download proxy, or profile sync.

Each tenant has one owner and runs a Go authentication gateway, the standard sync
server, and the web client in one Pod. Give each tenant a separate namespace, PVC,
and HTTPS origin, such as `alice.notes.example.com`. The Service exposes only the
gateway. Keep one replica: the sync server uses SQLite on the tenant volume.

## Authentication

The gateway uses OIDC Authorization Code with PKCE and validates the nonce,
signature, issuer, and audience. Configure a confidential Authentik OAuth2/OIDC
provider with `openid profile email offline_access logseq` scopes and the exact
redirect URI `https://<tenant-host>/selfhost/callback`.
[The example blueprint](../deploy/authentik/blueprint.example.yaml) maps
`logseq_user_id` to `str(request.user.uuid)` and reads the client credentials from
`AUTHENTIK_LOGSEQ_CLIENT_ID` and `AUTHENTIK_LOGSEQ_CLIENT_SECRET`.

Set `userId` in the gateway configuration to the owner's canonical, nonzero
Authentik UUID. A verified identity for any other UUID is denied. Also restrict
access to the Authentik application to the intended owner. Usernames, email
addresses, and group membership do not replace the UUID check.

Only a minimal browser login session is maintained. The gateway encrypts the
provider refresh token in a private file and issues a random HttpOnly, Secure,
SameSite=Lax, host-only cookie. Sessions expire after eight hours. OIDC claims
are refreshed on requests at least every five minutes; a changed identity revokes
the session. Active WebSockets are rechecked every 30 seconds. Signing out revokes
the session and closes its WebSockets.

The Logseq client receives short-lived bridge JWTs signed by the gateway. They
preserve the owner's UUID and include upstream-compatible `cognito:*` claims.
The sync server verifies their signature, issuer, and tenant audience. The gateway
strips incoming credentials and operator headers before forwarding requests and
signs the verified identity itself. Authentik credentials stay on the server.

The `refresh_token` returned to Logseq is a stable local encryption marker stored
in `<dataDirectory>/sync-key`. It supports the native graph encryption flow and
is never accepted as an authentication credential. Keep the graph encryption
password: a fresh device may request it to reopen encrypted graphs.

The HTTP contract is in
[`gateway/api/rest/web/openapi.yaml`](../gateway/api/rest/web/openapi.yaml).
The ClojureScript adapter and
[`patches/web-authentik.patch`](../patches/web-authentik.patch) provide login,
logout, token refresh, and account information to the native client. Startup and
graph management follow upstream behavior, including the initial local Demo graph.
Enable synchronization explicitly in the native graph interface.

## Deployment

1. Create a namespace, DNS record, and TLS route for each tenant.
2. Create the Authentik provider and grant the owner application access.
3. Create a Secret named `logseq-credentials` with `oidc-client-secret` and
   `session-secret`. Generate the latter with `openssl rand -base64 32`; use a
   different value for each tenant. Keep secrets in Vault/External Secrets or
   create them locally, outside Git and ConfigMaps.
4. Create `logseq-data` using the
   [PVC example](../deploy/kubernetes/examples/storage.yaml). Use local or block
   storage with POSIX locking and fsync support for SQLite.
5. Create a Kustomize overlay over
   [`deploy/kubernetes/base`](../deploy/kubernetes/base). Replace example addresses,
   tenant ID, and owner UUID in the ConfigMap. Set the sync container's issuer,
   audience, and public base URL to match. See the
   [gateway configuration](../gateway/config/config.example.yaml). Secrets are
   loaded from `OIDC_CLIENT_SECRET` and `SESSION_SECRET`.
6. Pin gateway, web, and sync images to immutable tags or digests. The `tenant-stack`
   workflow publishes `ghcr.io/<owner>/logseq-selfhost-{gateway,web-authentik}:sha-<commit>`.
   The standard sync image has its own existing build workflow.
7. Adapt the [NetworkPolicy](../deploy/kubernetes/examples/network-policy.yaml)
   to allow ingress to port 3000 and egress to DNS and Authentik. Ports 8080 and
   8787 must remain private to the Pod. Configure the cluster to enforce policies.
8. Add an HTTPS [HTTPRoute](../deploy/kubernetes/examples/route.yaml) to `logseq:80`,
   preserving the original Host. For a private CA, mount its trust bundle and set
   `SSL_CERT_FILE` in the gateway.

The base contains example UUIDs, addresses, and `dev` tags that must be replaced.
Provisioning additional tenants is a separate operator action. Each tenant uses
its own exact OIDC callback and origin; the `__Host-` cookies omit `Domain`.

## Local checks

Use Go 1.27, Node 24, Docker, and kubectl:

```bash
make language test lint generate web manifests test-sync
git diff --exit-code -- gateway/internal/handler/rest/web/gen
docker build -f gateway/Dockerfile -t logseq-selfhost-gateway:dev .
LOGSEQ_WEB_IMAGE=logseq-selfhost-web-authentik:dev make test-browser
```

Integration tests exercise OIDC with a temporary HTTPS provider, real JWT
signatures, private session files, HTTP, and WebSockets. The sync check runs the
standard sync image and verifies graph access and permissions. The browser check
uses disposable gateway, web, and sync services to verify login, native encrypted
graph creation, logout, and reopening synchronized data in a fresh Chrome profile.
Set `CHROME_BIN` if Chrome is not installed at the platform's default path.

Repository content is written in English; `make language` checks for accidental
Cyrillic text. CI also checks that the source patch applies to the pinned upstream
version and that generated API code is current.

If Docker cannot reach download.clojure.org, put the pinned CLI archive in a
separate directory as `clojure.tar.gz` and add
`--build-context clojure-cache=/absolute/path/to/directory` to the web build.
The build verifies its checksum. Keep the archive outside Git.

## Updates and backups

`images/web/UPSTREAM_LOGSEQ_DB_REF` pins the web source. Update the source patch
alongside upstream changes, then verify login, encrypted graph creation, sync,
and reopening graphs in another browser.

Stop the StatefulSet and wait for its Pod to terminate before taking a file
backup. Back up the entire PVC, including sync databases, WAL files, attachments,
and the gateway's `bridge-key.pem`, `sync-key`, and encrypted session files. Back
up the Kubernetes Secret separately and test restores in another namespace and
origin. Replacing `session-secret` requires users to sign in again.

The former profile database and plugin cache are no longer read or updated.
Existing files are left untouched. Export plugin data from the old version before
upgrading if it is needed. The first login after this change uses a new encryption
marker; existing encrypted graphs may request their native encryption password.
Graph databases are not migrated by this integration.

Signing out asks for confirmation before clearing browser caches and storage.
Synchronize or export local changes first. Separate tenant origins isolate browser
storage; the authentication bootstrap rejects data associated with another UUID.

This stack targets the web client. Desktop and mobile clients using Cognito need
a separate OIDC adapter. Semantic REST APIs, PAT/MCP, and the publish server are
not exposed through the gateway; existing standard images retain their own modes.
