// The CRM: one program that serves its page, its operations and its agent.
package main

import (
	"embed"
	"io/fs"

	"github.com/eigen-hq/eigen-kit/app"

	"github.com/eigen-hq/eigen-crm/internal/crm"
)

//go:embed all:dist
var dist embed.FS

var version = "0.1.0"

func main() {
	ui, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	app.Main(crm.App(ui, version))
}
