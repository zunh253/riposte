// Package docs contains the pages that the program can show.
package docs

import _ "embed" // for the page below

// Configuration explains every setting.
//
//go:embed configuration.md
var Configuration string
