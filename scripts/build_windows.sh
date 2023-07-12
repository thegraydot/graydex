#!/bin/bash


source scripts/export.sh

GOOS=windows \
GOARCH=amd64 \
CGO_ENABLED=1 \
CC=x86_64-w64-mingw32-gcc \
go build \
-ldflags \
"-X main.Version=$PROJECT_VERSION \
-X main.Hash=$COMMIT_HASH" \
-o "bin/$BINARY_PREFIX-windows.exe" \
cmd/graydex/main.go

chmod u+x "bin/$BINARY_PREFIX-windows.exe"
