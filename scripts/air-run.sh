#!/bin/sh
set -eu

config_file="${APIMIND_CONFIG_FILE:-etc/apimind.yaml}"

exec /tmp/apimind-air/apimind-api -f "$config_file"
