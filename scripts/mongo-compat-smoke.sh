#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_dir"

if test -n "${APIMIND_MONGO_TEST_URI:-}"; then
  go test ./pkg/mongocompat -run TestSequenceStoreIntegration -count=1
  exit 0
fi

run_dir=$(mktemp -d "${TMPDIR:-/tmp}/apimind-server-compat.XXXXXX")
mongo_name="apimind-server-compat-$$-${run_dir##*.}"
mongo_image="mongo@sha256:340c1c56fb10e95cf79ff547f8664b96bc6ead9909bc355238cbf865a9695a6f"
cleanup() {
  status=$?
  trap '' HUP INT TERM
  failed=0
  # MongoDB declares anonymous volumes for /data/db and /data/configdb.
  docker rm -fv "$mongo_name" >/dev/null || failed=1
  rmdir "$run_dir" || failed=1
  if [ "$status" -eq 0 ]; then
    status=$failed
  fi
  exit "$status"
}
trap cleanup EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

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
