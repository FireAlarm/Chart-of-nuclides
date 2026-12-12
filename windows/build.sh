#!/bin/sh
# Cross-compiles the Windows app from Linux or macOS. Needs Go 1.21+.
set -e
cd "$(dirname "$0")/src"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H windowsgui" -o ../ChartOfNuclides.exe .
echo "Built ChartOfNuclides.exe"
