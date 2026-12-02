package assets

import _ "embed"

//go:embed logo-256.png
var AppIcon []byte

//go:embed logo-32.png
var TrayIcon []byte

//go:embed logo-template-32.png
var TrayTemplate []byte
