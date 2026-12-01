#!/usr/bin/env bash
# The sandbox only reaches github.com/npm/pypi, so Go's vanity import hosts
# (golang.org, modernc.org, gopkg.in, google.golang.org) are unreachable.
# This script checks out the GitHub sources of those modules and points go.mod
# at them with replace directives. Run once before `go build`.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
deps="${GO_DEPS_DIR:-$HOME/go-deps}"
mkdir -p "$deps"
clone() { # repo tag dir
  [ -d "$deps/$3" ] || git clone -q --depth 1 --branch "$2" "https://github.com/$1" "$deps/$3"
}
clone golang/net v0.25.0 net
clone golang/sys v0.22.0 sys
clone golang/crypto v0.23.0 crypto
clone golang/text v0.15.0 text
clone golang/arch v0.8.0 arch
clone protocolbuffers/protobuf-go v1.34.1 protobuf
clone go-yaml/yaml v3.0.1 yaml
clone mattn/go-sqlite3 master sqlite3

cd "$here/backend"
go mod edit \
  -replace=golang.org/x/net="$deps/net" \
  -replace=golang.org/x/sys="$deps/sys" \
  -replace=golang.org/x/crypto="$deps/crypto" \
  -replace=golang.org/x/text="$deps/text" \
  -replace=golang.org/x/arch="$deps/arch" \
  -replace=google.golang.org/protobuf="$deps/protobuf" \
  -replace=gopkg.in/yaml.v3="$deps/yaml" \
  -replace=github.com/mattn/go-sqlite3="$deps/sqlite3"
echo "go.mod now points at $deps"
