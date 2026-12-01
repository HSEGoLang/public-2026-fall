//go:build !change

// Package web contains the offline arena viewer. It executes no submitted code.
package web

import "embed"

//go:embed index.html app.css app.js
var Files embed.FS
