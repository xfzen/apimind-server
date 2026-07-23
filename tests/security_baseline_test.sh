#!/bin/sh
set -eu

version_at_least() {
  actual=${1#go}
  actual=${actual#v}
  minimum=${2#go}
  minimum=${minimum#v}
  awk -v actual="$actual" -v minimum="$minimum" 'BEGIN {
    split(actual, a, ".")
    split(minimum, m, ".")
    for (i = 1; i <= 3; i++) {
      a[i] += 0
      m[i] += 0
      if (a[i] > m[i]) exit 0
      if (a[i] < m[i]) exit 1
    }
    exit 0
  }'
}

require_module() {
  module=$1
  minimum=$2
  actual=$(go list -m -f '{{.Version}}' "$module")
  version_at_least "$actual" "$minimum" || {
    echo "$module must be at least $minimum; found $actual" >&2
    exit 1
  }
}

go_version=$(go env GOVERSION)
version_at_least "$go_version" go1.25.12 || {
  echo "Go must be at least go1.25.12; found $go_version" >&2
  exit 1
}

require_module github.com/zeromicro/go-zero v1.10.2
require_module go.mongodb.org/mongo-driver v1.17.9
require_module github.com/modelcontextprotocol/go-sdk v1.6.1
require_module go.opentelemetry.io/otel/sdk v1.44.0
require_module golang.org/x/crypto v0.52.0
require_module golang.org/x/net v0.55.0
require_module google.golang.org/grpc v1.82.1

echo 'server security dependency baseline passed'
