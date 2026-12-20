#!/bin/bash
set -e

# Usage: VERSION=v1.2.0 ./build.sh [docker|local]   (default: docker)
#   docker - build the Docker image (tag: lionchief-controller:local)
#   local  - build a native binary at ./lionchief-controller
MODE="${1:-docker}"
VERSION="${VERSION:-dev}"

case "$MODE" in
	docker)
		docker build --build-arg VERSION="$VERSION" -t lionchief-controller:local .
		;;
	local)
		CGO_ENABLED=0 go build -ldflags="-X main.version=${VERSION}" -o lionchief-controller .
		;;
	*)
		echo "Usage: $0 [docker|local]  (default: docker)" >&2
		exit 1
		;;
esac
