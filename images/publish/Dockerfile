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
RUN --mount=type=cache,target=/root/.npm \
    sed -i '/^clojure =/d' /tooling/mise.toml \
  && mise trust /tooling/mise.toml \
  && mise install \
  && mkdir -p /tmp/wrangler \
  && cp -a "$(mise where wrangler)/." /tmp/wrangler/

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
RUN sed -i '/^clojure =/d' /src/mise.toml && mise trust /src/mise.toml

WORKDIR /src/deps/publish
RUN mise exec -- corepack enable

# --ignore-workspace: keep this install self-contained, same as images/sync/Dockerfile.
RUN --mount=type=cache,target=/root/.local/share/pnpm/store mise exec -- pnpm install --frozen-lockfile --ignore-workspace
RUN mkdir -p /tmp/publish-runtime-node-modules \
  && cp -a "$(readlink -f node_modules/mldoc)" /tmp/publish-runtime-node-modules/mldoc
RUN --mount=type=cache,target=/root/.m2/repository mise exec -- pnpm run release

FROM node:24-bookworm-slim@sha256:0e0ff40c39bc087845bfb27465a0df4ea419520094bc35842ff83dd8cbe6f9b6

LABEL org.opencontainers.image.description="Self-hosted Logseq Publish image (Wrangler local runtime)"

RUN apt-get update \
  && apt-get install -y --no-install-recommends ca-certificates \
  && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /app/worker /data/home /data/wrangler \
  && mkdir -p /app/worker/.wrangler/tmp /app/worker/node_modules/.mf \
  && chown -R node:node /app /data

WORKDIR /app/worker

COPY --chown=node:node --from=build /tmp/publish-runtime-node-modules /app/worker/node_modules
COPY --chown=node:node --from=build /src/deps/publish/worker /app/worker
COPY --from=build /tmp/wrangler /opt/wrangler
COPY --chown=node:node images/publish/wrangler.selfhost.toml /app/worker/wrangler.selfhost.toml

ENV HOME=/data/home
ENV PATH=/opt/wrangler/bin:$PATH
ENV CLOUDFLARE_INCLUDE_PROCESS_ENV=true
ENV PUBLISH_PORT=8787
ENV WRANGLER_LOG=info
ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt

USER node:node
EXPOSE 8787

CMD ["wrangler", "dev", "--config", "wrangler.selfhost.toml", "--ip", "0.0.0.0", "--port", "8787", "--persist-to", "/data/wrangler"]
