FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS builder
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION
ARG VCS_REF
WORKDIR /tmp/gobuild
COPY go.mod go.sum main.go ./
COPY pkg ./pkg
COPY vendor ./vendor
RUN GOTOOLCHAIN=local CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" GOARM="${TARGETVARIANT#v}" \
    go build -mod=vendor -trimpath -o /bin/lazydocker \
    -ldflags="-s -w -X main.commit=${VCS_REF} -X main.version=${VERSION} -X main.buildSource=Docker" .

FROM docker:29.10.1-cli@sha256:4e60c31615e83523afbb59773b25d055c0da9edcd5f80a4c6a6eebad49de1a25 AS docker-cli

FROM scratch
ARG BUILD_DATE
ARG VCS_REF
ARG VERSION
LABEL org.opencontainers.image.created="${BUILD_DATE}" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${VCS_REF}" \
      org.opencontainers.image.source="https://github.com/EugenePixelpelx/lazydocker2" \
      org.opencontainers.image.title="lazydocker2"
ENTRYPOINT ["/bin/lazydocker"]
COPY --from=docker-cli /usr/local/bin/docker /bin/docker
COPY --from=builder /bin/lazydocker /bin/lazydocker
