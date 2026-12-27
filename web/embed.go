package web

import "embed"

//go:embed index.html tokens.css app.css app.js
var Files embed.FS
