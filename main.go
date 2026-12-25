package main

import (
	"embed"
	"github.com/wailsapp/wails/v3/pkg/application"
	"log"
	_ "modernc.org/sqlite"
)

//go:embed ui
var assets embed.FS

func main() {
	s, err := start()
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{Name: "Nota Dinas", Services: []application.Service{application.NewService(s)}, Assets: application.AssetOptions{Handler: application.BundledAssetFileServer(assets)}, Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Nota Dinas", Width: 1160, Height: 790, MinWidth: 900, MinHeight: 650, URL: "/"})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
