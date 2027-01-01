package main

import (
	_ "embed"
	"os"
)

// The executable's artwork, for the notification area: the release's, and the blue one
// of `make dev`'s app, which tells the two apart as the Dock does.
var (
	//go:embed resources/icon.png
	releaseIcon []byte
	//go:embed resources/icon-dev.png
	devIcon []byte
)

func applicationIcon() []byte {
	if os.Getenv("ENOWX_DEV") != "" {
		return devIcon
	}
	return releaseIcon
}
