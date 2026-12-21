#!/bin/bash
# Double-click helper for macOS: removes the "downloaded from the internet" mark
# (which makes Gatekeeper block unsigned programs) from this folder, then starts Aktar.
cd "$(dirname "$0")" || exit 1
xattr -cr . 2>/dev/null
chmod +x ./aktar
exec ./aktar
