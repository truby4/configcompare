package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:  "Config Compare",
		Width:  600,
		Height: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: options.NewRGB(245, 245, 245),
		WindowStartState: options.Normal,
		Windows: &windows.Options{
			Theme: windows.Light,
			CustomTheme: &windows.ThemeSettings{
				LightModeTitleBar:          windows.RGB(245, 245, 245),
				LightModeTitleBarInactive:  windows.RGB(245, 245, 245),
				LightModeTitleText:         windows.RGB(64, 64, 64),
				LightModeTitleTextInactive: windows.RGB(115, 115, 115),
				LightModeBorder:            windows.RGB(212, 212, 212),
				LightModeBorderInactive:    windows.RGB(212, 212, 212),
			},
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
