//go:build desktop

package main

import (
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2"
)

// The desktop tag keeps this file out of an ordinary go test. The Linux
// window also needs the production and webkit2_41 tags at build time:
// without desktop, Wails links libc and not WebKit; without production,
// the dev build can start an HTTP server. This process serves the board
// through Wails' in-process asset handler and does not listen.
func main() {
	if err := start(os.Args[1:], os.Getenv, wails.Run); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
