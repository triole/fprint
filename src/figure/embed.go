package figure

import "embed"

// fontFS holds all embedded figlet font files.
//
//go:embed fonts/*.flf
var fontFS embed.FS
