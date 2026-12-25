// The CRM: one program that serves its page, its operations and its agent.
package main

import (
	"embed"
	"io/fs"
	"log/slog"
	"os"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/scan"

	"github.com/eigen-hq/eigen-crm/internal/crm"
)

//go:embed all:dist
var dist embed.FS

var version = "0.1.0"

func main() {
	if len(os.Args) > 1 && os.Args[1] == scan.Command { // reads one PDF in a process of its own
		if err := scan.Main(os.Stdin, os.Stdout); err != nil {
			slog.Error("read", "error", err)
			os.Exit(1)
		}
		return
	}
	ui, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	app.Main(crm.App(ui, version))
}
