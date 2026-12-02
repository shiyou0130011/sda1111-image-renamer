package main

import (
	"log"
	"path/filepath"

	"ai-img-renamer/internal/dialog"
	"ai-img-renamer/internal/pngmeta"
	"ai-img-renamer/internal/renamer"
	"ai-img-renamer/internal/setting"
	"ai-img-renamer/internal/settingui"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// app is the state the window shows. Its view builds the interface from
// it, on the main thread, whenever the window needs a frame: after input,
// after Window.Update, and while something animates.
type app struct {
	window   *mygo.Window
	list     ui.ListState
	folder   string
	files    []pngmeta.File
	settings settingui.Modal
}

func (a *app) selectFolder() {
	dialog.SelectFolder(a.window, func(path string) {
		files, err := pngmeta.ListReadablePNGFiles(path)
		if err != nil {
			log.Printf("read folder %q: %v", path, err)
			files = nil
		}

		if a.window != nil {
			a.window.Update(func() {
				a.folder = path
				a.files = files
			})
			return
		}
		a.folder = path
		a.files = files
	})
}

func (a *app) view(c *ui.Context) {
	renameCfg, err := setting.Load()
	if err != nil {
		log.Printf("load setting: %v", err)
		renameCfg = setting.Default()
	}

	ui.Row(c).Fill().Children(func() {
		ui.Column(c).Width(260).Padding(12).Gap(12).Children(func() {
			ui.Column(c).Gap(8).Children(func() {
				if ui.Button(c, "選擇資料夾").Clicked() {
					a.selectFolder()
				}
				if ui.Button(c, "開啟設定檔").Clicked() {
					a.settings.Show()
				}
			})
		})

		ui.List(c, &a.list, len(a.files), func(i int) {
			f := a.files[i]
			renamed := renamer.BuildFileName(renameCfg, f.Model, f.Seed, f.Prompt, filepath.Ext(f.Name))
			ui.Row(c).Fill().Children(func() {
				ui.Text(c, f.Name).Grow(1).Padding(6, 12)
				ui.Text(c, renamed).Grow(1).Padding(6, 12)
			})
		}).Grow(1).Fill().Background(ui.Hex("#efefef")).Dividers(1, ui.Hex("#dddddd"))
	})

	a.settings.View(c)
}

func main() {
	a := &app{
		settings: settingui.New(),
	}
	mygo.App.WhenReady(func() {
		a.window = mygo.NewWindow(mygo.WindowOptions{
			Title:     "ai-img-renamer",
			Width:     800,
			Height:    500,
			MinWidth:  480,
			MinHeight: 320,
			// Opens where the user left it last time.
			StateKey: "main",
			// The window shows the interface MyGo draws, not a web page.
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
