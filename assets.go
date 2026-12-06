package goauth // depends on you go mod init and it must be in root with static folder

import "embed"

//go:embed static
var EmbeddedAssets embed.FS
