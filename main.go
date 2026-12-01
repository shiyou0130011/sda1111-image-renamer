package main

import (
	"log"

	"ai-img-renamer/internal/dialog"
	"ai-img-renamer/internal/pngmeta"
	"ai-img-renamer/internal/setting"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// app is the state the window shows. Its view builds the interface from
// it, on the main thread, whenever the window needs a frame: after input,
// after Window.Update, and while something animates.
type app struct {
	window       *mygo.Window
	list         ui.ListState
	folder       string
	files        []string
	settingsOpen bool
	fileFormat   string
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
	ui.Row(c).Fill().Children(func() {
		ui.Column(c).Width(260).Padding(12).Gap(12).Children(func() {
			ui.Column(c).Gap(8).Children(func() {
				if ui.Button(c, "選擇資料夾").Clicked() {
					a.selectFolder()
				}
				if ui.Button(c, "開啟設定檔").Clicked() {
					a.settingsOpen = true
				}
			})
		})

		ui.List(c, &a.list, len(a.files), func(i int) {
			ui.Text(c, a.files[i]).Padding(6, 12)
		}).Grow(1).Fill().Background(ui.Hex("#efefef")).Dividers(1, ui.Hex("#dddddd"))
	})

	ui.Modal(c, &a.settingsOpen, func() {
		ui.Column(c).Width(520).Padding(24).Gap(16).Children(func() {
			ui.Row(c).Justify(ui.End).Children(func() {
				if ui.Button(c, "X").Clicked() {
					a.settingsOpen = false
				}
			})

			ui.Column(c).Gap(8).Children(func() {
				ui.Text(c, "改名檔案格式")
				ui.TextInput(c, &a.fileFormat).Fill()
			})

			ui.Button(c, "提示詞對照表")

			ui.Row(c).Justify(ui.End).Children(func() {
				ui.Button(c, "還原成預設值")
			})
		})
	})
}

func main() {
	a := &app{
		fileFormat: setting.Default().FileFormat,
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
