FROM --platform=$BUILDPLATFORM mirror.gcr.io/library/golang:1.27-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS build
ARG TARGETARCH
WORKDIR /src
COPY gateway/go.mod gateway/go.sum ./
RUN go mod download
COPY gateway/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -trimpath -ldflags='-s -w' -o /out/logseq-gateway ./cmd/logseq-gateway

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/logseq-gateway /logseq-gateway
USER 65532:65532
EXPOSE 3000
ENTRYPOINT ["/logseq-gateway"]
CMD ["--config", "/etc/logseq/config.yaml"]
