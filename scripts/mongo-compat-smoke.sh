#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_dir"

if test -n "${APIMIND_MONGO_TEST_URI:-}"; then
  go test ./pkg/mongocompat -run TestSequenceStoreIntegration -count=1
  exit 0
fi

mongo_name="apimind-server-compat-$$"
mongo_image="mongo@sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef"
cleanup() {
  docker rm -f "$mongo_name" >/dev/null 2>&1 || true
}
trap cleanup EXIT INT TERM

docker run -d --name "$mongo_name" -p 127.0.0.1::27017 "$mongo_image" --bind_ip_all >/dev/null
attempt=0
until docker logs "$mongo_name" 2>&1 | grep -F "Waiting for connections" >/dev/null; do
  attempt=$((attempt + 1))
  if test "$attempt" -ge 60; then
    docker logs "$mongo_name"
    exit 1
  fi
  sleep 0.5
done

port_mapping=$(docker port "$mongo_name" 27017/tcp)
host_port=${port_mapping##*:}
APIMIND_MONGO_TEST_URI="mongodb://127.0.0.1:$host_port" \
  go test ./pkg/mongocompat -run TestSequenceStoreIntegration -count=1
