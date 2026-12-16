#!/bin/sh
set -e
mkdir -p dist
b(){ GOOS=$1 GOARCH=$2 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w $4" -o dist/$3 .; }
b windows amd64 aktar-windows.exe -H=windowsgui
b windows arm64 aktar-windows-arm64.exe -H=windowsgui
b darwin arm64 aktar-mac-apple-silicon
b darwin amd64 aktar-mac-intel
b linux amd64 aktar-linux
