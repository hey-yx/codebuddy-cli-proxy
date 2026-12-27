package web

import "embed"

//go:embed index.html tokens.css app.css app.js workbuddy-logo.svg
var Files embed.FS
