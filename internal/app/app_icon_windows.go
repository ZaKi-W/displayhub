//go:build windows

package app

import _ "embed"

//go:embed assets/icon.ico
var iconBytes []byte

func appIcon() []byte { return iconBytes }
