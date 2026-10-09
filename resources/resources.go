// Package resources provides embedded static JSON data files containing game seed definitions
// such as enemy templates, stats, and drop tables compiled directly into the binary.
package resources

import "embed"

// Seeds contains all static JSON game seeds embedded into the binary.
//go:embed seeds/*.json
var Seeds embed.FS
