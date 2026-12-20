# syntax=docker/dockerfile:1

# Cross-compiles on the build machine, so multi-arch images need no
# emulation: the program is pure Go.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

# Set by docker-publish.yml to the git tag being released.
ARG VERSION=dev
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG TARGETVARIANT

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/lionchief-controller .

FROM scratch
COPY LICENSE NOTICE /
COPY --from=builder /out/lionchief-controller /lionchief-controller
ENV PORT=8080
EXPOSE 8080
USER 1000:1000
ENTRYPOINT ["/lionchief-controller"]
