package main

import (
	"embed"
	"github.com/wailsapp/wails/v3/pkg/application"
	"log"
	"net/http"
	_ "modernc.org/sqlite"
)

//go:embed ui
var assets embed.FS

//go:embed assets/notadin-macos.svg
var logo embed.FS

func main() {
	s, err := start()
	if err != nil {
		log.Fatal(err)
	}
	handler := http.NewServeMux()
	handler.Handle("/assets/notadin-macos.svg", http.FileServerFS(logo))
	handler.Handle("/", application.BundledAssetFileServer(assets))
	app := application.New(application.Options{Name: "Notadin", Services: []application.Service{application.NewService(s)}, Assets: application.AssetOptions{Handler: handler}, Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Notadin", Width: 1160, Height: 790, MinWidth: 900, MinHeight: 650, URL: "/"})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
