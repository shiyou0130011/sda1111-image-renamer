package main

import (
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ai-img-renamer/internal/dialog"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/shiyou0130011/sda1111"
)

// app is the state the window shows. Its view builds the interface from
// it, on the main thread, whenever the window needs a frame: after input,
// after Window.Update, and while something animates.
type app struct {
	window *mygo.Window
	list   ui.ListState
	folder string
	files  []string
}

func listPNGFiles(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".png") {
			continue
		}

		name := entry.Name()
		f, err := os.Open(filepath.Join(folder, name))
		if err != nil {
			log.Printf("無法讀取檔案 %q: %v", name, err)
			continue
		}

		_, _, _, metaErr := sda1111.GetImageMetadata(f)
		f.Close()
		if metaErr != nil {
			log.Printf("無法讀取檔案 %q: %v", name, metaErr)
			continue
		}

		files = append(files, name)
	}
	sort.Strings(files)
	return files, nil
}

func (a *app) selectFolder() {
	dialog.SelectFolder(a.window, func(path string) {
		files, err := listPNGFiles(path)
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
				ui.Button(c, "開啟設定檔")
			})
		})

		ui.List(c, &a.list, len(a.files), func(i int) {
			ui.Text(c, a.files[i]).Padding(6, 12)
		}).Grow(1).Fill().Background(ui.Hex("#efefef")).Dividers(1, ui.Hex("#dddddd"))
	})
}

func main() {
	a := &app{}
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
