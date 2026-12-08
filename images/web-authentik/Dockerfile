# syntax=docker/dockerfile:1.26@sha256:ecfaec9ed6d810b56388c508f4121597bfbba70d41a6dfeee4d8cad5f295fc32
FROM scratch AS clojure-cache
COPY .dockerignore /placeholder

FROM --platform=$BUILDPLATFORM mirror.gcr.io/library/debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0 AS build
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
    rsync \
    xz-utils \
  && rm -rf /var/lib/apt/lists/*

RUN printf 'connect-timeout = 15\nmax-time = 180\nretry = 4\nretry-all-errors\n' > /root/.curlrc \
  && curl -fsSL https://mise.run -o /tmp/install-mise.sh \
  && MISE_VERSION="${MISE_VERSION}" sh /tmp/install-mise.sh

WORKDIR /tooling
COPY mise.toml /tooling/mise.toml
RUN sed -i '/^clojure =/d' /tooling/mise.toml \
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

COPY patches/web-authentik.patch /tmp/web-authentik.patch
COPY web/src/logseq_selfhost.cljs /src/src/main/frontend/selfhost.cljs
COPY images/web-authentik/webpack.plugin-core.cjs /selfhost-web/webpack.plugin-core.cjs
RUN git apply --check /tmp/web-authentik.patch && git apply /tmp/web-authentik.patch

COPY mise.toml /src/mise.toml
RUN sed -i '/^clojure =/d;/^wrangler =/d' /src/mise.toml && mise trust /src/mise.toml
RUN mise exec -- corepack enable

RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    --mount=type=cache,target=/root/.m2/repository \
    export ENABLE_FILE_SYNC_PRODUCTION=false ENABLE_RTC_SYNC_PRODUCTION=true; \
    mise exec -- pnpm install --frozen-lockfile && \
    mise exec -- pnpm -C libs install --frozen-lockfile --ignore-workspace && \
    mise exec -- pnpm -C libs exec webpack --config /selfhost-web/webpack.plugin-core.cjs --mode production && \
    mise exec -- pnpm run gulp:build && \
    mise exec -- clojure -M:cljs release app db-worker && \
    mise exec -- pnpm run webpack-app-build

RUN test -s /src/static/js/lsplugin.user.js \
  && grep -q logseqSelfhostResourceURL /src/static/js/lsplugin.core.js

WORKDIR /selfhost-web
COPY web/package*.json web/tsconfig.json ./
COPY web/src ./src
RUN cp /tooling/mise.toml /selfhost-web/mise.toml \
  && sed -i '/^wrangler =/d' /selfhost-web/mise.toml \
  && mise trust /selfhost-web/mise.toml \
  && mise exec -- npm ci && mise exec -- npm run build


WORKDIR /src
RUN cp /selfhost-web/dist/selfhost.js /src/static/js/selfhost.js \
  && sed -i 's|<script defer src="./js/main.js"></script>|<script defer src="./js/selfhost.js"></script><script defer src="./js/main.js"></script>|' /src/static/index.html \
  && test "$(grep -o 'selfhost.js' /src/static/index.html | wc -l)" -eq 1

RUN mkdir -p /tmp/web \
  && rsync -a --delete /src/static/ /tmp/web/ \
  && find /tmp/web -type f -name '*.map' -delete

FROM mirror.gcr.io/nginxinc/nginx-unprivileged:stable-alpine@sha256:f5116ed4606f3eb015dd4a8e28cb9b351476dc0ad4bc6e9f93b19cec130cdf03
LABEL org.opencontainers.image.description="Self-hosted Logseq DB web app with minimal self-hosted OIDC hooks"
COPY images/web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --chown=101:101 --from=build /tmp/web/ /usr/share/nginx/html/

EXPOSE 8080
