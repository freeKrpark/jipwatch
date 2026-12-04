package main

import (
	"context"
	"embed"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/freekrpark/jipwatch/internal/core"
	"github.com/freekrpark/jipwatch/internal/store"
)

// App is what the frontend calls. Every method comes from core.App;
// embedding keeps the bindings at wailsjs/go/main/App as before.
type App struct {
	*core.App
}

// startup is called when the window starts: progress events go to the frontend.
func (a *App) startup(ctx context.Context) {
	core.Start(a.App, ctx, func(event string, data any) { wailsruntime.EventsEmit(ctx, event, data) })
}

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "jipwatch:", err)
		os.Exit(1)
	}
}

func run() error {
	path, err := core.DBPath()
	if err != nil {
		return err
	}
	st, err := store.Open(context.Background(), path)
	if err != nil {
		return err
	}
	defer st.Close()

	app := &App{App: core.NewApp(st)}
	return wails.Run(&options.App{
		Title:  "jipwatch",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})
}
