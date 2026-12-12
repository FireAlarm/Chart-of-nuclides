#!/bin/sh
# Cross-compiles the Windows exe from Linux or macOS. Needs Go 1.21+.
cd "$(dirname "$0")/src" && GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o ../ChartOfNuclides.exe . && echo "Built ChartOfNuclides.exe"
