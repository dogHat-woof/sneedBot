package resources

import "embed"

//go:embed seeds/*.json
var Seeds embed.FS
