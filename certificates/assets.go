package certificates

import "embed"

//go:embed localhost.crt localhost.key
var FS embed.FS
