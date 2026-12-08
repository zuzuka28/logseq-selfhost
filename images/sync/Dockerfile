# syntax=docker/dockerfile:1.26@sha256:ecfaec9ed6d810b56388c508f4121597bfbba70d41a6dfeee4d8cad5f295fc32
FROM scratch AS clojure-cache
COPY .dockerignore /placeholder

FROM debian:trixie-slim@sha256:020c0d20b9880058cbe785a9db107156c3c75c2ac944a6aa7ab59f2add76a7bd AS build
ARG LOGSEQ_REF=master
ARG MISE_VERSION=v2026.12.1
ARG CLOJURE_VERSION=1.12.8.1686
ARG CLOJURE_SHA256=0615476c9e4f36212169653b7023a9a9703133c32c98d386b187bfb0c8f8d059

ENV DEBIAN_FRONTEND=noninteractive
ENV CI=true
ENV COREPACK_ENABLE_DOWNLOAD_PROMPT=0
ENV COREPACK_DEFAULT_TO_LATEST=0
ENV PATH=/root/.local/bin:$PATH
ENV MISE_YES=1

RUN apt-get update \
  && apt-get install -y --no-install-recommends \
    bash \
    ca-certificates \
    curl \
    git \
    xz-utils \
  && rm -rf /var/lib/apt/lists/*

RUN printf 'connect-timeout = 15\nmax-time = 180\nretry = 4\nretry-all-errors\n' > /root/.curlrc \
  && curl -fsSL https://mise.run -o /tmp/install-mise.sh \
  && MISE_VERSION="${MISE_VERSION}" sh /tmp/install-mise.sh

WORKDIR /tooling
COPY mise.toml /tooling/mise.toml
RUN sed -i '/^clojure =/d;/^wrangler =/d' /tooling/mise.toml \
  && mise trust /tooling/mise.toml && mise install node java
RUN --mount=type=bind,from=clojure-cache,source=/,target=/clojure-cache \
  if [ -f /clojure-cache/clojure.tar.gz ]; then \
    cp /clojure-cache/clojure.tar.gz /tmp/clojure.tar.gz; \
  else \
    curl -fsSL "https://download.clojure.org/install/clojure-tools-${CLOJURE_VERSION}.tar.gz" -o /tmp/clojure.tar.gz; \
  fi \
  && echo "${CLOJURE_SHA256}  /tmp/clojure.tar.gz" | sha256sum -c - \
  && tar -xzf /tmp/clojure.tar.gz -C /tmp \
  && mkdir -p /opt/clojure/libexec \
  && cp /tmp/clojure-tools/*.edn /opt/clojure/ \
  && cp /tmp/clojure-tools/*.jar /opt/clojure/libexec/ \
  && sed 's@PREFIX@/opt/clojure@g' /tmp/clojure-tools/clojure > /usr/local/bin/clojure \
  && chmod 755 /usr/local/bin/clojure

WORKDIR /src
RUN git init . \
  && git remote add origin https://github.com/logseq/logseq.git \
  && git fetch --depth 1 origin "${LOGSEQ_REF}" \
  && git checkout --detach FETCH_HEAD

COPY mise.toml /src/mise.toml
RUN sed -i '/^clojure =/d;/^wrangler =/d' /src/mise.toml && mise trust /src/mise.toml

WORKDIR /src/deps/db-sync
RUN mise exec -- corepack enable

# --ignore-workspace: /src has an ancestor pnpm-workspace.yaml (with
# shamefully-hoist=true, set for the main logseq app's shadow-cljs builds)
# that pnpm picks up even though deps/db-sync isn't a declared workspace
# member. Without this flag, deps/db-sync's dependencies get hoisted and
# symlinked into /src/node_modules/.pnpm instead of a local store, so
# copying only deps/db-sync/node_modules below (as this Dockerfile
# previously did) ships dangling symlinks -- see "Cannot find module 'ws'"
# crash loop. --ignore-workspace forces a fully self-contained install
# scoped to deps/db-sync.
RUN --mount=type=cache,target=/root/.local/share/pnpm/store mise exec -- pnpm install --frozen-lockfile --ignore-workspace

RUN --mount=type=cache,target=/root/.m2/repository mise exec -- pnpm run build:node-adapter
RUN CI=true mise exec -- pnpm prune --prod --ignore-workspace
RUN mkdir -p /tmp/runtime-data

FROM gcr.io/distroless/nodejs24-debian12:nonroot@sha256:14d42e2511532589a7c7e01a753667a74fcc96266e137e8125006b87b0c32d0a
WORKDIR /app
LABEL org.opencontainers.image.description="Self-hosted Logseq Sync Server image (db-sync node adapter)"

COPY --chown=nonroot:nonroot --from=build /src/deps/db-sync/package.json /app/package.json
COPY --chown=nonroot:nonroot --from=build /src/deps/db-sync/pnpm-lock.yaml /app/pnpm-lock.yaml
COPY --chown=nonroot:nonroot --from=build /src/deps/db-sync/node_modules /app/node_modules
COPY --chown=nonroot:nonroot --from=build /src/deps/db-sync/worker /app/worker
COPY --chown=nonroot:nonroot --from=build /tmp/runtime-data /app/data

ENV DB_SYNC_PORT=8787
ENV DB_SYNC_DATA_DIR=/app/data
ENV DB_SYNC_STORAGE_DRIVER=sqlite
ENV DB_SYNC_ASSETS_DRIVER=filesystem
ENV DB_SYNC_LOG_LEVEL=info

USER nonroot:nonroot
EXPOSE 8787

CMD ["worker/dist/node-adapter.js"]
