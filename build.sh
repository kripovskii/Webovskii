#!/usr/bin/env bash
set -euo pipefail

# Simple builder for Go project
# Usage: ./build.sh [output_binary] [package]
# Example: ./build.sh webserver .

OUT=${1:-webserver}
PKG_MAIN="${2:-.}"

if [ ! -e "$PKG_MAIN" ]; then
	echo "Error: package path '$PKG_MAIN' not found." >&2
	exit 2
fi

mkdir -p ./bin

echo "Building package '$PKG_MAIN' -> ./bin/$OUT"
go build -o ./bin/$OUT "$PKG_MAIN"
chmod +x ./bin/$OUT

echo "Build successful: ./bin/$OUT"
