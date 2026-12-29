#!/bin/sh
# Construit dist/Bailio.exe (Windows 10 ou plus, 64 bits) et dist/bailio (Linux, pour les essais d'écran).
# Usage : outils/construire.sh [version]
set -eu
cd "$(dirname "$0")/.."
v="${1:-0.0.0}"
go run ./outils/licences
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --out rsrc --file-version "$v" --product-version "$v"
mkdir -p dist
export CGO_ENABLED=0
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$v" -o dist/Bailio.exe .
go build -trimpath -ldflags "-X main.version=$v" -o dist/bailio .
ls -l dist
