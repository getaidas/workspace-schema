#!/bin/sh
# Tests the schemas, then puts what the Worker serves in public/.
set -eu
cd "$(dirname "$0")/.."
go test ./...
rm -rf public
mkdir -p public/workspace
cp -R v1 public/workspace/v1
cp site/_headers public/_headers
echo "Built public/"
