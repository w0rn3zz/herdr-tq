// Package herdrapp embeds the Herdr mods in the binary so `tq setup` installs them without the sources.
package herdrapp

import "embed"

//go:embed tq-board/*.js tq-board/mod.json tq-spaces/*.js tq-spaces/*.svg tq-spaces/mod.json tq-usage/*.js tq-usage/mod.json
var Mod embed.FS
