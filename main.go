package main

import (
	"embed"
	"io/fs"

	"github.com/eigen-hq/eigen-kit/app"
)

//go:embed all:dist
var dist embed.FS

func main() {
	ui, _ := fs.Sub(dist, "dist")
	app.Main(app.App{Name: "crm", Title: "CRM", Version: "0.1.0", UI: ui})
}
