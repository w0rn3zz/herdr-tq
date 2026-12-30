// Package herdrapp embeds both Herdr mods in the binary so `tq setup` installs them without the sources.
package herdrapp

import "embed"

//go:embed tq-board/main.js tq-board/mod.json tq-spaces/*.js tq-spaces/mod.json
var Mod embed.FS
