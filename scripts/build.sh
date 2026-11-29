#!/bin/sh
# Tests the schemas, then puts what the Worker serves in public/: the schemas and an index page made from them.
set -eu
cd "$(dirname "$0")/.."
go test ./...
rm -rf public
mkdir -p public/workspace
cp -R v1 public/workspace/v1
cp site/_headers site/style.css public/
go run ./scripts/index v1 public/index.html
echo "Built public/"
