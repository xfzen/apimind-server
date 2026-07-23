#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_dir"

mkdir -p dist
docker_arch=$(docker info --format '{{.Architecture}}')
case "$docker_arch" in
  x86_64|amd64)
    docker_goarch=amd64
    ;;
  aarch64|arm64)
    docker_goarch=arm64
    ;;
  *)
    echo "unsupported Docker architecture: $docker_arch" >&2
    exit 1
    ;;
esac

CGO_ENABLED=0 GOOS=linux GOARCH=$docker_goarch \
  go build -trimpath -o dist/apimind-server ./api

image_name=${APIMIND_SERVER_SMOKE_IMAGE:-apimind-server:smoke}
network_name="apimind-server-smoke-$$"
mongo_name="apimind-server-mongo-$$"
server_name="apimind-server-api-$$"
mongo_image="mongo@sha256:340c1c56fb10e95cf79ff547f8664b96bc6ead9909bc355238cbf865a9695a6f"

cleanup() {
  docker rm -f "$server_name" >/dev/null 2>&1 || true
  docker rm -f "$mongo_name" >/dev/null 2>&1 || true
  docker network rm "$network_name" >/dev/null 2>&1 || true
}
trap cleanup EXIT INT TERM

docker build -t "$image_name" .
docker network create "$network_name" >/dev/null
docker run -d --name "$mongo_name" --network "$network_name" --network-alias mongo "$mongo_image" --bind_ip_all >/dev/null

attempt=0
until docker logs "$mongo_name" 2>&1 | grep -F "Waiting for connections" >/dev/null; do
  attempt=$((attempt + 1))
  if [ "$attempt" -ge 60 ]; then
    docker logs "$mongo_name"
    exit 1
  fi
  sleep 0.5
done

docker run -d --name "$server_name" --network "$network_name" \
  -p 127.0.0.1::8888 \
  -e APIMIND_MONGO_URI=mongodb://mongo:27017 \
  -e APIMIND_MONGO_DATABASE=yapi \
  "$image_name" >/dev/null

port_mapping=$(docker port "$server_name" 8888/tcp)
host_port=${port_mapping##*:}
base_url="http://127.0.0.1:$host_port"

attempt=0
until curl -fsS "$base_url/api/ping" >/dev/null; do
  attempt=$((attempt + 1))
  if [ "$attempt" -ge 60 ]; then
    docker logs "$server_name"
    exit 1
  fi
  sleep 0.5
done

asset_dir=$(mktemp -d "${TMPDIR:-/tmp}/apimind-server-assets.XXXXXX")
trap 'rm -rf "$asset_dir"; cleanup' EXIT INT TERM
curl -fsS "$base_url/api/user/avatar" -o "$asset_dir/avatar.png"
curl -fsS "$base_url/api/interface/download_crx" -o "$asset_dir/cross-request.zip"
test "$(shasum -a 256 "$asset_dir/avatar.png" | awk '{print $1}')" = "0798de4149e84f168bc694493cf6d765ed79442a3843b6ade226fb1254865da5"
test "$(shasum -a 256 "$asset_dir/cross-request.zip" | awk '{print $1}')" = "35a868b22a5f02ba8842132d242c22a4d9aa6bf98223c1b7bacc2292f8f2a738"

echo "server container smoke passed: $base_url"
