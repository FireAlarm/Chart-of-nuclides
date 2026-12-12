//go:build !windows

package main

import "fmt"

// The window and drawing code (win.go) uses the Win32 API, so the GUI only
// builds for Windows. Everything else (data, physics model, layout) is
// portable; porting means writing a Canvas for another toolkit.
func main() {
	fmt.Println("Chart of nuclides: the GUI is Windows-only. Build with: GOOS=windows GOARCH=amd64 go build -ldflags=\"-H windowsgui\"")
}
