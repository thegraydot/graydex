#!/bin/bash


source scripts/export.sh

GOOS=darwin \
GOARCH=amd64 \
CGO_ENABLED=1 \
go build \
-ldflags \
"-X main.Version=$PROJECT_VERSION \
-X main.Hash=$COMMIT_HASH" \
-o "bin/$BINARY_PREFIX-darwin" \
cmd/graydex/main.go

chmod u+x "bin/$BINARY_PREFIX-darwin"
