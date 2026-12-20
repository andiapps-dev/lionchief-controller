#!/bin/bash
set -e

# Runs the locally built image (./build.sh). Host networking is required:
# Bluetooth sockets exist only in the host's network namespace.

IMAGE="${IMAGE:-lionchief-controller:local}"
PORT="${PORT:-8080}"

docker rm -f lionchief-controller >/dev/null 2>&1 || true
docker run -d --name lionchief-controller --network host \
	-e PORT="$PORT" \
	${LIONCHIEF_ADDR_TYPE:+-e LIONCHIEF_ADDR_TYPE} \
	${TZ:+-e TZ} \
	"$IMAGE"

echo "lionchief-controller running at http://localhost:${PORT}"
echo "logs: docker logs -f lionchief-controller"
